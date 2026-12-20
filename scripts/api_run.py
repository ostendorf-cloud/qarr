# SPDX-License-Identifier: Apache-2.0
"""Starts the built image of the API the way it ships and checks what it serves.

The image runs read-only as user 65532 without capabilities, on free ports. The script starts it
twice. Without a key the API is closed: both health endpoints answer 200 and a call to
`/v1/codes` gets 401. With a key from a mounted file a call draws a PNG and an SVG, a wrong key
gets 401, a body without text gets 400 as `application/problem+json`, and `/metrics` on the
metrics port counts the calls and holds no key. Each time the script then sends SIGTERM and
expects the exit code 0.

Usage:
    python scripts/api_run.py --engine podman [--image qarr-api:local]
"""

from __future__ import annotations

import argparse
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
    engine: str, image: str, name: str, api_port: int, metrics_port: int, keys_file: Path | None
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
    return problems


def check_open(requester: Requester, url: str, metrics_url: str, key: str) -> list[str]:
    """With a key the API draws, refuses what it should and counts the calls."""
    problems = check_health(requester, url)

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
    label = "with a key" if with_key else "without keys"
    api_port, metrics_port = free_port(), free_port()
    name = f"qarr-api-run-{number}-{api_port}"
    url = f"http://127.0.0.1:{api_port}"
    metrics_url = f"http://127.0.0.1:{metrics_port}"
    key = secrets.token_urlsafe(32)
    with tempfile.TemporaryDirectory(prefix="qarr-api-run-") as directory:
        keys_file = None
        if with_key:
            # The user in the container is not the user on the host, so both can read.
            Path(directory).chmod(0o755)
            keys_file = Path(directory) / "api-keys"
            keys_file.write_text(key + "\n", encoding="utf-8")
            keys_file.chmod(0o644)
        started = default_runner(
            run_command(engine, image, name, api_port, metrics_port, keys_file)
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
                check_open(request, url, metrics_url, key)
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
    print("api run: closed without keys, draws with a key, counts, and exits 0 on SIGTERM")
    return 0


if __name__ == "__main__":
    sys.exit(main(sys.argv))
