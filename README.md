<div align="center">

<h1>
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset=".github/assets/wordmark-dark.svg">
    <img src=".github/assets/wordmark.svg" alt="qarr" height="48">
  </picture>
</h1>

**Make QR codes in your browser, style them, add a logo and download them as PNG, SVG or a PDF sheet**

[![License](https://img.shields.io/badge/license-Apache--2.0-00656e?style=flat-square&labelColor=24292f)](LICENSE)
[![CI](https://img.shields.io/github/actions/workflow/status/ostendorf-cloud/qarr/check.yaml?label=CI&style=flat-square&labelColor=24292f)](https://github.com/ostendorf-cloud/qarr/actions/workflows/check.yaml)
[![Scorecard](https://img.shields.io/ossf-scorecard/github.com/ostendorf-cloud/qarr?label=scorecard&style=flat-square&labelColor=24292f&color=00656e)](https://scorecard.dev/viewer/?uri=github.com/ostendorf-cloud/qarr)

**[🤝 Contributing](CONTRIBUTING.md)** · **[🔒 Security](SECURITY.md)**

</div>

---

## ✨ What it is

qarr is the site behind qarr.de. You type a text or a link and get a QR code. You pick the shape of the dots and the colors, add a logo and download the code as PNG or SVG. A CSV file turns into one code per row, as a ZIP of PNG or SVG files or as a PDF sheet with cut marks. Besides free text, the page has forms for WiFi, a contact (vCard), an appointment, a telephone number and a SEPA transfer, and builds the text in the format scanners expect. You can save a style as a template in the browser and apply it again later. The site is in German and English.

## 💡 Why use it

- **The content stays in your browser.** The code is drawn on your device. The site has no server that receives your text.
- **A CSV file stays in your browser too.** The file is read and drawn in a tab, at most 100 rows at a time, and never uploaded. Every code is read back before it goes into the ZIP of PNG or SVG files or onto the PDF sheet. A larger file is refused whole.
- **A link carries the whole setup.** The settings and the text are in the part of the address after the `#`. A browser never sends that part to a server. Open the link and you get the same code. The logo is not part of the link.
- **No cookies and no tracking.** The site stores the color mode, the language you chose and the templates you save in the browser. Nothing leaves it.
- **It checks the result.** The page reads the drawn code back and tells you when the colors or the logo make it unreadable.

## 🚀 Quick start

The released image is `ghcr.io/ostendorf-cloud/qarr-site`. It serves the site on port 3000:

```sh
podman run --rm --read-only -p 127.0.0.1:3000:3000 \
  -e STATIC_SERVER_PUBLIC_URL=http://127.0.0.1:3000 \
  ghcr.io/ostendorf-cloud/qarr-site:<version>
```

Open `http://127.0.0.1:3000/de/` or `/en/`.

## ⚙️ Settings

The image reads these values when it starts. The same image runs on every host.

| Variable                        | What it sets                                                         |
| ------------------------------- | -------------------------------------------------------------------- |
| `STATIC_SERVER_PUBLIC_URL`      | The address the site is reached at. It becomes the canonical address |
| `STATIC_SERVER_VAR_IMPRINT_URL` | The address of the imprint. The footer shows the link when it is set |
| `STATIC_SERVER_VAR_PRIVACY_URL` | The address of the privacy policy, shown the same way                |

The site has no imprint or privacy page of its own. Both links point to the central pages of the operator. `task up` uses `https://simon-ostendorf.de/imprint` and `https://simon-ostendorf.de/privacy`. The chart leaves both empty until you set `imprintUrl` and `privacyUrl`.

## 📦 Install

The Helm chart is `oci://ghcr.io/ostendorf-cloud/charts/qarr`. It runs the image as user 65532 with a read-only file system and no capabilities. See [the values](charts/qarr/README.md).

## 🛠️ Development

See [CONTRIBUTING.md](CONTRIBUTING.md). `task dev` serves the site with reload on `http://127.0.0.1:3300/de/`. `task up` builds the image and runs it.

## 🤝 Contributing

Commits are Conventional Commits, signed and signed off. [CONTRIBUTING.md](CONTRIBUTING.md) has the checks.

## 🔒 Security

Report a vulnerability as [SECURITY.md](SECURITY.md) says.

## 📄 License

Apache-2.0, see [LICENSE](LICENSE).
