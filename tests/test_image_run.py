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


SITE = image_run.KINDS["site"]
DOCS_KIND = image_run.KINDS["docs"]


def page(*links: str, header: tuple[str, ...] = ()) -> str:
    top = "".join(f'<a href="{link}">x</a>' for link in ("/de-DE/", *header))
    items = "".join(f'<a href="{link}">x</a>' for link in links)
    return f"<html><body><header>{top}</header><footer>{items}</footer></body></html>"


class DocsPagesTest(unittest.TestCase):
    def test_the_docs_check_pages_with_a_footer_not_the_redirect_of_a_language(self) -> None:
        self.assertEqual(
            DOCS_KIND.pages,
            (
                "/getting-started/make-your-first-code",
                "/de-DE/getting-started/make-your-first-code",
            ),
        )
        self.assertEqual(SITE.pages, ("/de-DE/", "/en-US/"))


class CheckPage(unittest.TestCase):
    def test_a_page_with_both_links_and_all_headers_has_no_problem(self) -> None:
        html = page(image_run.IMPRINT, image_run.PRIVACY, image_run.DOCS, header=(image_run.DOCS,))
        self.assertEqual(image_run.check_page("/de-DE/", 200, HEADERS, html, LINKED), [])

    def test_a_missing_link_is_named(self) -> None:
        html = page(image_run.IMPRINT, image_run.DOCS, header=(image_run.DOCS,))
        problems = image_run.check_page("/de-DE/", 200, HEADERS, html, LINKED)
        self.assertEqual(problems, [f"/de-DE/: the footer does not link {image_run.PRIVACY}"])

    def test_a_missing_link_to_the_documentation_is_named(self) -> None:
        for element, html in (
            ("footer", page(image_run.IMPRINT, image_run.PRIVACY, header=(image_run.DOCS,))),
            ("header", page(image_run.IMPRINT, image_run.PRIVACY, image_run.DOCS)),
        ):
            with self.subTest(element):
                self.assertEqual(
                    image_run.check_page("/en-US/", 200, HEADERS, html, LINKED),
                    [f"/en-US/: the {element} does not link the documentation {image_run.DOCS}"],
                )

    def test_a_link_to_the_documentation_that_was_not_set_is_a_problem(self) -> None:
        for element, html in (
            ("footer", page(image_run.DOCS)),
            ("header", page(header=(image_run.DOCS,))),
        ):
            with self.subTest(element):
                self.assertEqual(
                    image_run.check_page("/en-US/", 200, HEADERS, html, BARE),
                    [f"/en-US/: the {element} links the documentation, which was not set"],
                )

    def test_the_docs_image_has_no_link_to_the_documentation(self) -> None:
        html = page(image_run.IMPRINT, image_run.PRIVACY)
        self.assertEqual(image_run.check_page("/de-DE/", 200, HEADERS, html, LINKED, DOCS_KIND), [])

    def test_a_link_in_the_header_is_no_footer_link(self) -> None:
        self.assertEqual(image_run.links_in("footer", page()), [])
        self.assertEqual(image_run.links_in("footer", "<p>no footer</p>"), [])
        self.assertEqual(image_run.links_in("header", "<head></head><p>no header</p>"), [])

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


def redirect(target: str) -> str:
    return f'<html><head><meta http-equiv="refresh" content="0; url={target}"></head></html>'


class CheckRoot(unittest.TestCase):
    ENGLISH = "/getting-started/make-your-first-code"
    GERMAN = "/de-DE/getting-started/make-your-first-code"

    def test_the_start_of_each_language_leads_to_its_first_page(self) -> None:
        self.assertEqual(image_run.check_root("/", 200, HEADERS, redirect(self.ENGLISH)), [])
        self.assertEqual(image_run.check_root("/de-DE/", 200, HEADERS, redirect(self.GERMAN)), [])

    def test_a_wrong_or_missing_target_and_a_bad_status_are_named(self) -> None:
        self.assertEqual(
            image_run.check_root("/de-DE/", 200, HEADERS, redirect(self.ENGLISH)),
            [f"/de-DE/: the page does not lead to {self.GERMAN}"],
        )
        self.assertEqual(
            image_run.check_root("/", 404, HEADERS, "<html></html>"),
            ["/: answered 404", f"/: the page does not lead to {self.ENGLISH}"],
        )

    def test_a_missing_header_and_a_placeholder_are_named(self) -> None:
        headers = {key: value for key, value in HEADERS.items() if key != "X-Content-Type-Options"}
        problems = image_run.check_root("/", 200, headers, redirect(self.ENGLISH) + "__ss_base__")
        self.assertIn("/: the header x-content-type-options is missing", problems)
        self.assertIn("/: a placeholder of the build is left in the page", problems)


