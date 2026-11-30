---
name: qarr
description: Makes QR codes through the qarr MCP server, as free text or as a guided WiFi, contact, appointment, telephone or SEPA code, one or up to 20 at a time. Use when a QR code, a WiFi sign or a batch of codes is asked for and the qarr MCP server is connected.
---

# qarr

Make QR codes through the qarr MCP server. The server stores nothing. It answers each call
alone and keeps no code, text or token.

## When to use

- A QR code is asked for and the tools `create_code` and `create_codes` are listed.
- A WiFi sign, a contact, an appointment, a telephone number or a SEPA transfer needs a code.
- A list of up to 20 codes is needed in one go.

## Steps

1. Call `list_guided_kinds` once. It lists the kinds `wifi`, `vcard`, `event`, `tel` and `sepa`,
   each with its fields, which are required, and the allowed options.
2. For a guided kind, set `kind` and put every value in `fields` as a string. Leave `text` out. The
   server builds the text from the fields, and a `text` beside them is ignored.
3. For anything else, set `text` and leave `kind` out.
4. Optional `style`: `shape` (`square` or `round`), `foreground` and `background` as `#rrggbb` or
   `#rgb`. The modules must stand out from the background, 3:1, or the call is refused.
5. Optional `format`: `png` (default) or `svg`.
6. One code: call `create_code`. Several: call `create_codes` with `codes`, at most 20. The answer
   keeps the order of `codes`. One bad entry refuses the whole call, so fix it and send it again.
7. Hand the image to the person. Do not paste the encoded text into a message when it holds a
   WiFi password or a SEPA account.

## Guardrails

- A guided kind needs its required fields. The refusal is `invalid_fields` and names each field by
  its key, never its value.
- Other refusals: `text_required`, `invalid_configuration`, `unsupported_format`, `no_codes`,
  `too_many_codes`, `invalid_codes`, `permission_denied`. Change the input, do not retry it
  unchanged.
- `create_code` and `create_codes` need a token with the `write` scope. A `read` token may list the
  kinds only.
- A token allows 60 calls a minute and `create_codes` counts as one. Prefer one batch to many
  single calls.
- Never put a token into a text, a field or a message.
- Nothing is stored. Ask for the same code again to get it again.
