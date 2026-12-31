# SPDX-License-Identifier: Apache-2.0
"""Tests of the release steps, with every command replaced."""

import subprocess
import sys
import tempfile
import unittest
from collections.abc import Mapping, Sequence
from contextlib import redirect_stderr
from datetime import UTC, datetime
from io import StringIO
from pathlib import Path
from unittest.mock import patch

ROOT = Path(__file__).resolve().parent.parent
sys.path.insert(0, str(ROOT / "scripts"))

import release  # noqa: E402

DIGEST = "sha256:" + "a" * 64
REVISION = "b" * 40
NOW = datetime(2026, 12, 18, 12, 0, 0, tzinfo=UTC)
REPO = "Owner/qarr"


class Recorder:
    """Records commands. A command that starts like a key of `fail` fails with its output.
    A command that starts like a key of `answers` returns that text."""

    def __init__(
        self, answers: dict[str, str] | None = None, fail: dict[str, str] | None = None
    ) -> None:
        self.commands: list[list[str]] = []
        self.answers = answers or {}
        self.fail = fail or {}

    def __call__(
        self, command: Sequence[str], env: Mapping[str, str] | None, stdin: str | None
    ) -> str:
        self.commands.append(list(command))
        text = " ".join(command)
        for prefix, output in self.fail.items():
            if text.startswith(prefix):
                raise subprocess.CalledProcessError(1, list(command), output=output)
        for prefix, output in self.answers.items():
            if text.startswith(prefix):
                return output
        return ""

    def started(self, prefix: str) -> list[list[str]]:
        return [c for c in self.commands if " ".join(c).startswith(prefix)]


CHART_ABSENT = "Error: ghcr.io/owner/charts/qarr:1.2.3: not found"


class Tags(unittest.TestCase):
    def test_a_release_tag_gives_its_version(self) -> None:
        self.assertEqual(release.version_from_tag("v1.2.3"), "1.2.3")
        self.assertEqual(release.version_from_tag("v1.2.3-rc.1"), "1.2.3-rc.1")

    def test_anything_else_is_refused(self) -> None:
        for tag in ("1.2.3", "v1.2", "latest", "v1.2.3; rm", ""):
            with self.subTest(tag=tag), self.assertRaises(ValueError):
                release.version_from_tag(tag)

    def test_publishing_needs_the_release_workflow(self) -> None:
        with self.assertRaises(ValueError):
            release.require_workflow({})
        with self.assertRaises(ValueError):
            release.require_workflow({"GITHUB_ACTIONS": "true", "GITHUB_WORKFLOW": "check"})
        release.require_workflow({"GITHUB_ACTIONS": "true", "GITHUB_WORKFLOW": "release"})

    def test_the_signer_identity_names_the_workflow_on_main(self) -> None:
        self.assertEqual(
            release.signer_identity(REPO),
            "https://github.com/Owner/qarr/.github/workflows/release.yaml@refs/heads/main",
        )
        with self.assertRaises(ValueError):
            release.signer_identity("not a repository")


class Build(unittest.TestCase):
    def test_the_image_has_one_tag_and_no_latest(self) -> None:
        command = release.build_command("site", "1.2.3", REVISION, "Owner", "now")
        tags = [command[i + 1] for i, part in enumerate(command) if part == "--tag"]
        self.assertEqual(tags, ["ghcr.io/owner/qarr-site:1.2.3"])

    def test_a_build_without_publish_pushes_nothing(self) -> None:
        command = release.build_command("site", "1.2.3", REVISION, "Owner", "now")
        self.assertIn("linux/amd64,linux/arm64", command)
        for part in ("--push", "--sbom", "--provenance"):
            self.assertNotIn(part, command)


