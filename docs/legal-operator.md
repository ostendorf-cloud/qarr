# Operator facts

The operator, who the imprint and the privacy page name, is never in the source. It comes from
the `OPERATOR_*` variables through govue's `operator` package.

- Five variables are required: name, street, postal code, city and email. Seven are optional.
- `config.Load` refuses a missing, empty or placeholder value, so the server does not start.
- `webapp.Handler` writes the operator into the `qarr-operator` meta tag of every HTML file in
  `dist/`, in place of `__QARR_OPERATOR__` in `web/index.html`. It fails when a file lacks the
  placeholder.
- `web/src/operator.ts` is the one place in the web package that reads the tag.
- A missing optional value leaves its line out.
- Tests and docs use the invented operator in `web/src/operatorFixture.ts`, the Go test
  fixtures and `charts/qarr/ci/values.yaml`.
- The chart renders the variables from `operator.*` and fails while a required value is empty.
- The prerender has no `document`, so the static HTML carries no operator text. The pages show
  it once the client mounts. A change that renders it at build time needs the operator at build
  time, which the image does not have.
