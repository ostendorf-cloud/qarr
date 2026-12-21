# SPDX-License-Identifier: Apache-2.0
"""Starts the built image of the API the way it ships and checks what it serves.

The image runs read-only as user 65532 without capabilities, on free ports. The script starts it
twice. Without a key and without a token the API is closed: both health endpoints answer 200 and
a call to `/v1/codes` and a call to `/v1/mcp` get 401. With a key and a token from mounted files a
call draws a PNG and an SVG, a wrong key gets 401, a body without text gets 400 as
`application/problem+json`, and `/metrics` on the metrics port counts the calls and holds no key
and no token. On `/v1/mcp` a `write` token initializes, calls `create_code` and gets an image, and
a wrong token and an API key get 401. Each time the script then sends SIGTERM and expects the exit
code 0.

Usage:
    python scripts/api_run.py --engine podman [--image qarr-api:local]
"""

from __future__ import annotations

import argparse
import base64
import hashlib
import json
import secrets
import subprocess
import sys
import tempfile
import urllib.error
import urllib.request
from collections.abc import Callable, Mapping, Sequence
from dataclasses import dataclass, field
from pathlib import Path

from image_run import TIMEOUT_SECONDS, free_port, wait_until

IMAGE = "qarr-api:local"
KEYS_PATH = "/run/secrets/api-keys"
TOKENS_PATH = "/run/secrets/mcp-tokens"
TOKEN_PREFIX = "qarr_"
TOKEN_EXPIRY = "2099-12-31T00:00:00Z"
PNG_MAGIC = b"\x89PNG\r\n\x1a\n"
CONFIGURATION = b'{"v":1,"text":"https://qarr.example/api","style":{"shape":"round"}}'
STOP_SECONDS = 20


@dataclass(frozen=True)
class Response:
    """What an address answered: the status, the headers in lower case and the body."""

    status: int
    headers: Mapping[str, str] = field(default_factory=dict)
    body: bytes = b""


Requester = Callable[[str, str, Mapping[str, str], bytes | None], Response]
Runner = Callable[[Sequence[str]], subprocess.CompletedProcess[str]]


def image_reference(engine: str, image: str | None) -> str:
    """The name of the built image as the engine knows it.

    Compose names the image `qarr-api:local`. Podman stores it below `localhost/`, and Docker
    stores it without a registry.
    """
    if image:
        return image
    return f"localhost/{IMAGE}" if engine == "podman" else IMAGE


def run_command(
    engine: str,
    image: str,
    name: str,
    api_port: int,
    metrics_port: int,
    keys_file: Path | None,
    tokens_file: Path | None = None,
) -> list[str]:
    """The command that starts the image read-only, as user 65532, with no capability.

    There is no --rm: the exit code of the stop is read before the container is removed.
    """
    command = [
        engine, "run", "--detach",
        "--name", name,
        "--read-only",
        "--user", "65532:65532",
        "--cap-drop", "ALL",
        "--security-opt", "no-new-privileges",
        "--publish", f"127.0.0.1:{api_port}:8080",
        "--publish", f"127.0.0.1:{metrics_port}:9090",
        "--env", "QARR_LOG_LEVEL=info",
    ]  # fmt: skip
    if keys_file is not None:
        command += [
            "--volume",
            f"{keys_file}:{KEYS_PATH}:ro",
            "--env",
            f"QARR_API_KEYS_FILE={KEYS_PATH}",
        ]
    if tokens_file is not None:
        command += [
            "--volume",
            f"{tokens_file}:{TOKENS_PATH}:ro",
            "--env",
            f"QARR_MCP_TOKENS_FILE={TOKENS_PATH}",
        ]
    return [*command, image]


def request(
    method: str, url: str, headers: Mapping[str, str], body: bytes | None = None
) -> Response:
    """Requests an address and returns the answer, also when its status is an error."""
    call = urllib.request.Request(url, data=body, headers=dict(headers), method=method)  # noqa: S310
    try:
        with urllib.request.urlopen(call, timeout=10) as response:  # noqa: S310
            return Response(
                response.status,
                {key.lower(): value for key, value in response.headers.items()},
                response.read(),
            )
    except urllib.error.HTTPError as error:
        return Response(
            error.code, {key.lower(): value for key, value in error.headers.items()}, error.read()
        )


def problem_code(response: Response) -> str | None:
    """The code of an answer that is `application/problem+json`, or None."""
    if response.headers.get("content-type", "").split(";")[0].strip() != "application/problem+json":
        return None
    try:
        code = json.loads(response.body).get("code")
    except ValueError, AttributeError:
        return None
    return code if isinstance(code, str) else None


def draw(
    requester: Requester, url: str, key: str | None, accept: str | None, body: bytes
) -> Response:
    """Posts a configuration to the route of the API."""
    headers = {"Content-Type": "application/json"}
    if key:
        headers["Authorization"] = f"Bearer {key}"
    if accept:
        headers["Accept"] = accept
    return requester("POST", f"{url}/v1/codes", headers, body)


