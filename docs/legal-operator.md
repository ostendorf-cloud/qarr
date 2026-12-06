# Operator facts

The operator, who the imprint and the privacy page name, is never in the source. It comes from
the `OPERATOR_*` variables through govue's `operator` package.

- Five variables are required: name, street, postal code, city and email. Seven are optional.
- `config.Load` refuses a missing, empty or placeholder value, so the server does not start.
- `webapp.Handler` writes the operator into the `qarr-operator` meta tag of every HTML file in
  `dist/`, in place of `__QARR_OPERATOR__` in `web/index.html`. It fails when a file lacks the
  placeholder. The page script reads the tag after it mounts.
- The prerender writes the tokens of govue's `operator.Fill` as text into the imprint and the
  privacy page of both languages. `webapp.Handler` fills them with the escaped values when it
  starts, so a visitor without JavaScript reads the name and the address. It fails when one of
  those four files has no token or a malformed one. The build output holds tokens only, never a
  value.
- `entry-prerender.ts` provides `operatorTokensKey`. With it the pages render tokens, without it
  they render the values of the tag. `web/src/operator.ts` is the one place that names the
  tokens and reads the tag. `OperatorLine.ts` wraps an optional part in its begin and end token.
- A token sits in text, never in an attribute. The prerendered contact block therefore shows the
  phone number and the email address as plain text. The links appear once the client mounts.
- A missing optional value leaves its line out. The editorial section of the imprint is the one
  part with a fallback: without `OPERATOR_CONTENT_RESPONSIBLE`, the browser shows the operator
  address there. A token cannot say "else", so the prerendered page leaves the section out and a
  visitor without JavaScript reads the operator in the first block of the imprint only.
- A page for a deployment that cannot supply the operator, the dev server with the unsubstituted
  placeholder, still renders and names nobody.
- Tests and docs use the invented operator in `web/src/operatorFixture.ts`, the Go test
  fixtures and `charts/qarr/ci/values.yaml`.
- The chart renders the variables from `operator.*` and fails while a required value is empty.
- The client replaces the prerendered markup (`createApp`, not `createSSRApp`), so the tokens
  never meet hydration.
