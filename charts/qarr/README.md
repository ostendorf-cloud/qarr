# qarr chart

The qarr site, a QR code maker that draws in the browser, served by static-server, and its key-protected API.

The chart deploys the image of the site. The image starts from the static-server base image, so it runs read-only as user 65532 and needs no volume. The code is drawn in the browser, so the site needs no database and no secret.

Neither routing resource is created by default. Turn on `ingressEnabled` or `httpRouteEnabled` and set `ingressHost`. The public address of the site is a setting of the running image, so one image runs in every layout.

```sh
helm install qarr oci://ghcr.io/ostendorf-cloud/charts/qarr \
  --version <version> --values values.yaml
```

## API

The chart also deploys `qarr-api` as a Deployment of its own, with a Service for HTTP and a Service for the metrics. The page never calls it. It draws a code from the JSON of a share link behind a key, at `POST /v1/codes`.

- **Keys.** Make a Secret with the entry `api-keys`, one key per line, and name it in `api.keysSecret`. The chart mounts the entry as a file and never holds a key. Make a key with `openssl rand -base64 32`. Without `api.keysSecret` the API is closed and answers every call with 401.
- **Host.** Set `api.ingressHost`, for example to `api.qarr.example.com`, and the API answers at `https://api.qarr.example.com/v1/codes`. `ingressEnabled` and `httpRouteEnabled` create its route, and the host of the site no longer routes `/api`. The certificate comes from `api.ingressTlsSecret`, the Gateways from `api.httpRouteParentRefs`.
- **Path without a host.** The API serves `/v1/codes` and does not know where it is mounted. Without `api.ingressHost` the chart routes `/api` below the path of the site, on the host of the site, to the API Service, so the address is `https://<host>/api/v1/codes`. The HTTPRoute rule has a `URLRewrite` filter that replaces the prefix with `/`. A second Ingress does the same only when your controller removes the prefix: the controller must strip `/api`, and `api.ingressAnnotations` carry its setting. Without that the API answers 404.
- **Proxies.** Set `api.trustedProxies` to the proxies in front of the API, or every caller counts as the address of the proxy and one caller can use up the budget of failed calls for all of them.
- **Limits.** A key may call 60 times a minute. An address may fail 10 times a minute. Each pod keeps these counts in its memory, so N pods allow N times the limit and a restart empties it.
- **Metrics.** They are on port 9090 behind a Service of their own, open to the sources of `networkPolicyMetricsFrom`.
- **Test.** `helm test` calls the route without a key from inside the cluster and expects 401.

```sh
kubectl create secret generic qarr-api-keys --from-literal=api-keys="$(openssl rand -base64 32)"
helm upgrade --install qarr oci://ghcr.io/ostendorf-cloud/charts/qarr \
  --version <version> --set api.keysSecret=qarr-api-keys
```

## Values