def token_line(name: str, token: str) -> str:
    """The line of the token file for a token: name, scope, expiry and the SHA-256 of the token."""
    return f"{name} write {TOKEN_EXPIRY} {hashlib.sha256(token.encode()).hexdigest()}"


def mcp_call(
    requester: Requester, url: str, token: str | None, message: dict[str, object]
) -> Response:
    """Posts one JSON-RPC message to the MCP endpoint, the way a client does."""
    headers = {
        "Content-Type": "application/json",
        "Accept": "application/json, text/event-stream",
    }
    if token:
        headers["Authorization"] = f"Bearer {token}"
    body = json.dumps({"jsonrpc": "2.0", "id": 1, **message}).encode()
    return requester("POST", f"{url}/v1/mcp", headers, body)


def mcp_png(response: Response) -> bool:
    """Whether a tools/call answer holds an image content that is a PNG."""
    try:
        contents = json.loads(response.body)["result"]["content"]
        return any(
            item.get("type") == "image"
            and item.get("mimeType") == "image/png"
            and base64.b64decode(item["data"]).startswith(PNG_MAGIC)
            for item in contents
        )
    except ValueError, KeyError, TypeError, AttributeError:
        return False


def check_mcp_closed(requester: Requester, url: str) -> list[str]:
    """Without a token file the MCP endpoint is open to nobody."""
    problems = []
    for token in (None, TOKEN_PREFIX + "any-token-any-token-any-token-0000"):
        response = mcp_call(requester, url, token, {"method": "tools/list"})
        if response.status != 401 or problem_code(response) != "unauthenticated":
            problems.append(
                f"a call to /v1/mcp without tokens configured answered {response.status}, "
                "want 401 unauthenticated"
            )
    return problems


def check_mcp_open(requester: Requester, url: str, token: str, key: str) -> list[str]:
    """With a write token the MCP endpoint initializes and makes a code, and refuses the rest."""
    problems = []
    init = mcp_call(
        requester,
        url,
        token,
        {
            "method": "initialize",
            "params": {
                "protocolVersion": "2025-06-18",
                "capabilities": {},
                "clientInfo": {"name": "api-run", "version": "1"},
            },
        },
    )
    if init.status != 200 or b'"qarr"' not in init.body:
        problems.append(f"MCP initialize answered {init.status}, want 200 from the server qarr")
    call = mcp_call(
        requester,
        url,
        token,
        {
            "method": "tools/call",
            "params": {"name": "create_code", "arguments": {"text": "https://qarr.example/mcp"}},
        },
    )
    if call.status != 200 or not mcp_png(call):
        problems.append(f"MCP create_code answered {call.status} without a PNG image")
    if token.encode() in call.body:
        problems.append("an MCP answer holds the token")
    wrong = mcp_call(
        requester, url, TOKEN_PREFIX + "wrong-token-wrong-token-wrong-00", {"method": "tools/list"}
    )
    if wrong.status != 401 or problem_code(wrong) != "unauthenticated":
        problems.append(f"a wrong MCP token answered {wrong.status}, want 401 unauthenticated")
    # A key opens the API and a token opens the MCP endpoint, never the other.
    if mcp_call(requester, url, key, {"method": "tools/list"}).status != 401:
        problems.append("an API key opened the MCP endpoint, want 401")
    if draw(requester, url, token, None, CONFIGURATION).status != 401:
        problems.append("an MCP token opened /v1/codes, want 401")
    return problems


def check_health(requester: Requester, url: str) -> list[str]:
    """Both health endpoints answer 200 without a key."""
    problems = []
    for path in ("/healthz", "/readyz"):
        status = requester("GET", f"{url}{path}", {}, None).status
        if status != 200:
            problems.append(f"{path} answered {status}, want 200")
    return problems


def check_closed(requester: Requester, url: str) -> list[str]:
    """Without a key setting the API is open to nobody."""
    problems = check_health(requester, url)
    response = draw(requester, url, None, None, CONFIGURATION)
    if response.status != 401 or problem_code(response) != "unauthenticated":
        problems.append(
            f"a call without keys configured answered {response.status}, want 401 unauthenticated"
        )
    response = draw(requester, url, "any-key-any-key-any-key-any-key-0", None, CONFIGURATION)
    if response.status != 401:
        problems.append(
            f"a call with a key but none configured answered {response.status}, want 401"
        )
    return problems + check_mcp_closed(requester, url)


