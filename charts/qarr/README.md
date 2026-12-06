# qarr

Installs [qarr](https://github.com/ostendorf-cloud/qarr) on a Kubernetes cluster.

## Prerequisites

- Kubernetes 1.27 or newer.
- Only if `httpRoute.enabled` is set: the Gateway API CRDs and a running `Gateway` with a
  listener that allows this release's namespace. See "External routing" below; this chart
  ships neither.
- Only if `metrics.serviceMonitor.enabled` is set: the `ServiceMonitor` CRD of the Prometheus
  Operator. See "Metrics" below.

## Installing

```sh
helm install qarr charts/qarr --values my-values.yaml
```

The values file names the operator of the instance, see "Operator" below. The install fails
without it.

A default install needs no `Secret`. The one secret-shaped setting is the read-only key of a
preset logo bucket, and the bucket is optional. See "Preset logos" below.

This chart is also published as an OCI artifact, at `oci://ghcr.io/ostendorf-cloud/charts/qarr`,
versioned in lock-step with every release:

```sh
helm install qarr oci://ghcr.io/ostendorf-cloud/charts/qarr --version <version>
```

or pull it without installing:

```sh
helm pull oci://ghcr.io/ostendorf-cloud/charts/qarr --version <version>
```

## Operator

The imprint and the privacy page name the person or company that runs the instance. The chart
takes these facts from `operator.*` and passes them to the container as `OPERATOR_*` variables.
No default is a real address: the five required values are empty.

- The render fails while `operator.name`, `operator.street`, `operator.postalCode`,
  `operator.city` or `operator.email` is empty. `values.schema.json` enforces it, so `helm
  install`, `helm template` and `helm lint` all stop with the key named.
- Every value is at most 300 characters, with no leading or trailing space and no line break.
- The application refuses to start on a value it takes for a placeholder, such as `[Name]`,
  `TODO` or `changeme`, and on an email address without an `@` and a dot in the domain. The pod
  then crashes at start and its log names the variable, never the value.
- An optional value left empty is not passed on, and its line stays out of the pages.
- The values are public text on a public page, not secrets. They go into the `Deployment` as
  plain `env` values.
- `ci/values.yaml` holds an invented operator. The unit tests and the lint and kubeconform
  tasks use it. `.helmignore` keeps it out of the packaged chart.

```sh
helm install qarr charts/qarr \
  --set operator.name="Example Operator" \
  --set operator.street="Example Street 1" \
  --set operator.postalCode="12345" \
  --set operator.city="Exampletown" \
  --set operator.email="operator@example.test"
```

| `values.yaml` key | Env var | Required | Purpose |
| --- | --- | --- | --- |
| `operator.name` | `OPERATOR_NAME` | yes | Name of the person or company in the imprint |
| `operator.street` | `OPERATOR_STREET` | yes | Street and house number |
| `operator.postalCode` | `OPERATOR_POSTAL_CODE` | yes | Postal code. Quote a number, so YAML keeps it a string |
| `operator.city` | `OPERATOR_CITY` | yes | City |
| `operator.email` | `OPERATOR_EMAIL` | yes | Contact address in the imprint and the privacy page |
| `operator.country` | `OPERATOR_COUNTRY` | no | Country line of the address |
| `operator.phone` | `OPERATOR_PHONE` | no | Telephone number |
| `operator.representative` | `OPERATOR_REPRESENTATIVE` | no | Authorised representative of a company |
| `operator.register` | `OPERATOR_REGISTER` | no | Commercial register and its number |
| `operator.vatId` | `OPERATOR_VAT_ID` | no | VAT identification number |
| `operator.contentResponsible` | `OPERATOR_CONTENT_RESPONSIBLE` | no | Person responsible for the content |
| `operator.dataProtection` | `OPERATOR_DATA_PROTECTION` | no | Contact of a data protection officer |

## Configuration

| `values.yaml` key | Env var | Default | Purpose |
| --- | --- | --- | --- |
| `config.listenAddr` | `ADDR` | `:8080` | Public listener, the embedded SPA |
| `config.metricsListenAddr` | `METRICS_ADDR` | `:9090` | The metrics listener: `/healthz`, `/readyz`, `/metrics` |
| `config.logLevel` | `LOG_LEVEL` | `info` | `debug`, `info`, `warn` or `error` |
| `config.umami.url` | `UMAMI_URL` | empty | Umami base URL; counting is on only with the website id too. Not a secret |
| `config.umami.websiteId` | `UMAMI_WEBSITE_ID` | empty | Umami website id, a UUID. Not a secret |
| `config.siteUrl` | `SITE_URL` | empty | Public origin without path; canonical links, sitemap and the Umami hostname come from it. Empty keeps `https://qarr.de` |
| `config.trustedProxies` | `TRUSTED_PROXIES` | empty | Comma separated CIDRs of the controller pods in front of qarr. Required while `ingress.enabled` or `httpRoute.enabled` is set: the render fails with it empty. A range with prefix length 0 is refused. See "Trusted proxies" |
| `networkPolicy.enabled` | none | `true` | Renders the `NetworkPolicy` that restricts ingress to the pods. It does not restrict egress |
| `networkPolicy.ingressController.from` | none | `[]` | Raw `NetworkPolicy` peers, the ingress controller or Gateway pods, that may reach `service.port`. Required while `ingress.enabled` or `httpRoute.enabled` is set. See "Network policy" |
| `networkPolicy.scraper.from` | none | the namespace `monitoring` | Raw `NetworkPolicy` peers, the metrics scraper, that may reach `service.metricsPort`. An empty list fails the render. See "Network policy" |
| `metrics.serviceMonitor.enabled` | none | `false` | Renders a `ServiceMonitor` for the Prometheus Operator. Needs its CRD while on. See "Metrics" |
| `metrics.serviceMonitor.interval` | none | empty | Scrape interval as a Prometheus duration, for example `30s`. Empty leaves the field out, so the interval of the Prometheus applies |
| `metrics.serviceMonitor.labels` | none | `{}` | Extra labels on the `ServiceMonitor`, for example the label your Prometheus selects monitors by. They replace a chart label with the same key |
| `config.api.existingSecret.name` | none | empty | Name of a `Secret` in the release namespace that holds the API keys. Empty keeps the API closed: every call gets `401` |
| `config.api.existingSecret.key` | `API_KEYS_FILE` | `api-keys` | Key in that `Secret` holding one or more API keys, mounted as a file |
| `config.mcp.existingSecret.name` | none | empty | Name of a `Secret` in the release namespace that holds the MCP tokens. Empty keeps the MCP endpoint closed: every call gets `401` |
| `config.mcp.existingSecret.key` | `MCP_TOKENS_FILE` | `mcp-tokens` | Key in that `Secret` holding one line per token, `name scope expires sha256`, mounted as a file |
| `config.mcp.origins` | `MCP_ORIGINS` | `[]` | Browser origins that may call the MCP endpoint, each `scheme://host[:port]`. A client that is no browser is not affected |
| `config.logos.directory.path` | `LOGOS_DIR` | empty | Absolute path the logo directory is mounted at, read only. Empty means no directory source |
| `config.logos.directory.volume` | none | `{}` | A Kubernetes volume source mounted at `path`, for example `{persistentVolumeClaim: {claimName: logos}}` |
| `config.logos.s3.endpoint` | `LOGOS_S3_ENDPOINT` | empty | Base URL of the S3 compatible service. Path style addressing |
| `config.logos.s3.bucket` | `LOGOS_S3_BUCKET` | empty | Bucket name |
| `config.logos.s3.region` | `LOGOS_S3_REGION` | empty | Signing region. Empty keeps the application default `us-east-1` |
| `config.logos.s3.prefix` | `LOGOS_S3_PREFIX` | empty | Only keys below this prefix are listed |
| `config.logos.s3.existingSecret.name` | none | empty | Name of a `Secret` in the release namespace that holds the read-only key pair |
| `config.logos.s3.existingSecret.accessKeyIdKey` | `LOGOS_S3_ACCESS_KEY_ID_FILE` | `access-key-id` | Key in that `Secret` holding the access key id, mounted as a file |
| `config.logos.s3.existingSecret.secretAccessKeyKey` | `LOGOS_S3_SECRET_ACCESS_KEY_FILE` | `secret-access-key` | Key in that `Secret` holding the secret access key, mounted as a file |

`service.port` and `service.metricsPort` must match whatever port `config.listenAddr` and
`config.metricsListenAddr` themselves encode; the probes and the container ports are derived
from `service.*`, not from `config.*`, so the two are kept in step by hand.

## Trusted proxies

- `config.trustedProxies` lists the controller pods, not the whole pod range. Name the pods of
  the ingress controller or the Gateway. Use the narrowest range that covers them. A namespace
  has no address range of its own: pod addresses come from the ranges of the pod network.
- Behind an ingress the TCP peer of every request is the proxy. Without a trusted proxy every
  caller shares one client address: the failure budget of the API and the MCP endpoint is shared
  and no page view is counted.
- The render fails with an empty value while `ingress.enabled` or `httpRoute.enabled` is set.
  A value of only commas and blanks counts as empty, the application skips such entries.
  `values.schema.json` refuses a range with prefix length 0, `0.0.0.0/0` and `::/0`, whatever
  character follows the prefix.

## Network policy

- The chart renders one `NetworkPolicy` for its pods. It restricts ingress only and does not
  restrict egress: the pods keep the egress they have without it.
- `service.port` is admitted from the peers in `networkPolicy.ingressController.from` only. It is
  a raw peer list: a `podSelector`, a `namespaceSelector`, both, or an `ipBlock`.
- The render fails with an empty list while `ingress.enabled` or `httpRoute.enabled` is set and
  the policy is on. Set `networkPolicy.enabled` to `false` to render no policy.
- `service.metricsPort` is admitted from the peers in `networkPolicy.scraper.from` only, through
  the `scraperRule` helper of the `ostendorf-netpol` library chart. The default is every pod of
  the namespace `monitoring`. That default is not verified against a running collector: check it
  and override it where it differs. Kubelet probes need no rule, a `NetworkPolicy` always allows
  the node's own traffic.
- The render fails with an empty `networkPolicy.scraper.from`, because the metrics port would
  open to every source. Set `networkPolicy.enabled` to `false` to render no policy. A wide peer
  such as `namespaceSelector: {}` passes the guard and admits every pod, that is your choice.
- With no route set and an empty `ingressController.from`, nothing reaches `service.port`. Name
  your own peers in `from` or turn the policy off when something else than this chart's route
  reaches the Service.
- The chart depends on `ostendorf-netpol` for that helper only. The rest of the policy is
  rendered by `templates/networkpolicy.yaml`.

```yaml
networkPolicy:
  ingressController:
    from:
      - namespaceSelector:
          matchLabels:
            kubernetes.io/metadata.name: ingress-nginx
        podSelector:
          matchLabels:
            app.kubernetes.io/name: ingress-nginx
  scraper:
    from:
      - namespaceSelector:
          matchLabels:
            kubernetes.io/metadata.name: observability
```

## Metrics

- The application serves `/metrics` on the metrics port, `service.metricsPort`, named `metrics`.
- The metrics port has its own `Service`, `<fullname>-metrics`. It is always `ClusterIP`, not
  configurable, and carries only the port `metrics`. The main `Service` carries `http` only.
- `metrics.serviceMonitor.enabled` renders one `ServiceMonitor` for that port and path. It is
  off by default, because the `ServiceMonitor` CRD of the Prometheus Operator must exist while
  it is on.
- The `ServiceMonitor` selects the metrics `Service` by the selector labels of the chart and
  the label `app.kubernetes.io/component: metrics`.
- The `NetworkPolicy` admits the scraper to the metrics port whether or not the monitor is on.
  See "Network policy" for the peers.
- The chart renders no `PodMonitor` and no scrape configuration for other collectors.

```yaml
metrics:
  serviceMonitor:
    enabled: true
    interval: 30s
    labels:
      release: prometheus
```

## API keys

- The chart never creates the `Secret` and never takes a key as a value. You bring the `Secret`
  and name it in `config.api.existingSecret.name`.
- Each key has at least 32 characters. One key or several, one per line or separated by commas.
  A shorter key, a key listed twice or an unreadable file stops the pod at start with an error
  that never repeats a key. Make one with `openssl rand -base64 32` and put it in the `Secret`
  with your secret tooling, not in a values file.
- The chart mounts the `Secret` read only with mode `0400` at `/var/run/secrets/qarr/api-keys`
  and sets `API_KEYS_FILE` to the file `keys` there. The variable is set only when a name is set.
- A failed key spends from a budget of 10 a minute per client address, and once it is empty that
  address gets 429 for every key until the window has passed. Behind an ingress or a
  gateway set `config.trustedProxies` to that proxy, or every caller shares one address.
- Rotation: change the `Secret`, then restart the pods. The server reads the keys once at start,
  and a mounted file is not watched. Keep the old and the new key in the list for the overlap.

## MCP tokens

- The chart never creates the `Secret` and never takes a token as a value. You bring the `Secret`
  and name it in `config.mcp.existingSecret.name`.
- The `Secret` key holds one line per token: `name scope expires sha256`. The hash is the SHA-256
  of the whole token. The server never sees a token itself. The root README shows how to mint
  one.
- The chart mounts the `Secret` read only with mode `0400` at `/var/run/secrets/qarr/mcp-tokens`
  and sets `MCP_TOKENS_FILE` to the file `tokens` there. The variable is set only when a name is
  set.
- Rotation: change the `Secret`, then restart the pods. The server reads the file once at start.
- Failed tokens spend from the same per address budget as failed API keys, so behind an ingress
  set `config.trustedProxies`.

## Preset logos

Presets come from a directory or from an S3 compatible bucket. Neither is required: with none
set, the page offers upload only. The pictures are never part of this chart or of the image.

- Directory: set `config.logos.directory.path` and `config.logos.directory.volume`. The chart
  mounts the volume read only at that path.
- Bucket: set `config.logos.s3.endpoint`, `bucket` and `existingSecret.name`. The `Secret` has to
  exist already. The chart never creates it and never takes the key as a value.
- The key reaches the container as two files, not as environment variables. The chart mounts the
  `Secret` read only with mode `0400` at `/var/run/secrets/qarr/logos-s3`, takes the file names
  from `accessKeyIdKey` and `secretAccessKeyKey`, and sets `LOGOS_S3_ACCESS_KEY_ID_FILE` and
  `LOGOS_S3_SECRET_ACCESS_KEY_FILE` to the two paths. The key is never written into the pod
  spec and stays out of the process environment. The non root user reads the files through the
  pod's `fsGroup`, so a `podSecurityContext` without one cannot read them.

The render fails, naming the value, in these cases:

- A directory and a bucket are both set.
- `directory.path` is set without `directory.volume`, or the other way round.
- Any bucket value is set and `s3.endpoint`, `s3.bucket` or `s3.existingSecret.name` is empty.

A source that is set but unreadable stops the pod at startup with one error. After startup the
presets are a soft dependency: readiness does not check them and upload keeps working.

## External routing

`ingress.enabled` and `httpRoute.enabled` are two ways to reach this chart's Service from
outside the cluster, each off by default. They are mutually exclusive: turning both on fails
the render, naming which one to turn off. Neither ever routes to `service.metricsPort`, the
metrics listener; only `service.port` is ever exposed externally.

An enabled `httpRoute` requires `httpRoute.parentRefs.name` and
`httpRoute.parentRefs.namespace`, naming the `Gateway` it attaches to; both fail the render when
left empty, since neither has a default that could point at a `Gateway` that actually exists.

A route also needs `config.trustedProxies` and `networkPolicy.ingressController.from`: the
render fails when either is empty. See "Trusted proxies" and "Network policy" above.

## Verification

```sh
helm lint charts/qarr --values charts/qarr/ci/values.yaml
helm template charts/qarr --values charts/qarr/ci/values.yaml | kubeconform -strict -summary
helm unittest charts/qarr
```

Lint and template need the `ci/values.yaml` fixture, because the chart refuses to render without
an operator. The unit suites load it themselves.

`helm lint` cannot see a render-time `fail`: it is logged, not propagated, and the exit code
stays zero. The `helm-unittest` suites under `tests/` are what actually exercise every guard,
including the must-fail combinations.

## Uninstalling

```sh
helm uninstall qarr
```

Removes every object this chart created. The chart creates no `Secret`, `PersistentVolumeClaim`
or other stateful object, and qarr keeps no server-side state. A `Secret` named by
`config.api.existingSecret`, `config.logos.s3.existingSecret` and a claim behind
`config.logos.directory.volume` belong to you and stay.
