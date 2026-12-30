# SPDX-License-Identifier: Apache-2.0
"""Starts the built image of the site or of the docs the way it ships and checks what it serves.

The image runs read-only as user 65532 without capabilities, on a free port. The script starts it
twice. The site has an imprint and a privacy page of its own. In the first run it also gets made-up
operator values and settings of the privacy page, and the script expects both pages in both
languages to show the operator and the blocks on hosting, Cloudflare and server logs. In the second
run it expects both pages to show their title and no operator. In both languages it fetches the
start page of the site and the first page of the docs. With the links of the imprint and the
privacy policy it expects the footer to link both addresses, and without them to have no such link.
The site also gets the address of the documentation and expects the header and the footer to link
it, and to have no such link without it. Both times it expects the security headers on the pages
and a policy that names no other origin. `/` and `/de-DE/` of the docs have to lead to the first
page of their language. Then it loads the site in Chromium under that policy
(apps/site/scripts/image-csp.ts in both runs, apps/docs/scripts/image-csp.ts in the run with the
links) and stops the container.

Usage:
    python scripts/image_run.py --engine podman [--kind site|docs] [--image qarr-site:local]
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
IMPRINT = "https://legal.example.test/imprint"
PRIVACY = "https://legal.example.test/privacy"
DOCS = "https://docs.example.test"
PAGES = ("/de-DE/", "/en-US/")
# The start of each language of the docs, and the page it leads to.
DOCS_ROOTS = {
    "/": "/getting-started/make-your-first-code",
    "/de-DE/": "/de-DE/getting-started/make-your-first-code",
}
# Made-up values: no name and no address of a person is in the repository.
OPERATOR = {
    "NAME": "Example Operator",
    "STREET": "Example Street 1",
    "POSTAL_CODE": "12345",
    "CITY": "Example City",
    "EMAIL": "legal@example.test",
}
# The settings that choose the blocks of the privacy page.
# The rented server is left out: it hides the text of the own hardware, which the check looks for.
PRIVACY_SETTINGS = ("SELF_HOSTING", "CLOUDFLARE", "HETZNER_MAIL")
# The legal pages of the site with their headings, and the headings that the settings add.
LEGAL_PAGES = {
    "/de-DE/imprint/": ("Impressum", ()),
    "/en-US/imprint/": ("Imprint", ()),
    "/de-DE/privacy/": (
        "Datenschutzerklärung",
        (
            "Hosting auf eigener Hardware",
            "Auslieferung über Cloudflare",
            "Server-Log-Dateien",
        ),
    ),
    "/en-US/privacy/": (
        "Privacy policy",
        ("Hosting on our own hardware", "Delivery through Cloudflare", "Server log files"),
    ),
}
REQUIRED_HEADERS = (
    "content-security-policy",
    "x-content-type-options",
    "referrer-policy",
    "cross-origin-opener-policy",
)
TIMEOUT_SECONDS = 60.0
INTERVAL_SECONDS = 1.0

Fetch = Callable[[str], tuple[int, Mapping[str, str], str]]


@dataclass(frozen=True)
class Kind:
    """An image the script can check: its name, its web package and the settings it reads."""

    name: str
    image: str
    package: str
    # Whether the image reads the address of the documentation.
    has_docs_link: bool
    # The pages whose footer is checked. The first page of a language of the docs only leads on.
    pages: tuple[str, ...] = PAGES


DOCS_PAGES = tuple(DOCS_ROOTS.values())
KINDS = {
    "site": Kind("site", "qarr-site:local", "@qarr/site", True),
    "docs": Kind("docs", "qarr-docs:local", "@qarr/docs", False, DOCS_PAGES),
}


def image_reference(engine: str, image: str | None, kind: str = "site") -> str:
    """The name of the built image as the engine knows it.

    Compose names the image `qarr-site:local`. Podman stores it below `localhost/`, and Docker
    stores it without a registry. A name without a registry is not a local image for Podman.
    """
    if image:
        return image
    default = KINDS[kind].image
    return f"localhost/{default}" if engine == "podman" else default


def free_port() -> int:
    """Asks the system for a port nothing listens on."""
    with socket.socket(socket.AF_INET, socket.SOCK_STREAM) as sock:
        sock.bind(("127.0.0.1", 0))
        return int(sock.getsockname()[1])


@dataclass(frozen=True)
class Case:
    """One run of the image: its name and the links it gets, empty for none."""

    name: str
    imprint: str
    privacy: str
    # The address of the documentation, which only the site reads.
    docs: str = ""
    # Whether the site gets the made-up operator and the settings of the privacy page.
    operator: bool = False


CASES = (
    Case("with links", IMPRINT, PRIVACY, DOCS, operator=True),
    Case("without links", "", "", ""),
)


def run_command(
    engine: str, image: str, name: str, port: int, case: Case, kind: Kind = KINDS["site"]
) -> list[str]:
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
    if case.docs and kind.has_docs_link:
        command += ["--env", f"STATIC_SERVER_VAR_DOCS_URL={case.docs}"]
    if case.operator and kind.name == "site":
        for name, value in OPERATOR.items():
            command += ["--env", f"STATIC_SERVER_VAR_OPERATOR_{name}={value}"]
        for name in PRIVACY_SETTINGS:
            command += ["--env", f"STATIC_SERVER_VAR_PRIVACY_{name}=on"]
    return [*command, image]


def links_in(element: str, html: str) -> list[str]:
    """The addresses of the links in the first header or footer of a page."""
    part = re.search(rf"<{element}\b.*?</{element}>", html, re.DOTALL)
    if part is None:
        return []
    return re.findall(r'href="([^"]*)"', part.group(0))


def check_page(
    path: str,
    status: int,
    headers: Mapping[str, str],
    html: str,
    case: Case,
    kind: Kind = KINDS["site"],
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
    links = links_in("footer", html)
    for address in (case.imprint, case.privacy):
        if address and address not in links:
            problems.append(f"{path}: the footer does not link {address}")
    if not case.imprint and not case.privacy and any("legal" in link for link in links):
        problems.append(f"{path}: the footer links a legal page that was not set")
    if kind.has_docs_link:
        for element in ("header", "footer"):
            links = links_in(element, html)
            if case.docs and case.docs not in links:
                problems.append(
                    f"{path}: the {element} does not link the documentation {case.docs}"
                )
            if not case.docs and any("docs." in link for link in links):
                problems.append(f"{path}: the {element} links the documentation, which was not set")
    return problems


def check_legal(path: str, status: int, html: str, case: Case) -> list[str]:
    """What is wrong with the imprint or the privacy page of the site."""
    title, headings = LEGAL_PAGES[path]
    problems: list[str] = []
    if status != 200:
        problems.append(f"{path}: answered {status}")
    if "__ss_" in html:
        problems.append(f"{path}: a placeholder of the build is left in the page")
    if not re.search(rf"<h1[^>]*>\s*{title}\s*</h1>", html):
        problems.append(f"{path}: the page has no heading {title}")
    if case.operator:
        if OPERATOR["NAME"] not in html:
            problems.append(f"{path}: the page does not name {OPERATOR['NAME']}")
        problems += [
            f"{path}: the page lacks the heading {heading}"
            for heading in headings
            if heading not in html
        ]
    else:
        if "data-ss-operator" in html:
            problems.append(f"{path}: the page shows an operator block without operator values")
        if "mailto:" in html:
            problems.append(f"{path}: the page has an email link without operator values")
    return problems


def check_root(path: str, status: int, headers: Mapping[str, str], html: str) -> list[str]:
    """What is wrong with the start of a language of the docs, which leads to its first page."""
    problems: list[str] = []
    if status != 200:
        problems.append(f"{path}: answered {status}")
    lower = {key.lower() for key in headers}
    for header in REQUIRED_HEADERS:
        if header not in lower:
            problems.append(f"{path}: the header {header} is missing")
    target = DOCS_ROOTS[path]
    refresh = re.search(r'<meta http-equiv="refresh" content="0; url=([^"]*)"', html)
    if refresh is None or refresh.group(1).rstrip("/") != target:
        problems.append(f"{path}: the page does not lead to {target}")
    if "__ss_" in html:
        problems.append(f"{path}: a placeholder of the build is left in the page")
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


def check_case(
    engine: str, image: str, case: Case, number: int, kind: Kind = KINDS["site"]
) -> list[str]:
    """Runs the image for one case and returns what is wrong."""
    port = free_port()
    name = f"qarr-image-run-{kind.name}-{number}-{port}"
    url = f"http://127.0.0.1:{port}"
    started = subprocess.run(
        run_command(engine, image, name, port, case, kind),
        capture_output=True,
        text=True,
        check=False,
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
        for path in kind.pages:
            status, headers, html = fetch(f"{url}{path}")
            problems += [
                f"{case.name}: {line}"
                for line in check_page(path, status, headers, html, case, kind)
            ]
        if kind.name == "site":
            for path in LEGAL_PAGES:
                status, headers, html = fetch(f"{url}{path}")
                problems += [
                    f"{case.name}: {line}"
                    for line in check_page(path, status, headers, html, case, kind)
                    + check_legal(path, status, html, case)
                ]
        if kind.name == "docs":
            for path in DOCS_ROOTS:
                status, headers, html = fetch(f"{url}{path}")
                problems += [
                    f"{case.name}: {line}" for line in check_root(path, status, headers, html)
                ]
        if case.imprint or kind.name == "site":
            problems += browser_check(url, case, kind)
        return problems
    finally:
        subprocess.run([engine, "rm", "--force", name], check=False, capture_output=True)


def browser_check(url: str, case: Case, kind: Kind = KINDS["site"]) -> list[str]:
    """Loads the site in Chromium under its policy."""
    result = subprocess.run(
        ["pnpm", "--filter", kind.package, "exec", "node", "scripts/image-csp.ts", url],
        cwd=ROOT,
        capture_output=True,
        text=True,
        check=False,
        env={
            **os.environ,
            "IMPRINT_URL": case.imprint,
            "PRIVACY_URL": case.privacy,
            "DOCS_URL": case.docs,
            "OPERATOR_NAME": OPERATOR["NAME"] if case.operator else "",
        },
    )
    if result.returncode == 0:
        return []
    return [
        f"{case.name}: {line}" for line in (result.stderr or result.stdout).splitlines() if line
    ]


def main(argv: Sequence[str]) -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--engine", default="podman")
    parser.add_argument("--kind", choices=sorted(KINDS), default="site")
    parser.add_argument("--image", default=None)
    args = parser.parse_args(argv[1:])
    kind = KINDS[args.kind]
    image = image_reference(args.engine, args.image, kind.name)
    problems: list[str] = []
    for number, case in enumerate(CASES):
        problems += check_case(args.engine, image, case, number, kind)
    for problem in problems:
        print(problem, file=sys.stderr)
    if problems:
        return 1
    print(
        f"image run ({kind.name}): the pages answer with their headers, "
        "the links and the legal pages follow the settings"
    )
    return 0


if __name__ == "__main__":
    sys.exit(main(sys.argv))
