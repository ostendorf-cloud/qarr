---
status: accepted
date: 2027-01-01
---

# 0005. The API has a host of its own

## Context

- The owner decided on 2027-01-01 that the API of every site and app is at `api.<domain>` and no longer at `/api` of the page.
- The chart routed `/api` on the host of the site to the API and removed the prefix. An Ingress needed an annotation of its controller for that.
- The service serves `/v1/codes` and `/v1/mcp` and does not know its host or its mount point.
- Under [0001](0001-the-browser-renders-the-api-is-a-second-surface.md) the page calls no API.

## Options

- Keep `/api` on the host of the site as the only layout. One host and one certificate, but the decision of the owner rules it out.
- Only a host of its own. One layout, but an installation with one host loses its API.
- A host of its own as a setting, and `/api` on the host of the site when the setting is empty.

## Decision

`api.ingressHost` of the chart names the host of the API. The API then answers at `https://api.<domain>/v1/…`, without `/api`, through an Ingress or an HTTPRoute of its own.

- With an empty setting the API stays at `/api` on the host of the site.
- With a host set, the host of the site has no route for `/api`, also not as a redirect.
- The MCP endpoint moves along, to `https://api.<domain>/v1/mcp`. This replaces the outside address `/api/v1/mcp` in [0004](0004-the-mcp-endpoint-reads-static-tokens-from-a-mounted-file.md). The rest of 0004 stays.
- The API sends no CORS headers and the policy of the site names no API host, because the page calls no API. `QARR_MCP_ORIGINS` still decides which origins may call the MCP endpoint.

## Consequences

- The host needs its own DNS record and certificate. `api.ingressTlsSecret` and `api.httpRouteParentRefs` are values of their own.
- No rule removes a prefix on the host of the API, so an Ingress needs no annotation for it.
- A client that calls `/api/v1/…` on the host of the site gets 404 from the day the operator sets `api.ingressHost`, and must change its address.
- A page that calls the API one day needs a new record that replaces this part of 0001. CORS for exactly the host of the page and the entry in `connect-src` come with it.
