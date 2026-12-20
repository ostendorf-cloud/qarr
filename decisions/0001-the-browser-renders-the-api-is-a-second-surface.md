---
status: accepted
date: 2026-12-20
---

# 0001. The browser renders, the API is a second surface

## Context

- The payload kinds include WiFi credentials and contact data, which people type into the page before anything is generated.
- qarr is private, free and needs no account. That claim sets it apart from generators that send the text to a server.
- Scripts and batch runs need an HTTP API. A key shipped in a frontend bundle is public, so the page cannot be a client that holds a key.
- A drawn code is decoded again before it is handed out, so the decoder exists wherever the encoder does.

## Options

- Render on the server, as the first version did. One implementation, but every password and contact card travels to a server.
- Compile Go to WebAssembly and run it in the browser. One core, but the bundle is far past the size the page can carry.
- Render in the browser and drop the API. Smallest surface, but scripted use and batch runs have no interface.
- Render in the browser and run the same generation in Go behind a key-protected API for everything else.

## Decision

The web page renders in the browser. A later Go API runs the same generation for other callers. The page calls no API.

## Consequences

- Nothing typed into the page is transmitted, so there is no payload to log or leak, and the page needs no rate limit.
- The API can require a key from every caller, because no caller is the page.
- Encoding, style rendering and the repair loop exist twice, in TypeScript and in Go. One set of golden test vectors (`apps/site/tests/qr/guided/testdata/vectors.json`) is read by both and holds the string a scanner reads. A new payload kind or style option lands in the vectors first.
- The image bytes and the module matrix cannot be made equal across the two. Each side instead decodes its own output, and a code that reads back as its content is correct whatever its mask.
- The browser carries its own decoder (`jsqr`), which costs page weight.
