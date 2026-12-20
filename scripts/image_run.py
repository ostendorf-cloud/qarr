# SPDX-License-Identifier: Apache-2.0
"""Starts the built image of the site the way it ships and checks what it serves.

The image runs read-only as user 65532 without capabilities, on a free port. The script starts it
twice. With the links of the imprint and the privacy policy it fetches `/de-DE/`, `/en-US/` and
the old `/de/`. It expects the footer of the first two to link both addresses. Without them it
expects the footer to have no such link.
Both times it expects the security headers on the pages and a policy that names no other origin.
Then it loads the site in Chromium under that policy (apps/site/scripts/image-csp.ts) and stops
the container.

Usage:
    python scripts/image_run.py --engine podman [--image qarr-site:local]
"""

from __future__ import annotations

import argparse
import os
import re
import socket
import subprocess
import sys
import time
import urllib.error
import urllib.request
from collections.abc import Callable, Mapping, Sequence
from dataclasses import dataclass
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
IMAGE = "qarr-site:local"
IMPRINT = "https://legal.example.test/imprint"
PRIVACY = "https://legal.example.test/privacy"
PAGES = ("/de-DE/", "/en-US/", "/de/")
# The old address forwards in the browser. It has no footer, but it gets the same headers.
FORWARDING = ("/de/",)
REQUIRED_HEADERS = (
    "content-security-policy",
    "x-content-type-options",
    "referrer-policy",
    "cross-origin-opener-policy",
)
TIMEOUT_SECONDS = 60.0
INTERVAL_SECONDS = 1.0

Fetch = Callable[[str], tuple[int, Mapping[str, str], str]]


def image_reference(engine: str, image: str | None) -> str:
    """The name of the built image as the engine knows it.

    Compose names the image `qarr-site:local`. Podman stores it below `localhost/`, and Docker
    stores it without a registry. A name without a registry is not a local image for Podman.
    """
    if image:
        return image
    return f"localhost/{IMAGE}" if engine == "podman" else IMAGE


def free_port() -> int:
    """Asks the system for a port nothing listens on."""
    with socket.socket(socket.AF_INET, socket.SOCK_STREAM) as sock:
        sock.bind(("127.0.0.1", 0))
        return int(sock.getsockname()[1])


@dataclass(frozen=True)
class Case:
    """One run of the image: its name and the legal links it gets, empty for none."""

    name: str
    imprint: str
    privacy: str


CASES = (Case("with links", IMPRINT, PRIVACY), Case("without links", "", ""))


def run_command(engine: str, image: str, name: str, port: int, case: Case) -> list[str]:
    """The command that starts the image read-only, as user 65532, with no capability."""
    command = [
        engine, "run", "--detach", "--rm",
        "--name", name,
        "--read-only",
        "--user", "65532:65532",
        "--cap-drop", "ALL",
        "--security-opt", "no-new-privileges",
        "--publish", f"127.0.0.1:{port}:3000",
        "--env", f"STATIC_SERVER_PUBLIC_URL=http://127.0.0.1:{port}",
    ]  # fmt: skip
    if case.imprint:
        command += ["--env", f"STATIC_SERVER_VAR_IMPRINT_URL={case.imprint}"]
    if case.privacy:
        command += ["--env", f"STATIC_SERVER_VAR_PRIVACY_URL={case.privacy}"]
    return [*command, image]


def footer_links(html: str) -> list[str]:
    """The addresses of the links in the footer of a page."""
    footer = re.search(r"<footer.*?</footer>", html, re.DOTALL)
    if footer is None:
        return []
    return re.findall(r'href="([^"]*)"', footer.group(0))


