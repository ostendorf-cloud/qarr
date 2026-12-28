# Contributing

## Set up

```sh
mise install
git config core.hooksPath hooks/git
task install:web
```

The commit hook needs `python3` on the path. You need a container engine for `check:image-build` and `check:image-run`. The default is Podman. Set `ENGINE=docker` and `COMPOSE="docker compose"` to use Docker.

The repository holds the site (`apps/site`, a Nuxt app that is built to static files), the API (`cmd/qarr-api` and `internal`, in Go), its contract (`api/openapi.yaml`), the images (`build/site`, `build/api`), the Helm chart (`charts/qarr`) and the scripts of the checks (`scripts`, `tests`).

`task dev` serves the site with reload on `http://127.0.0.1:3300/de-DE/` and the API on `http://127.0.0.1:3301`. `task dev:site`, `task dev:api` and `task dev:docs` start one part alone: the site, the API with its metrics on `http://127.0.0.1:9090`, or the documentation on `http://127.0.0.1:3302/`. `task up` builds the images and runs them through Compose.

## Checks

```sh
task check --concurrency 4
```

Each check is its own task named `check:<name>`. CI runs one job per check, named like the check.

- `check:site-lint`, `check:site-typecheck`, `check:site-format` and `check:site-test` cover the site. The tests cover the QR logic, the share link (including links from the old site), the settings, the head and the components.
- `check:site-i18n` fails when the two languages have different keys, a key is unused or a template holds fixed text.
- `check:site-e2e` runs the browser tests on the static build, in both languages, with an accessibility scan.
- `check:image-build` builds the images of the site and of the API. `check:image-run` starts the image of the site read-only as user 65532, with the links of the imprint and the privacy policy, a made-up operator and the privacy settings, and then without them. It checks the pages, the imprint and the privacy page, the footer and the security headers. Each time it loads the site in Chromium under its content security policy. `check:api-run` starts the image of the API read-only as user 65532, first without keys and then with one. It draws a PNG and an SVG, checks the refusals and the metrics, and expects the exit code 0 after SIGTERM.
- `check:go-lint`, `check:go-format`, `check:go-test` and `check:go-generate` cover the Go code. The tests run with the race detector, which needs cgo and a C compiler. `check:go-generate` fails when generating the code from `api/openapi.yaml` changes a file.
- `check:chart-lint`, `check:chart-unittest`, `check:chart-kubeconform` and `check:chart-docs` cover the chart.
- `check:scripts-lint` and `check:scripts-test` cover the Python scripts.
- `check:commit-subjects` and `check:commit-signoff` check the commit messages of the range from `origin/main`. `check:commit-signatures` asks GitHub whether every commit of the pull request is verified.
- `check:license-headers` and `check:license-spdx` check the SPDX line of every source file.
- `check:spelling` and `check:wording` check the text of the repository.
- `check:gitignore` fails when the `.gitignore` differs from the stacks in its managed region. `task gitignore:sync` renders the region again.

## Commits and pull requests

- Conventional Commit: `type(scope): subject`, at most 72 characters.
- Every commit is signed and has a `Signed-off-by` line: `git commit -s -S`.
- One feature per pull request, with its tests.
- Pull requests are squash merged.

## Releases

Releases are cut with `release-me`. It keeps one release pull request open with the next version and the changelog. Merging that pull request tags the commit and creates the release as a draft. The workflow `release` then builds the images `ghcr.io/<owner>/qarr-site` and `ghcr.io/<owner>/qarr-api` for `linux/amd64` and `linux/arm64`, pushes it with an SBOM and a provenance attestation and signs it with keyless `cosign`. After the images it pushes the chart as `oci://ghcr.io/<owner>/charts/qarr` and signs it. When the images and the chart are there, the workflow makes the release public.

Releases start once the variable `GH_APP_RELEASE_CLIENT_ID` and the secret `GH_APP_RELEASE_PRIVATE_KEY` of a GitHub App with write access to contents, pull requests and issues exist. After the first release the owner makes the packages `qarr-site`, `qarr-api` and `charts/qarr` public in the package settings.