def legal_page(title: str, *parts: str) -> str:
    return f'<html><body><h1 class="x">{title}</h1>{"".join(parts)}</body></html>'


class CheckLegal(unittest.TestCase):
    PATH = "/en-US/privacy/"
    FULL = legal_page(
        "Privacy policy",
        image_run.OPERATOR["NAME"],
        "<h2>Hosting on our own hardware</h2><h2>Delivery through Cloudflare</h2>",
        "<h2>Server log files</h2>",
    )

    def test_a_page_with_the_operator_and_its_blocks_has_no_problem(self) -> None:
        self.assertEqual(image_run.check_legal(self.PATH, 200, self.FULL, LINKED), [])

    def test_a_missing_operator_and_a_missing_block_are_named(self) -> None:
        html = legal_page("Privacy policy", "<h2>Server log files</h2>")
        self.assertEqual(
            image_run.check_legal(self.PATH, 200, html, LINKED),
            [
                f"{self.PATH}: the page does not name {image_run.OPERATOR['NAME']}",
                f"{self.PATH}: the page lacks the heading Hosting on our own hardware",
                f"{self.PATH}: the page lacks the heading Delivery through Cloudflare",
            ],
        )

    def test_a_page_without_values_has_its_title_only(self) -> None:
        html = legal_page("Privacy policy")
        self.assertEqual(image_run.check_legal(self.PATH, 200, html, BARE), [])

    def test_an_operator_block_and_an_email_link_without_values_are_problems(self) -> None:
        html = legal_page("Imprint", '<div data-ss-operator="x"><a href="mailto:">x</a></div>')
        self.assertEqual(len(image_run.check_legal("/en-US/imprint/", 200, html, BARE)), 2)

    def test_a_bad_status_a_wrong_heading_and_a_placeholder_are_named(self) -> None:
        html = legal_page("Imprint", "__ss_operator_name__")
        problems = image_run.check_legal("/de-DE/imprint/", 404, html, BARE)
        self.assertEqual(len(problems), 3)


class RunCommand(unittest.TestCase):
    def test_the_image_runs_read_only_as_an_unprivileged_user(self) -> None:
        command = image_run.run_command("podman", "img", "n", 1234, LINKED)
        for part in ("--read-only", "--cap-drop", "ALL", "65532:65532", "no-new-privileges"):
            self.assertIn(part, command)
        self.assertIn("127.0.0.1:1234:3000", command)
        self.assertIn(f"STATIC_SERVER_VAR_IMPRINT_URL={image_run.IMPRINT}", command)
        self.assertEqual(command[-1], "img")

    def test_the_site_gets_the_made_up_operator_and_the_docs_do_not(self) -> None:
        site = image_run.run_command("podman", "img", "n", 1234, LINKED, SITE)
        self.assertIn("STATIC_SERVER_VAR_OPERATOR_NAME=Example Operator", site)
        self.assertIn("STATIC_SERVER_VAR_PRIVACY_SELF_HOSTING=on", site)
        docs = image_run.run_command("podman", "img", "n", 1234, LINKED, DOCS_KIND)
        self.assertFalse(any("OPERATOR" in part or "PRIVACY_SELF" in part for part in docs))

    def test_the_site_gets_the_address_of_the_documentation(self) -> None:
        command = image_run.run_command("podman", "img", "n", 1234, LINKED, SITE)
        self.assertIn(f"STATIC_SERVER_VAR_DOCS_URL={image_run.DOCS}", command)

    def test_the_docs_image_reads_no_address_of_the_documentation(self) -> None:
        command = image_run.run_command("podman", "img", "n", 1234, LINKED, DOCS_KIND)
        self.assertFalse(any("DOCS_URL" in part for part in command))
        self.assertIn(f"STATIC_SERVER_VAR_IMPRINT_URL={image_run.IMPRINT}", command)

    def test_a_case_without_links_sets_no_variable(self) -> None:
        command = image_run.run_command("podman", "img", "n", 1234, BARE)
        self.assertFalse(any("VAR_" in part for part in command))


class ImageReference(unittest.TestCase):
    def test_podman_keeps_a_built_image_below_localhost(self) -> None:
        self.assertEqual(image_run.image_reference("podman", None), "localhost/qarr-site:local")

    def test_docker_has_no_registry_in_the_name(self) -> None:
        self.assertEqual(image_run.image_reference("docker", None), "qarr-site:local")

    def test_the_docs_image_has_its_own_name(self) -> None:
        self.assertEqual(
            image_run.image_reference("podman", None, "docs"), "localhost/qarr-docs:local"
        )
        self.assertEqual(image_run.image_reference("docker", None, "docs"), "qarr-docs:local")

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
