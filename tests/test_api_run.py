# SPDX-License-Identifier: Apache-2.0
import base64
import hashlib
import json
import subprocess
import sys
import unittest
from collections.abc import Mapping, Sequence
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent.parent / "scripts"))

import api_run  # noqa: E402
from api_run import Response  # noqa: E402

KEY = "k" * 43
TOKEN = "qarr_" + "t" * 43
URL = "http://api.test"
METRICS = "http://metrics.test"
PROBLEM_HEADERS = {"content-type": "application/problem+json"}


def problem(status: int, code: str) -> Response:
    return Response(status, PROBLEM_HEADERS, json.dumps({"status": status, "code": code}).encode())


class FakeApi:
    """Answers like the API does, with a few things that a test can break."""

    def __init__(self, keys: tuple[str, ...], tokens: tuple[str, ...] = (), **breaks: bool) -> None:
        self.keys = keys
        self.tokens = tokens
        self.breaks = breaks
        self.calls: list[tuple[str, str]] = []

    def __call__(
        self, method: str, url: str, headers: Mapping[str, str], body: bytes | None
    ) -> Response:
        self.calls.append((method, url))
        path = url.removeprefix(URL).removeprefix(METRICS)
        if path in ("/healthz", "/readyz"):
            return Response(503 if self.breaks.get("unhealthy") else 200)
        if path == "/metrics":
            if url.startswith(URL):
                return Response(200 if self.breaks.get("metrics_on_api") else 404)
            text = b"qarr_api_requests_total 1\n"
            if not self.breaks.get("no_mcp_metric"):
                text += b"qarr_mcp_calls_total 1\n"
            if self.breaks.get("key_leak"):
                text += KEY.encode()
            if self.breaks.get("token_leak"):
                text += TOKEN.encode()
            return Response(200, {}, text)
        auth = headers.get("Authorization", "").removeprefix("Bearer ")
        if path == "/v1/mcp":
            return self.mcp(auth, body)
        if auth not in self.keys:
            return problem(401, "unauthenticated")
        if body == b'{"v":1}':
            return problem(400, "text_required")
        if headers.get("Accept") == "image/svg+xml":
            return Response(200, {"content-type": "image/svg+xml"}, b"<svg></svg>")
        if self.breaks.get("not_png"):
            return Response(200, {"content-type": "image/png"}, b"GIF89a")
        return Response(200, {"content-type": "image/png"}, api_run.PNG_MAGIC + b"data")

    def mcp(self, auth: str, body: bytes | None) -> Response:
        if auth not in self.tokens and not self.breaks.get("mcp_open"):
            return problem(401, "unauthenticated")
        message = json.loads(body or b"{}")
        if message.get("method") == "initialize":
            return Response(200, {}, b'{"result":{"serverInfo":{"name":"qarr"}}}')
        picture = base64.b64encode(api_run.PNG_MAGIC + b"data").decode()
        if self.breaks.get("mcp_no_image"):
            content = [{"type": "text", "text": "{}"}]
        else:
            content = [{"type": "image", "mimeType": "image/png", "data": picture}]
        if self.breaks.get("mcp_token_leak"):
            content.append({"type": "text", "text": TOKEN})
        return Response(200, {}, json.dumps({"result": {"content": content}}).encode())