def check_page(
    path: str, status: int, headers: Mapping[str, str], html: str, case: Case
) -> list[str]:
    """What is wrong with one page, as lines that name the page."""
    problems: list[str] = []
    if status != 200:
        problems.append(f"{path}: answered {status}")
    lower = {key.lower(): value for key, value in headers.items()}
    for header in REQUIRED_HEADERS:
        if header not in lower:
            problems.append(f"{path}: the header {header} is missing")
    policy = lower.get("content-security-policy", "")
    if re.search(r"https?://", policy):
        problems.append(f"{path}: the policy names another origin: {policy}")
    if "unsafe-inline" in re.sub(r"style-src[^;]*", "", policy):
        problems.append(f"{path}: the policy allows inline code")
    if "__ss_" in html:
        problems.append(f"{path}: a placeholder of the build is left in the page")
    if path in FORWARDING:
        return problems
    links = footer_links(html)
    for address in (case.imprint, case.privacy):
        if address and address not in links:
            problems.append(f"{path}: the footer does not link {address}")
    if not case.imprint and not case.privacy and any("legal" in link for link in links):
        problems.append(f"{path}: the footer links a legal page that was not set")
    return problems


def fetch(url: str) -> tuple[int, Mapping[str, str], str]:
    """Requests an address and returns the status, the headers and the body."""
    try:
        with urllib.request.urlopen(url, timeout=10) as response:  # noqa: S310
            return response.status, dict(response.headers), response.read().decode("utf-8")
    except urllib.error.HTTPError as error:
        return error.code, dict(error.headers), error.read().decode("utf-8", "replace")


def wait_until(
    check: Callable[[], bool],
    timeout: float = TIMEOUT_SECONDS,
    interval: float = INTERVAL_SECONDS,
    clock: Callable[[], float] = time.monotonic,
    sleep: Callable[[float], None] = time.sleep,
) -> bool:
    """Calls check until it returns True or the timeout passed."""
    deadline = clock() + timeout
    while True:
        if check():
            return True
        if clock() >= deadline:
            return False
        sleep(interval)


def healthy(url: str, requester: Fetch = fetch) -> bool:
    """Whether the health path answers 200."""
    try:
        return requester(f"{url}/healthz")[0] == 200
    except urllib.error.URLError, OSError:
        return False


def check_case(engine: str, image: str, case: Case, number: int) -> list[str]:
    """Runs the image for one case and returns what is wrong."""
    port = free_port()
    name = f"qarr-image-run-{number}-{port}"
    url = f"http://127.0.0.1:{port}"
    started = subprocess.run(
        run_command(engine, image, name, port, case), capture_output=True, text=True, check=False
    )
    if started.returncode != 0:
        return [
            f"{case.name}: {engine} run failed with {started.returncode}: {started.stderr.strip()}"
        ]
    try:
        if not wait_until(lambda: healthy(url)):
            logs = subprocess.run(
                [engine, "logs", name], capture_output=True, text=True, check=False
            )
            return [
                f"{case.name}: the image is not healthy after {TIMEOUT_SECONDS:.0f} seconds",
                logs.stdout + logs.stderr,
            ]
        problems = []
        for path in PAGES:
            status, headers, html = fetch(f"{url}{path}")
            problems += [
                f"{case.name}: {line}" for line in check_page(path, status, headers, html, case)
            ]
        if case.imprint:
            problems += browser_check(url, case)
        return problems
    finally:
        subprocess.run([engine, "rm", "--force", name], check=False, capture_output=True)


def browser_check(url: str, case: Case) -> list[str]:
    """Loads the site in Chromium under its policy."""
    result = subprocess.run(
        ["pnpm", "--filter", "@qarr/site", "exec", "node", "scripts/image-csp.ts", url],
        cwd=ROOT,
        capture_output=True,
        text=True,
        check=False,
        env={**os.environ, "IMPRINT_URL": case.imprint, "PRIVACY_URL": case.privacy},
    )
    if result.returncode == 0:
        return []
    return [
        f"{case.name}: {line}" for line in (result.stderr or result.stdout).splitlines() if line
    ]


def main(argv: Sequence[str]) -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--engine", default="podman")
    parser.add_argument("--image", default=None)
    args = parser.parse_args(argv[1:])
    problems: list[str] = []
    for number, case in enumerate(CASES):
        problems += check_case(args.engine, image_reference(args.engine, args.image), case, number)
    for problem in problems:
        print(problem, file=sys.stderr)
    if problems:
        return 1
    print("image run: the pages answer with their headers, the footer follows the settings")
    return 0


if __name__ == "__main__":
    sys.exit(main(sys.argv))