def check_open(requester: Requester, url: str, metrics_url: str, key: str, token: str) -> list[str]:
    """With a key and a token the API draws, refuses what it should and counts the calls."""
    problems = check_health(requester, url)
    problems += check_mcp_open(requester, url, token, key)

    png = draw(requester, url, key, None, CONFIGURATION)
    if png.status != 200 or png.headers.get("content-type") != "image/png":
        problems.append(f"the PNG call answered {png.status} {png.headers.get('content-type')}")
    elif not png.body.startswith(PNG_MAGIC):
        problems.append("the PNG call answered a body that is no PNG")

    svg = draw(requester, url, key, "image/svg+xml", CONFIGURATION)
    if svg.status != 200 or svg.headers.get("content-type") != "image/svg+xml":
        problems.append(f"the SVG call answered {svg.status} {svg.headers.get('content-type')}")
    elif b"<svg" not in svg.body:
        problems.append("the SVG call answered a body that is no SVG")

    wrong = draw(requester, url, "wrong-key-wrong-key-wrong-key-wrong-00", None, CONFIGURATION)
    if wrong.status != 401 or problem_code(wrong) != "unauthenticated":
        problems.append(f"a wrong key answered {wrong.status}, want 401 unauthenticated")

    bad = draw(requester, url, key, None, b'{"v":1}')
    if bad.status != 400 or problem_code(bad) != "text_required":
        problems.append(f"a body without text answered {bad.status}, want 400 text_required")
    if key.encode() in bad.body:
        problems.append("an error answer holds the key")

    metrics = requester("GET", f"{metrics_url}/metrics", {}, None)
    if metrics.status != 200 or b"qarr_api_requests_total" not in metrics.body:
        problems.append(f"/metrics answered {metrics.status} without qarr_api_requests_total")
    if key.encode() in metrics.body:
        problems.append("/metrics holds the key")
    if token.encode() in metrics.body:
        problems.append("/metrics holds the token")
    if b"qarr_mcp_calls_total" not in metrics.body:
        problems.append("/metrics has no qarr_mcp_calls_total")
    if requester("GET", f"{url}/metrics", {}, None).status == 200:
        problems.append("/metrics is served on the API port")
    return problems


def default_runner(command: Sequence[str]) -> subprocess.CompletedProcess[str]:
    return subprocess.run(
        command, capture_output=True, text=True, check=False, timeout=STOP_SECONDS + 30
    )


def stop_gracefully(engine: str, name: str, runner: Runner = default_runner) -> list[str]:
    """Sends SIGTERM and expects the process to exit with 0."""
    killed = runner([engine, "kill", "--signal", "TERM", name])
    if killed.returncode != 0:
        return [f"{engine} kill failed with {killed.returncode}: {killed.stderr.strip()}"]
    waited = runner([engine, "wait", name])
    code = waited.stdout.strip()
    if waited.returncode != 0 or code != "0":
        return [f"after SIGTERM the exit code is {code or waited.returncode}, want 0"]
    return []


def requester_for(url: str) -> Callable[[], bool]:
    """A readiness check on the health path of an address."""

    def ready() -> bool:
        try:
            return request("GET", f"{url}/healthz", {}).status == 200
        except OSError:
            return False

    return ready


def check_case(engine: str, image: str, number: int, with_key: bool) -> list[str]:
    """Runs the image once, closed or with a key, and returns what is wrong."""
    label = "with a key and a token" if with_key else "without keys and tokens"
    api_port, metrics_port = free_port(), free_port()
    name = f"qarr-api-run-{number}-{api_port}"
    url = f"http://127.0.0.1:{api_port}"
    metrics_url = f"http://127.0.0.1:{metrics_port}"
    key = secrets.token_urlsafe(32)
    token = TOKEN_PREFIX + secrets.token_urlsafe(32)
    with tempfile.TemporaryDirectory(prefix="qarr-api-run-") as directory:
        keys_file = tokens_file = None
        if with_key:
            # The user in the container is not the user on the host, so both can read.
            Path(directory).chmod(0o755)
            keys_file = Path(directory) / "api-keys"
            keys_file.write_text(key + "\n", encoding="utf-8")
            keys_file.chmod(0o644)
            tokens_file = Path(directory) / "mcp-tokens"
            tokens_file.write_text(token_line("api-run", token) + "\n", encoding="utf-8")
            tokens_file.chmod(0o644)
        started = default_runner(
            run_command(engine, image, name, api_port, metrics_port, keys_file, tokens_file)
        )
        if started.returncode != 0:
            return [
                f"{label}: {engine} run failed with {started.returncode}: {started.stderr.strip()}"
            ]
        try:
            if not wait_until(requester_for(url)):
                logs = default_runner([engine, "logs", name])
                return [
                    f"{label}: the image is not healthy after {TIMEOUT_SECONDS:.0f} seconds",
                    logs.stdout + logs.stderr,
                ]
            problems = (
                check_open(request, url, metrics_url, key, token)
                if with_key
                else check_closed(request, url)
            )
            problems += stop_gracefully(engine, name)
            return [f"{label}: {line}" for line in problems]
        finally:
            default_runner([engine, "rm", "--force", name])


def main(argv: Sequence[str]) -> int:
    parser = argparse.ArgumentParser(description=(__doc__ or "").splitlines()[0])
    parser.add_argument("--engine", default="podman")
    parser.add_argument("--image", default=None)
    args = parser.parse_args(argv[1:])
    image = image_reference(args.engine, args.image)
    problems: list[str] = []
    for number, with_key in enumerate((False, True)):
        problems += check_case(args.engine, image, number, with_key)
    for problem in problems:
        print(problem, file=sys.stderr)
    if problems:
        return 1
    print(
        "api run: closed without keys and tokens, draws with a key, "
        "serves MCP with a token, counts, and exits 0 on SIGTERM"
    )
    return 0


if __name__ == "__main__":
    sys.exit(main(sys.argv))