class RunCommand(unittest.TestCase):
    def test_it_starts_read_only_as_65532_without_capabilities(self) -> None:
        command = api_run.run_command("docker", "img", "n", 1111, 2222, None)
        text = " ".join(command)
        for part in ("--read-only", "--user 65532:65532", "--cap-drop ALL", "no-new-privileges"):
            self.assertIn(part, text)
        self.assertIn("127.0.0.1:1111:8080", command)
        self.assertIn("127.0.0.1:2222:9090", command)
        self.assertEqual(command[-1], "img")

    def test_without_a_keys_file_the_setting_is_not_passed(self) -> None:
        command = api_run.run_command("docker", "img", "n", 1, 2, None)
        self.assertFalse(any("QARR_API_KEYS_FILE" in part for part in command))
        self.assertNotIn("--volume", command)

    def test_a_keys_file_is_mounted_read_only_and_named(self) -> None:
        command = api_run.run_command("docker", "img", "n", 1, 2, Path("/tmp/keys"))
        self.assertIn(f"/tmp/keys:{api_run.KEYS_PATH}:ro", command)
        self.assertIn(f"QARR_API_KEYS_FILE={api_run.KEYS_PATH}", command)

    def test_a_tokens_file_is_mounted_read_only_and_named(self) -> None:
        command = api_run.run_command("docker", "img", "n", 1, 2, None, Path("/tmp/tokens"))
        self.assertIn(f"/tmp/tokens:{api_run.TOKENS_PATH}:ro", command)
        self.assertIn(f"QARR_MCP_TOKENS_FILE={api_run.TOKENS_PATH}", command)
        self.assertFalse(any("QARR_API_KEYS_FILE" in part for part in command))

    def test_without_a_tokens_file_the_setting_is_not_passed(self) -> None:
        command = api_run.run_command("docker", "img", "n", 1, 2, Path("/tmp/keys"))
        self.assertFalse(any("QARR_MCP_TOKENS_FILE" in part for part in command))

    def test_the_container_is_kept_until_its_exit_code_is_read(self) -> None:
        self.assertNotIn("--rm", api_run.run_command("docker", "img", "n", 1, 2, None))

    def test_the_image_name_depends_on_the_engine(self) -> None:
        self.assertEqual(api_run.image_reference("podman", None), "localhost/qarr-api:local")
        self.assertEqual(api_run.image_reference("docker", None), "qarr-api:local")
        self.assertEqual(api_run.image_reference("docker", "x:1"), "x:1")


class ProblemCode(unittest.TestCase):
    def test_the_code_of_a_problem_is_read(self) -> None:
        self.assertEqual(api_run.problem_code(problem(401, "unauthenticated")), "unauthenticated")

    def test_another_content_type_has_no_code(self) -> None:
        response = Response(401, {"content-type": "application/json"}, b'{"code":"x"}')
        self.assertIsNone(api_run.problem_code(response))

    def test_a_body_that_is_no_json_has_no_code(self) -> None:
        self.assertIsNone(api_run.problem_code(Response(400, PROBLEM_HEADERS, b"not json")))
        self.assertIsNone(api_run.problem_code(Response(400, PROBLEM_HEADERS, b"[1]")))


class Closed(unittest.TestCase):
    def test_a_closed_api_has_no_problem(self) -> None:
        self.assertEqual(api_run.check_closed(FakeApi(()), URL), [])

    def test_an_api_that_answers_a_call_without_a_key_is_a_problem(self) -> None:
        # The fake treats an empty key as a valid one, so a call without a header gets through.
        problems = api_run.check_closed(FakeApi(("",)), URL)
        self.assertEqual(
            problems, ["a call without keys configured answered 200, want 401 unauthenticated"]
        )

    def test_an_unhealthy_api_is_named(self) -> None:
        problems = api_run.check_closed(FakeApi((), unhealthy=True), URL)
        self.assertEqual(
            problems, ["/healthz answered 503, want 200", "/readyz answered 503, want 200"]
        )

    def test_an_api_that_opens_for_any_key_is_a_problem(self) -> None:
        problems = api_run.check_closed(FakeApi(("any-key-any-key-any-key-any-key-0",)), URL)
        self.assertEqual(len(problems), 1)
        self.assertIn("none configured", problems[0])


class TokenLine(unittest.TestCase):
    def test_the_line_has_name_scope_expiry_and_the_sha256_of_the_whole_token(self) -> None:
        name, scope, expires, digest = api_run.token_line("agent", TOKEN).split(" ")
        self.assertEqual((name, scope, expires), ("agent", "write", api_run.TOKEN_EXPIRY))
        self.assertEqual(digest, hashlib.sha256(TOKEN.encode()).hexdigest())

    def test_the_line_does_not_hold_the_token(self) -> None:
        self.assertNotIn(TOKEN, api_run.token_line("agent", TOKEN))


class McpClosed(unittest.TestCase):
    def test_a_closed_endpoint_has_no_problem(self) -> None:
        self.assertEqual(api_run.check_mcp_closed(FakeApi(()), URL), [])

    def test_an_endpoint_that_answers_without_a_token_is_a_problem(self) -> None:
        problems = api_run.check_mcp_closed(FakeApi((), mcp_open=True), URL)
        self.assertEqual(len(problems), 2)
        self.assertIn("answered 200, want 401 unauthenticated", problems[0])

    def test_the_closed_case_of_the_api_checks_the_endpoint_too(self) -> None:
        problems = api_run.check_closed(FakeApi((), mcp_open=True), URL)
        self.assertEqual(len(problems), 2)


