---
status: accepted
date: 2026-12-20
---

# 0002. The configuration lives in the page URL

## Context

- The service stores nothing: no account, no saved codes on a server, no history.
- People still need to come back to a style, hand it to someone else or put it in a ticket.
- A WiFi password is part of the configuration, and under [0001](0001-the-browser-renders-the-api-is-a-second-surface.md) it must not reach a server.
- Links made by the first version are in the wild and must keep opening.

## Options

- Query parameters. A query string is sent to the server, lands in access logs and travels in referrer headers.
- Short ids that point at stored configurations. This needs a store, a lifetime and a deletion story, which the product is defined against.
- No sharing. Coming back to a style would mean rebuilding it from a screenshot.
- The fragment of the page URL.

## Decision

The whole configuration goes into the fragment of the page URL and nowhere else. It is the URI-encoded JSON of the configuration with a version number, `v: 1` today. The API takes the same structure as JSON.

## Consequences

- A browser never sends the fragment, so a shared link carries a password no further than the recipient's tab. Sharing needs no storage and no account.
- The fragment is a public format. Changing it breaks kept links, so a change adds a version and never edits one. The decoder keeps one branch per version, and version 1 stays as it is. `tests/url/fragment-links.test.ts` holds links of the first version.
- The logo is never part of the link. Its pixels would make the link too long, and a shared style does not have to carry a picture.
- The URL grows with the text. Past 600 characters of encoded fragment the page warns before the link is copied, because a longer link stops being comfortable to paste into a chat or a ticket.
- A link is only as private as the place it is pasted into, and the page says so next to the share action.
