# The web application

`web/` is the Vue single page application. The rest of its rules are in the root `AGENTS.md`
("Legal pages") and in these pages:

- [Guided input](../docs/web-guided-input.md)
- [Saved templates](../docs/web-saved-templates.md)
- [Batch generation](../docs/web-batch-generation.md)

## Encoding and decoding a QR code

`web/src/qr` encodes a free text payload, draws it on a plain RGBA buffer with the user's own
colours, module shape and an optional logo, and decodes that same buffer again before the page
shows it. All of it runs in the tab; `web/src/qr` makes no network request, and `QrForm` requests
only the logo list and a chosen preset, from its own origin. See [0001](../docs/adr/0001-the-browser-renders-the-api-is-a-second-surface.md).

- Encoder: [`qrcode-generator`](https://www.npmjs.com/package/qrcode-generator), pinned to
  `2.0.4`. It implements the standard's own mask selection rather than picking a mask of its
  own, and it exposes the module matrix directly, which this app needs to draw its own colours,
  shape and logo rather than being handed a finished picture.
- Decoder: [`jsqr`](https://www.npmjs.com/package/jsqr), pinned to `1.4.0`. A pure JavaScript
  decoder with no WebAssembly build to load and no worker to set up, which keeps the decode
  check to the draw-time cost alone rather than a whole scanning UI.
- Measured bundle cost, each bundled on its own with Vite at the same settings `task web:build`
  uses, minified and gzipped: `qrcode-generator` is 20.62 kB (7.29 kB gzipped), `jsqr` is
  130.48 kB (47.74 kB gzipped), the two together are 151.14 kB (53.75 kB gzipped). The decoder
  is the larger cost by far; it is kept anyway because the decode check after drawing is what
  this issue's logo-and-error-correction-level choice is verified against rather than assumed.
- A logo covers part of the code, so the error correction level and the covered area are chosen
  together: `web/src/qr/style.ts` raises the level to fit the logo's share of the edge where it
  can, `web/src/qr/render.ts` then draws and decodes the result, and raises the level or shrinks
  the logo further whenever that drawn code does not read back, until it does or nothing is left
  to try. A style that cannot be repaired is reported rather than shown. The threshold that
  gates all of this, `web/src/qr/style.ts`'s `MIN_CONTRAST`, is WCAG 2.2's non-text 3:1 floor,
  borrowed as a conservative stand-in rather than derived from how a decoder's own binarisation
  behaves: nothing sourced ties a WCAG-style luminance ratio to that, and ISO/IEC 18004's own
  contrast requirement is a different metric (a reflectance difference) with a different number.
- `web/src/qr/export.ts` turns the already-verified drawing into a PNG and an SVG. The PNG is
  the same raster the decode check ran on, re-encoded as a file. The SVG is not: it is a second
  drawing of the module grid, built from the matrix and the style rather than from that raster,
  with only the embedded logo picture reused byte for byte. `export.test.ts` guards the SVG
  instead, by walking its own shapes and comparing them cell by cell against the matrix the
  decode check ran on. Rasterising the generated SVG and decoding it with jsQR would be the
  stronger check, closing this gap entirely, but this project has no tool to rasterise an SVG in
  its test environment, so that check is not attempted.

## The configuration lives in the page URL

`web/src/url/fragment.ts` encodes the text and the style (shape, foreground, background) into
the fragment of the page's own address, and decodes it back. See
[0002](../docs/adr/0002-the-configuration-lives-in-the-page-url.md).

- A logo is left out of the link entirely, the same way the previous attempt at this app left it
  out: its pixels would make the link far too long to paste, and a shared style does not have to
  carry a picture. Reopening a link never restores a logo.
- The fragment carries a version under its own `v` field. Decoding is forgiving per field rather
  than all-or-nothing: a field a fragment does not carry falls back to its default instead of the
  whole link being refused, which is what lets a link made today keep opening once the format
  grows a field later. A change that cannot be read this way gets a new `CURRENT_VERSION` and its
  own branch in `decodeFragment`; an already-released version's branch is never edited once a
  later one exists. `fragment.test.ts` proves this against a hand written fixture of an older
  shape, not only a round trip of today's encoder.
- `web/src/composables/useUrlFragment.ts` binds this to the page: it restores the configuration
  once on creation, then keeps the address bar's fragment current as either the text or the style
  changes, debounced and written with `history.replaceState`. Never `pushState`, and never a plain
  assignment to `location.hash`: both of those add a browsing history entry, which would turn
  every keystroke into something a "back" press has to undo one at a time. `replaceState` adds no
  entry no matter how often it runs; the debounce exists only so a fast typist does not ask the
  browser to rewrite the address bar on every keystroke, not to protect history.
- A fragment this page cannot parse, or one written by a version it does not know, decodes to
  `null` rather than throwing, and the page falls back to its ordinary empty defaults: a corrupt or
  future link leaves a usable page, not an error screen.
- `COMFORTABLE_FRAGMENT_LENGTH` (`web/src/url/fragment.ts`) is 600 characters of the encoded
  fragment itself, past which the page warns. Chosen rather than measured: an ordinary WiFi
  password or a short link encodes to a little over half of that, so 600 leaves room for the
  common case while still catching a configuration that has grown uncomfortable, well before a
  browser's own practical limit (older browsers and some proxies choke well under 2000 characters
  for a whole URL). The warning shows on the page itself as soon as the threshold is crossed, so
  it is seen before the address is copied anywhere, not after.
