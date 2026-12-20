# SPDX-License-Identifier: Apache-2.0
import sys
import unittest
import urllib.error
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent.parent / "scripts"))

import image_run  # noqa: E402

HEADERS = {
    "Content-Security-Policy": "default-src 'none'; script-src 'self' 'sha256-abc'",
    "X-Content-Type-Options": "nosniff",
    "Referrer-Policy": "no-referrer",
    "Cross-Origin-Opener-Policy": "same-origin",
}
LINKED = image_run.CASES[0]
BARE = image_run.CASES[1]


def page(*links: str) -> str:
    items = "".join(f'<a href="{link}">x</a>' for link in links)
    return f'<html><body><a href="/de-DE/">top</a><footer>{items}</footer></body></html>'


class CheckPage(unittest.TestCase):
    def test_a_page_with_both_links_and_all_headers_has_no_problem(self) -> None:
        html = page(image_run.IMPRINT, image_run.PRIVACY)
        self.assertEqual(image_run.check_page("/de-DE/", 200, HEADERS, html, LINKED), [])

    def test_a_missing_link_is_named(self) -> None:
        problems = image_run.check_page("/de-DE/", 200, HEADERS, page(image_run.IMPRINT), LINKED)
        self.assertEqual(problems, [f"/de-DE/: the footer does not link {image_run.PRIVACY}"])

    def test_the_old_address_needs_no_footer_but_the_headers(self) -> None:
        self.assertEqual(image_run.check_page("/de/", 200, HEADERS, "<p>x</p>", LINKED), [])
        problems = image_run.check_page("/de/", 200, {}, "<p>x</p>", LINKED)
        self.assertIn("/de/: the header referrer-policy is missing", problems)

    def test_a_link_in_the_header_is_no_footer_link(self) -> None:
        self.assertEqual(image_run.footer_links(page()), [])
        self.assertEqual(image_run.footer_links("<p>no footer</p>"), [])

    def test_a_missing_header_and_a_bad_status_are_named(self) -> None:
        headers = {key: value for key, value in HEADERS.items() if key != "Referrer-Policy"}
        problems = image_run.check_page("/en-US/", 404, headers, page(), BARE)
        self.assertIn("/en-US/: answered 404", problems)
        self.assertIn("/en-US/: the header referrer-policy is missing", problems)

    def test_a_policy_that_names_another_origin_is_a_problem(self) -> None:
        headers = {**HEADERS, "Content-Security-Policy": "img-src 'self' https://cdn.example.test"}
        problems = image_run.check_page("/de-DE/", 200, headers, page(), BARE)
        self.assertTrue(any("another origin" in line for line in problems))

    def test_a_policy_that_allows_inline_code_is_a_problem(self) -> None:
        headers = {**HEADERS, "Content-Security-Policy": "script-src 'self' 'unsafe-inline'"}
        problems = image_run.check_page("/de-DE/", 200, headers, page(), BARE)
        self.assertTrue(any("inline code" in line for line in problems))

    def test_a_placeholder_left_in_the_page_is_a_problem(self) -> None:
        problems = image_run.check_page(
            "/de-DE/", 200, HEADERS, page("https://__ss_imprint_url__.invalid"), BARE
        )
        self.assertTrue(any("placeholder" in line for line in problems))

    def test_a_footer_without_settings_has_no_legal_link(self) -> None:
        problems = image_run.check_page(
            "/de-DE/", 200, HEADERS, page("https://legal.example.test/x"), BARE
        )
        self.assertTrue(any("was not set" in line for line in problems))


class RunCommand(unittest.TestCase):
    def test_the_image_runs_read_only_as_an_unprivileged_user(self) -> None:
        command = image_run.run_command("podman", "img", "n", 1234, LINKED)
        for part in ("--read-only", "--cap-drop", "ALL", "65532:65532", "no-new-privileges"):
            self.assertIn(part, command)
        self.assertIn("127.0.0.1:1234:3000", command)
        self.assertIn(f"STATIC_SERVER_VAR_IMPRINT_URL={image_run.IMPRINT}", command)
        self.assertEqual(command[-1], "img")

    def test_a_case_without_links_sets_no_variable(self) -> None:
        command = image_run.run_command("podman", "img", "n", 1234, BARE)
        self.assertFalse(any("VAR_" in part for part in command))


class ImageReference(unittest.TestCase):
    def test_podman_keeps_a_built_image_below_localhost(self) -> None:
        self.assertEqual(image_run.image_reference("podman", None), "localhost/qarr-site:local")

    def test_docker_has_no_registry_in_the_name(self) -> None:
        self.assertEqual(image_run.image_reference("docker", None), "qarr-site:local")

    def test_an_image_from_the_command_line_wins(self) -> None:
        self.assertEqual(image_run.image_reference("docker", "x/y:1"), "x/y:1")


class Waiting(unittest.TestCase):
    def test_waits_until_the_check_passes(self) -> None:
        answers = iter([False, False, True])
        self.assertTrue(
            image_run.wait_until(lambda: next(answers), 10, 1, lambda: 0.0, lambda _: None)
        )

    def test_gives_up_after_the_timeout(self) -> None:
        now = [0.0]

        def sleep(seconds: float) -> None:
            now[0] += seconds

        self.assertFalse(image_run.wait_until(lambda: False, 3, 1, lambda: now[0], sleep))

    def test_an_unreachable_server_is_not_healthy(self) -> None:
        def refuse(url: str) -> tuple[int, dict[str, str], str]:
            raise urllib.error.URLError("refused")

        self.assertFalse(image_run.healthy("http://127.0.0.1:1", refuse))
        self.assertTrue(image_run.healthy("http://x", lambda url: (200, {}, "")))


if __name__ == "__main__":
    unittest.main()