class Publish(unittest.TestCase):
    def test_without_publish_only_a_build_runs(self) -> None:
        run = Recorder()
        release.release_image(run, "site", "v1.2.3", "Owner", REVISION, NOW)
        self.assertEqual(len(run.commands), 1)
        self.assertEqual(run.commands[0][:3], ["docker", "buildx", "build"])

    def test_the_local_image_command_refuses_to_publish(self) -> None:
        stderr = StringIO()
        with redirect_stderr(stderr), self.assertRaises(SystemExit) as error:
            release.main(["release.py", "--publish", "image", "site"])
        self.assertEqual(error.exception.code, 2)
        self.assertIn("--publish is only supported for chart", stderr.getvalue())

    def test_only_a_not_found_of_the_registry_counts_as_absent(self) -> None:
        for output in (
            "ERROR: ghcr.io/owner/qarr-site:1.2.3: not found",
            "ERROR: ghcr.io/owner/qarr-site:1.2.3-rc.1: not found",
            'Error: failed to perform "FetchReference" on source: '
            "ghcr.io/owner/charts/qarr:1.2.3: not found",
            "gh: Package not found. (HTTP 404)",
            "MANIFEST_UNKNOWN: manifest unknown",
            "name unknown",
        ):
            with self.subTest(output=output), self.assertRaises(release.Missing):
                release.lookup(Recorder(fail={"x": output}), ["x"])

    def test_any_other_lookup_error_stops_the_run(self) -> None:
        for output in (
            "connection refused",
            "ERROR: ghcr.io/owner/qarr-site:1.2.404: connection reset by peer",
            'exec: "docker-credential-x": executable file not found in $PATH',
            "sh: docker: not found",
            f"ERROR: ghcr.io/owner/qarr-site@{DIGEST}: not found",
        ):
            with self.subTest(output=output), self.assertRaises(subprocess.CalledProcessError):
                release.lookup(Recorder(fail={"x": output}), ["x"])

    def test_a_denied_answer_for_an_existing_package_is_an_error(self) -> None:
        run = Recorder(fail={"helm pull": "denied"})
        with self.assertRaises(subprocess.CalledProcessError):
            release.lookup(
                run, ["helm", "pull"], lambda: release.package_exists(run, "Owner", "charts/qarr")
            )

    def test_a_denied_answer_for_a_package_that_does_not_exist_is_absent(self) -> None:
        run = Recorder(fail={"helm pull": "denied", "gh api": "HTTP 404: Not Found"})
        with self.assertRaises(release.Missing):
            release.lookup(
                run, ["helm", "pull"], lambda: release.package_exists(run, "Owner", "charts/qarr")
            )

    def test_another_signature_error_stops_the_run(self) -> None:
        run = Recorder(fail={"cosign verify": "the transparency log is down"})
        with self.assertRaises(subprocess.CalledProcessError):
            release.sign_if_missing(run, "ghcr.io/owner/charts/qarr", DIGEST, REPO)


CHART = 'version: 1.2.3\nappVersion: "1.2.3"\n'


class Verify(unittest.TestCase):
    def test_a_protected_release_push_outputs_the_peeled_commit_and_version(self) -> None:
        run = Recorder(
            answers={
                "git rev-parse --verify refs/tags/v1.2.3^{commit}": REVISION,
                "git show": CHART,
            }
        )
        with tempfile.TemporaryDirectory() as directory:
            output = Path(directory) / "output"
            env = {
                "GITHUB_ACTIONS": "true",
                "GITHUB_WORKFLOW": "release",
                "GITHUB_REF_PROTECTED": "true",
                "GITHUB_OUTPUT": str(output),
                "RELEASE_TAG": "v1.2.3",
            }
            with (
                patch.dict("os.environ", env, clear=True),
                patch.object(release, "subprocess_runner", run),
            ):
                self.assertEqual(release.main(["release.py", "verify"]), 0)
            self.assertEqual(
                output.read_text(encoding="utf-8"), f"revision={REVISION}\nversion=1.2.3\n"
            )

    def test_an_unprotected_push_or_invalid_tag_outputs_nothing(self) -> None:
        with tempfile.TemporaryDirectory() as directory:
            output = Path(directory) / "output"
            for protected, tag, error in (
                ("false", "v1.2.3", "requires protection on main"),
                ("true", "latest", "is not a release tag"),
            ):
                with self.subTest(protected=protected, tag=tag):
                    run = Recorder()
                    env = {
                        "GITHUB_ACTIONS": "true",
                        "GITHUB_WORKFLOW": "release",
                        "GITHUB_REF_PROTECTED": protected,
                        "GITHUB_OUTPUT": str(output),
                        "RELEASE_TAG": tag,
                    }
                    with (
                        patch.dict("os.environ", env, clear=True),
                        patch.object(release, "subprocess_runner", run),
                        redirect_stderr(StringIO()) as stderr,
                    ):
                        self.assertEqual(release.main(["release.py", "verify"]), 1)
                    self.assertIn(error, stderr.getvalue())
                    self.assertFalse(output.exists())
                    self.assertEqual(run.commands, [])

    def test_a_chart_of_another_version_fails(self) -> None:
        run = Recorder(
            answers={"git rev-parse": REVISION, "git show": 'version: 1.2.2\nappVersion: "1.2.3"\n'}
        )
        with self.assertRaisesRegex(ValueError, "version"):
            release.verify_tag(run, "v1.2.3")

    def test_a_tag_off_main_fails(self) -> None:
        run = Recorder(fail={"git merge-base": ""}, answers={"git rev-parse": REVISION})
        with self.assertRaisesRegex(ValueError, "is not an ancestor"):
            release.verify_tag(run, "v1.2.3")


class SiteImage(unittest.TestCase):
    def test_the_site_image_is_built_from_its_containerfile_with_no_base_argument(self) -> None:
        command = release.build_command("site", "1.2.3", REVISION, "Owner", "now")
        self.assertIn("build/site/Containerfile", command)
        self.assertIn("ghcr.io/owner/qarr-site:1.2.3", command)
        self.assertFalse(any(part.startswith("BASE=") for part in command))


