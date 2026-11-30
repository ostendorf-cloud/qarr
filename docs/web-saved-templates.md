# Saved templates

`web/src/templates` keeps a name, the colours, the module shape and a logo in the browser's local
storage, with no account and no request. `TemplatePanel.vue` is the interface. Its German and
English texts are in `web/src/i18n/messages.ts` under `qarr.templates`, and the panel root carries
the `lang` of the address.

- Storage: local storage, not IndexedDB. The access is synchronous and the bounded sizes below fit
  the usual 5 MB quota. The list is one record, `qarr.templates`, with no pixels. Each logo is its
  own record, `qarr.template-logo.<id>`, as base64 RGBA.
- Limits, all in `templates/schema.ts`: 8 templates, names of 1 to 40 characters, a stored logo of
  at most 256 by 256 pixels (256 KB, the size `qr/logo.ts` reduces every picture to), an import
  file of at most 4 MB. A picture chosen as a logo is refused by `qr/logo.ts` before it is read
  if it is not a PNG, JPEG or SVG, or is over 2 MB, and after loading if it has more than 40
  megapixels (`MAX_LOGO_PIXELS`), before anything is drawn. A save the quota refuses is
  reported and leaves the earlier templates as they were.
- A list record that does not parse as a list counts as empty, deliberately: it is cleaned up
  and replaced by the next write. A storage that throws on read is different, see below.
- An SVG is never put into the page. It is loaded through an Image element, where a browser runs
  no script, and only its pixels are kept.
- Everything read from storage or from an import file is untrusted. `parseTemplate` accepts only
  the exact shape: strict `#rrggbb` colours, a known shape, a safe id, pixel data of exactly the
  size the record states. An entry that fails is dropped, and its logo record is removed. A
  mutation of those checks must fail `store.test.ts`.
- A name that is taken gets a number: `Brand (2)`. Export writes `qarr-templates.json`, import
  reads the same format and skips invalid entries.
- A read that fails (storage throws) is not an empty list: save, rename, remove and import then
  return `unavailable` and write nothing. A failed cleanup write after a read keeps what was
  read. Logo records no template refers to are removed by the next write.
- A SEPA code stays at error correction level M and carries no logo. One place decides:
  `useQrCode().drawStyle` drops the logo and fixes level M while the kind is `sepa`, `render`
  is given `maxLevel` M so its repair never raises it (it reports an error instead), and the
  preview and the export draw from it. The stored style keeps the logo, so it is drawn again
  for another kind. `QrForm` disables the upload and `TemplatePanel` (`logoBlocked`) applies
  colours and shape only for that kind.
- A change to what is stored needs an update of `web/src/pages/PrivacyPage.vue` (both languages).