class McpOpen(unittest.TestCase):
    def check(self, tokens: tuple[str, ...] = (TOKEN,), **breaks: bool) -> list[str]:
        api = FakeApi((KEY,), tokens, **breaks)
        return api_run.check_mcp_open(api, URL, TOKEN, KEY)

    def test_a_working_endpoint_has_no_problem(self) -> None:
        self.assertEqual(self.check(), [])

    def test_a_token_that_is_refused_is_named(self) -> None:
        problems = self.check(tokens=())
        self.assertTrue(any(line.startswith("MCP initialize answered 401") for line in problems))
        self.assertTrue(any(line.startswith("MCP create_code answered 401") for line in problems))

    def test_an_answer_without_an_image_is_named(self) -> None:
        self.assertEqual(
            self.check(mcp_no_image=True), ["MCP create_code answered 200 without a PNG image"]
        )

    def test_a_token_in_an_answer_is_named(self) -> None:
        self.assertEqual(self.check(mcp_token_leak=True), ["an MCP answer holds the token"])

    def test_an_endpoint_that_opens_for_any_token_or_a_key_is_named(self) -> None:
        problems = self.check(mcp_open=True)
        self.assertEqual(
            problems,
            [
                "a wrong MCP token answered 200, want 401 unauthenticated",
                "an API key opened the MCP endpoint, want 401",
            ],
        )


class Open(unittest.TestCase):
    def check(self, **breaks: bool) -> list[str]:
        api = FakeApi((KEY,), (TOKEN,), **breaks)
        return api_run.check_open(api, URL, METRICS, KEY, TOKEN)

    def test_a_working_api_has_no_problem(self) -> None:
        self.assertEqual(self.check(), [])

    def test_a_body_that_is_no_png_is_named(self) -> None:
        self.assertEqual(self.check(not_png=True), ["the PNG call answered a body that is no PNG"])

    def test_a_key_in_the_metrics_is_named(self) -> None:
        self.assertEqual(self.check(key_leak=True), ["/metrics holds the key"])

    def test_a_token_in_the_metrics_is_named(self) -> None:
        self.assertEqual(self.check(token_leak=True), ["/metrics holds the token"])

    def test_missing_mcp_metrics_are_named(self) -> None:
        self.assertEqual(self.check(no_mcp_metric=True), ["/metrics has no qarr_mcp_calls_total"])

    def test_the_endpoint_is_checked_with_the_token(self) -> None:
        problems = self.check(mcp_no_image=True)
        self.assertEqual(problems, ["MCP create_code answered 200 without a PNG image"])

    def test_metrics_on_the_api_port_are_named(self) -> None:
        self.assertEqual(self.check(metrics_on_api=True), ["/metrics is served on the API port"])

    def test_a_key_that_is_refused_is_named(self) -> None:
        problems = api_run.check_open(FakeApi(("another-key",), (TOKEN,)), URL, METRICS, KEY, TOKEN)
        self.assertTrue(any(line.startswith("the PNG call answered 401") for line in problems))
        self.assertTrue(any(line.startswith("the SVG call answered 401") for line in problems))


class Stopping(unittest.TestCase):
    def runner(self, kill: int, wait_out: str, wait: int = 0) -> api_run.Runner:
        def run(command: Sequence[str]) -> subprocess.CompletedProcess[str]:
            if command[1] == "kill":
                return subprocess.CompletedProcess(command, kill, "", "no such container")
            return subprocess.CompletedProcess(command, wait, wait_out, "")

        return run

    def test_exit_code_0_after_sigterm_is_fine(self) -> None:
        self.assertEqual(api_run.stop_gracefully("docker", "n", self.runner(0, "0\n")), [])

    def test_another_exit_code_is_named(self) -> None:
        problems = api_run.stop_gracefully("docker", "n", self.runner(0, "137\n"))
        self.assertEqual(problems, ["after SIGTERM the exit code is 137, want 0"])

    def test_a_failed_kill_is_named(self) -> None:
        problems = api_run.stop_gracefully("docker", "n", self.runner(1, ""))
        self.assertEqual(problems, ["docker kill failed with 1: no such container"])

    def test_sigterm_is_what_is_sent(self) -> None:
        sent: list[Sequence[str]] = []

        def run(command: Sequence[str]) -> subprocess.CompletedProcess[str]:
            sent.append(command)
            return subprocess.CompletedProcess(command, 0, "0\n", "")

        api_run.stop_gracefully("podman", "n", run)
        self.assertEqual(list(sent[0]), ["podman", "kill", "--signal", "TERM", "n"])


if __name__ == "__main__":
    unittest.main()
