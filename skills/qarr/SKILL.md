---
name: qarr
description: Makes QR codes through the qarr MCP server, as free text or as a guided WiFi, contact, appointment, telephone or SEPA code, one or up to 20 at a time. Use when a QR code is asked for and the qarr MCP server is connected.
license: Apache-2.0
---

# qarr

The server stores nothing. Each call stands alone.

## Do

1. Call `list_guided_kinds` once. It lists `wifi`, `vcard`, `event`, `tel` and `sepa` with their fields, which are required, and the allowed options.
2. Guided kind: set `kind`, put every value in `fields` as a string, leave `text` out.
3. Anything else: set `text`, leave `kind` out.
4. Optional `style`: `shape` (`square` or `round`), `foreground` and `background` as `#rrggbb` or `#rgb`. Modules must stand out from the background by 3:1.
5. Optional `format`: `png` (default) or `svg`.
6. One code: `create_code`. Several: `create_codes` with `codes`, at most 20. The answer keeps the order. One bad entry refuses the whole call: fix it and send it again.
7. Hand the image to the person.

## Refusals

- A tool error is JSON with `code`, `message` and sometimes `details`.
- `invalid_fields` names each field by key, never by value.
- Other codes: `text_required`, `invalid_configuration`, `unsupported_version`, `unreadable`, `invalid_argument`, `unsupported_format`, `no_codes`, `too_many_codes`, `invalid_codes`, `permission_denied`.
- Change the input. Never retry it unchanged.
- `create_code` and `create_codes` need a `write` token. A `read` token lists the kinds only.
- A token allows 60 calls a minute. `create_codes` counts as one, so prefer one batch to many calls.

## Never

- Put a token into a text, a field or a message.
- Paste the encoded text of a WiFi or SEPA code into a message.