class ApiImage(unittest.TestCase):
    def test_the_api_image_is_built_from_its_containerfile_under_its_own_name(self) -> None:
        command = release.build_command("api", "1.2.3", REVISION, "Owner", "now")
        self.assertIn("build/api/Containerfile", command)
        self.assertIn("ghcr.io/owner/qarr-api:1.2.3", command)
        self.assertNotIn("ghcr.io/owner/qarr-site:1.2.3", command)

    def test_every_image_has_a_task_name_the_release_script_knows(self) -> None:
        self.assertEqual(sorted(release.IMAGES), ["api", "docs", "site"])


class Chart(unittest.TestCase):
    def chart_file(self, text: str) -> Path:
        directory = Path(tempfile.mkdtemp())
        path = directory / "charts" / "qarr" / "Chart.yaml"
        path.parent.mkdir(parents=True)
        path.write_text(text)
        return path

    def test_the_versions_of_the_chart_must_match_the_tag(self) -> None:
        release.check_chart_versions(CHART, "1.2.3")
        with self.assertRaises(ValueError):
            release.check_chart_versions(CHART, "1.2.4")

    def test_without_publish_the_chart_is_only_packaged(self) -> None:
        run = Recorder()
        release.release_chart(
            run, "v1.2.3", "Owner", REPO, False, chart_file=self.chart_file(CHART)
        )
        self.assertEqual(len(run.commands), 1)
        self.assertEqual(run.commands[0][:2], ["helm", "package"])

    def test_a_new_chart_is_pushed_and_signed(self) -> None:
        run = Recorder(
            fail={"helm pull": CHART_ABSENT, "cosign verify": "no signatures found"},
            answers={"helm push": f"Digest: {DIGEST}"},
        )
        release.release_chart(
            run,
            "v1.2.3",
            "Owner",
            REPO,
            True,
            chart_file=self.chart_file(CHART),
            sleep=lambda _: None,
        )
        self.assertEqual(len(run.started("helm push")), 1)
        self.assertEqual(
            run.started("cosign sign")[0],
            ["cosign", "sign", "--yes", f"ghcr.io/owner/charts/qarr@{DIGEST}"],
        )

    def test_a_failed_first_push_is_tried_again(self) -> None:
        pushes: list[int] = []
        recorder = Recorder(
            fail={"helm pull": CHART_ABSENT, "cosign verify": "no signatures found"}
        )

        def run(command: Sequence[str], env: Mapping[str, str] | None, stdin: str | None) -> str:
            if list(command)[:2] == ["helm", "push"]:
                recorder.commands.append(list(command))
                pushes.append(1)
                if len(pushes) == 1:
                    raise subprocess.CalledProcessError(1, list(command), output="unavailable")
                return f"Digest: {DIGEST}"
            return recorder(command, env, stdin)

        pauses: list[float] = []
        release.release_chart(
            run,
            "v1.2.3",
            "Owner",
            REPO,
            True,
            chart_file=self.chart_file(CHART),
            sleep=pauses.append,
        )
        self.assertEqual(len(recorder.started("helm push")), 2)
        self.assertEqual(
            recorder.started("cosign sign")[0],
            ["cosign", "sign", "--yes", f"ghcr.io/owner/charts/qarr@{DIGEST}"],
        )
        self.assertEqual(pauses, [release.PUSH_PAUSE])

    def test_a_push_that_keeps_failing_stops_the_run(self) -> None:
        run = Recorder(fail={"helm pull": CHART_ABSENT, "helm push": "unavailable"})
        pauses: list[float] = []
        with self.assertRaises(subprocess.CalledProcessError):
            release.release_chart(
                run,
                "v1.2.3",
                "Owner",
                REPO,
                True,
                chart_file=self.chart_file(CHART),
                sleep=pauses.append,
            )
        self.assertEqual(len(run.started("helm push")), release.PUSH_ATTEMPTS)
        self.assertEqual(run.started("cosign sign"), [])
        self.assertEqual(len(pauses), release.PUSH_ATTEMPTS - 1)

    def test_a_published_chart_is_never_pushed_again(self) -> None:
        run = Recorder(answers={"helm pull": f"Digest: {DIGEST}"})
        release.release_chart(
            run,
            "v1.2.3",
            "Owner",
            REPO,
            True,
            chart_file=self.chart_file(CHART),
            sleep=lambda _: None,
        )
        self.assertEqual(run.started("helm push"), [])

    def test_a_chart_that_does_not_match_the_tag_is_refused(self) -> None:
        with self.assertRaises(ValueError):
            release.release_chart(
                Recorder(),
                "v1.2.3",
                "Owner",
                REPO,
                False,
                chart_file=self.chart_file('version: 0.0.0\nappVersion: "0.0.0"\n'),
            )


class PublishRelease(unittest.TestCase):
    def test_the_draft_becomes_public(self) -> None:
        run = Recorder()
        release.publish_release(run, "v1.2.3")
        self.assertEqual(run.commands, [["gh", "release", "edit", "v1.2.3", "--draft=false"]])

    def test_a_bad_tag_is_refused(self) -> None:
        with self.assertRaises(ValueError):
            release.publish_release(Recorder(), "latest")


if __name__ == "__main__":
    unittest.main()