| Key | Type | Default | Description |
|-----|------|---------|-------------|
| affinity | object | `{}` | Affinity of the pod. |
| api.enabled | bool | `true` | Deploys the API of qarr, a second Deployment that draws codes from the JSON of a share link behind a key. The page never calls it. Without `keysSecret` it is closed and answers every call with 401. |
| api.extraEnv | list | `[]` | Extra environment variables of the container. The settings the chart owns are refused. |
| api.httpRouteParentRefs | list | `[]` | Gateways the HTTPRoute of `api.ingressHost` attaches to, as `parentRefs` entries. Empty means the ones of `httpRouteParentRefs`. |
| api.image.digest | string | `""` | Digest of the image. When set, it wins over the tag. |
| api.image.pullPolicy | string | `"IfNotPresent"` | Pull policy of the image. |
| api.image.repository | string | `"ghcr.io/ostendorf-cloud/qarr-api"` | Repository of the image of the API. |
| api.image.tag | string | `""` | Tag of the image. Empty means the version of the chart (`appVersion`). |
| api.ingressAnnotations | object | `{}` | Annotations of the Ingress of the API. Without `api.ingressHost` the Ingress routes the path `/api` below the path of the site, and the controller must remove that prefix before the call reaches the Service: set the annotations that do it for your controller. With `api.ingressHost` there is no prefix to remove. |
| api.ingressHost | string | `""` | Host name of the API, for example `api.qarr.example.com`. The API then answers at `https://` and this name, at `/v1/codes` and `/v1/mcp`, and no longer below `/api` on the host of the site. `ingressEnabled` and `httpRouteEnabled` create its Ingress and its HTTPRoute. Empty means the API is at `/api` below the path of the site. |
| api.ingressTlsSecret | string | `""` | Name of the secret with the certificate of `api.ingressHost`. Empty means the Ingress of that host has no TLS section. Without `api.ingressHost` the Ingress uses `ingressTlsSecret`. |
| api.keysSecret | string | `""` | Name of an existing Secret with the keys in its entry `api-keys`, one per line. The chart mounts it as a file and never holds a key. Empty means the API is closed. Make a key with `openssl rand -base64 32`. |
| api.logLevel | string | `"info"` | Log level of the API: debug, info, warn or error. |
| api.mcp.origins | list | `[]` | Browser origins that may call the MCP endpoint, each as `scheme://host[:port]`, for example `https://claude.ai`. A call without an `Origin` header is not from a page and is not checked. Any other origin gets 403. Empty allows no page. |
| api.mcp.tokensSecret | string | `""` | Name of an existing Secret with the tokens of the MCP endpoint (`/v1/mcp`) in its entry `mcp-tokens`, one line per token: `name scope expires sha256`, for example `agent write 2027-06-30T00:00:00Z <64 hex digits>`. The scope is `read` or `write`, the expiry is RFC 3339 and the hash is the SHA-256 of the whole token, `qarr_` included. The chart mounts the Secret as a file and never holds a token. Empty means the endpoint is closed and answers every call with 401. Mint a token and its line with `t="qarr_$(openssl rand -base64 32 \| tr '+/' '-_' \| tr -d '=\n')"; echo "agent write 2027-06-30T00:00:00Z $(printf %s "$t" \| openssl dgst -sha256 -r \| cut -d' ' -f1)"`, and hand `$t` to the agent. With tokens the log level must be `info` or `debug`, because the audit line of a call is an info line. |
| api.replicaCount | int | `1` | Number of pods of the API. Each pod keeps its own limits in memory, so N pods allow N times the limit of a key and of an address. |
| api.resources | object | `{}` | Resources of the container. |
| api.trustedProxies | list | `[]` | Proxies in front of the API, as CIDRs or addresses. Only a call from one of them may name the client address in `X-Forwarded-For` and set `X-Request-ID`. Without it every caller counts as the address of the proxy. |
| behindTlsProxy | bool | `true` | Tells static-server that a proxy ends TLS in front of it, so it sends the header for strict transport security. |
| docs.behindTlsProxy | bool | `true` | Tells static-server that a proxy ends TLS in front of it, so it sends the header for strict transport security. |
| docs.enabled | bool | `false` | Deploys the documentation site, a Deployment of its own on static-server. It needs its own host, so it is off by default. The site links it when `docs.ingressHost` is set. |
| docs.extraEnv | list | `[]` | Extra environment variables of the container. The settings the chart owns are refused. |
| docs.httpRouteEnabled | bool | `false` | Creates an HTTPRoute for the host of the documentation. |
| docs.httpRouteParentRefs | list | `[]` | Gateways the HTTPRoute of the documentation attaches to, as `parentRefs` entries. |
| docs.image.digest | string | `""` | Digest of the image. When set, it wins over the tag. |
| docs.image.pullPolicy | string | `"IfNotPresent"` | Pull policy of the image. |
| docs.image.repository | string | `"ghcr.io/ostendorf-cloud/qarr-docs"` | Repository of the image of the documentation. |
| docs.image.tag | string | `""` | Tag of the image. Empty means the version of the chart (`appVersion`). |
| docs.ingressAnnotations | object | `{}` | Annotations of the Ingress of the documentation. |
| docs.ingressClassName | string | `""` | Class of the Ingress of the documentation. |
| docs.ingressEnabled | bool | `false` | Creates an Ingress for the host of the documentation. |
| docs.ingressHost | string | `""` | Host name of the documentation. Its public address is `https://` and this name. Empty means the chart creates no Ingress and no HTTPRoute for it, and the image knows no public address. |
| docs.ingressTlsSecret | string | `""` | Name of the secret with the certificate of the Ingress of the documentation. Empty means the Ingress has no TLS section. |
| docs.logLevel | string | `"info"` | Log level of static-server: debug, info, warn or error. |
| docs.networkPolicyEnabled | bool | `true` | Creates a NetworkPolicy that lets only the pod of `helm test` and the sources of `networkPolicyIngressFrom` reach the documentation. |
| docs.preStopSleepSeconds | int | `5` | Seconds the pod waits before it stops, so the Service stops sending requests to it first. |
| docs.replicaCount | int | `1` | Number of pods of the documentation. |
| docs.resources | object | `{}` | Resources of the container. |
| docsUrl | string | `""` | Address of the documentation, which the header and the footer of the site link. Empty means the site links the host of `docs` when `docs.enabled` and `docs.ingressHost` are set, and otherwise has no link. This value wins over the host of `docs`. |
| extraEnv | list | `[]` | Extra environment variables of the container. Use them for settings of static-server. |
| fullnameOverride | string | `""` | Overrides the full name of the resources. |
| httpRouteEnabled | bool | `false` | Creates an HTTPRoute for the host. |
| httpRouteParentRefs | list | `[]` | Gateways the HTTPRoute attaches to, as `parentRefs` entries. |
| image.digest | string | `""` | Digest of the image. When set, it wins over the tag. |
| image.pullPolicy | string | `"IfNotPresent"` | Pull policy of the image. |
| image.repository | string | `"ghcr.io/ostendorf-cloud/qarr-site"` | Repository of the image of the site. |
| image.tag | string | `""` | Tag of the image. Empty means the version of the chart (`appVersion`). |
| imagePullSecrets | list | `[]` | Secrets that give access to the registry of the images, as a list of `name` entries. |
| imprintUrl | string | `""` | Address of the imprint. The footer links it. It can be the page of the site, for example `https://qarr.example.com/imprint/`. Empty means no link. |
| ingressAnnotations | object | `{}` | Annotations of the Ingress. |
| ingressClassName | string | `""` | Class of the Ingress. |
| ingressEnabled | bool | `false` | Creates an Ingress for the host. |
| ingressHost | string | `""` | Host name of the site. The public address of the site is `https://` and this name, with `ingressPath`. Empty means the chart creates no Ingress and no HTTPRoute, and the image knows no public address. |
| ingressPath | string | `""` | Path of the site below the host. Empty means the root of the host. |
| ingressTlsSecret | string | `""` | Name of the secret with the certificate of the Ingress. Empty means the Ingress has no TLS section. |
| logLevel | string | `"info"` | Log level of static-server: debug, info, warn or error. |
| nameOverride | string | `""` | Overrides the name of the chart in the names of the resources. |
| networkPolicyEnabled | bool | `true` | Creates a NetworkPolicy that lets only the pod of `helm test` and the sources of `networkPolicyIngressFrom` reach the site. |
| networkPolicyIngressFrom | list | `[]` | Sources that may reach the HTTP port, as `from` entries of a NetworkPolicy. Empty means every source. |
| networkPolicyMetricsFrom | list | `[]` | Sources that may reach the metrics port, as `from` entries of a NetworkPolicy. Empty means none. |
| nodeSelector | object | `{}` | Node selector of the pod. |
| operator.city | string | `""` | City of the operator. One of the five values the pages need. |
| operator.contentResponsible | string | `""` | Who is responsible for the content. |
| operator.country | string | `""` | Country of the operator. The German text shows none. |
| operator.dataProtection | string | `""` | Contact for data protection. |
| operator.email | string | `""` | Email address of the operator. One of the five values the pages need. |
| operator.name | string | `""` | Name of the operator that the imprint and the privacy page of the site show. ASCII only and at most 200 characters, like every value of `operator`. Operator data alone adds no link to the footer. One of the five values the pages need. |
| operator.phone | string | `""` | Phone number of the operator. |
| operator.postalCode | string | `""` | Postal code of the operator. Quote it. One of the five values the pages need. |
| operator.register | string | `""` | Entry in a register. |
| operator.representative | string | `""` | Who represents the operator. |
| operator.street | string | `""` | Street and house number of the operator. One of the five values the pages need. |
| operator.vatId | string | `""` | VAT identification number. |
| podAnnotations | object | `{}` | Annotations of the pod. |
| podLabels | object | `{}` | Labels of the pod. |
| preStopSleepSeconds | int | `5` | Seconds the pod waits before it stops, so the Service stops sending requests to it first. |
| privacyCloudflare | bool | `false` | Adds the block on Cloudflare to the privacy page. Turn it on when Cloudflare proxies the requests and connects to your server with TLS. |
| privacyHetznerHosting | bool | `false` | Shows on the privacy page that the site runs on a server you rent in the European Union. It wins over `privacySelfHosting`: set only one of the two. |
| privacyHetznerMail | bool | `false` | Adds to the privacy page that your mail server runs on a server you rent from Hetzner. |
| privacySelfHosting | bool | `false` | Shows on the privacy page of the site that it runs on your own hardware in Germany. |
| privacyUrl | string | `""` | Address of the privacy policy. The footer links it. It can be the page of the site, for example `https://qarr.example.com/privacy/`. Empty means no link. |
| replicaCount | int | `1` | Number of pods of the site. |
| resources | object | `{}` | Resources of the container. |
| serviceAccount.annotations | object | `{}` | Annotations of the ServiceAccount. |
| serviceAccount.create | bool | `false` | Creates a ServiceAccount. The pod mounts no token either way. |
| serviceAccount.name | string | `""` | Name of the ServiceAccount. Empty means the name of the release when `create` is on, else `default`. |
| serviceType | string | `"ClusterIP"` | Type of the Service of the site. |
| testImage.digest | string | `"sha256:7e4453d5b75226300a567e6b7b865d8c0da503d1550bbf5cd57849d69c8d9d4c"` | Digest of the test image. The default pins the tag. Renovate keeps all three values current. |
| testImage.repository | string | `"curlimages/curl"` | Repository of the image of `helm test`, a small image with `curl`. The test pod requests the Service of the site with it. |
| testImage.tag | string | `"8.24.0"` | Tag of the test image. |
| tolerations | list | `[]` | Tolerations of the pod. |
