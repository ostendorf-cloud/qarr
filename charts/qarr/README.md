# qarr chart

The qarr site, a QR code maker that draws in the browser, served by static-server.

The chart deploys the image of the site. The image starts from the static-server base image, so it runs read-only as user 65532 and needs no volume. The code is drawn in the browser, so the site needs no database and no secret.

Neither routing resource is created by default. Turn on `ingressEnabled` or `httpRouteEnabled` and set `ingressHost`. The public address of the site is a setting of the running image, so one image runs in every layout.

```sh
helm install qarr oci://ghcr.io/ostendorf-cloud/charts/qarr \
  --version <version> --values values.yaml
```

## Values

| Key | Type | Default | Description |
|-----|------|---------|-------------|
| affinity | object | `{}` | Affinity of the pod. |
| behindTlsProxy | bool | `true` | Tells static-server that a proxy ends TLS in front of it, so it sends the header for strict transport security. |
| extraEnv | list | `[]` | Extra environment variables of the container. Use them for settings of static-server. |
| fullnameOverride | string | `""` | Overrides the full name of the resources. |
| httpRouteEnabled | bool | `false` | Creates an HTTPRoute for the host. |
| httpRouteParentRefs | list | `[]` | Gateways the HTTPRoute attaches to, as `parentRefs` entries. |
| image.digest | string | `""` | Digest of the image. When set, it wins over the tag. |
| image.pullPolicy | string | `"IfNotPresent"` | Pull policy of the image. |
| image.repository | string | `"ghcr.io/ostendorf-cloud/qarr-site"` | Repository of the image of the site. |
| image.tag | string | `""` | Tag of the image. Empty means the version of the chart (`appVersion`). |
| imagePullSecrets | list | `[]` | Secrets that give access to the registry of the images, as a list of `name` entries. |
| imprintUrl | string | `""` | Address of the imprint, hosted by you. The footer links it. Empty means no link. |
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
| podAnnotations | object | `{}` | Annotations of the pod. |
| podLabels | object | `{}` | Labels of the pod. |
| preStopSleepSeconds | int | `5` | Seconds the pod waits before it stops, so the Service stops sending requests to it first. |
| privacyUrl | string | `""` | Address of the privacy policy, hosted by you. The footer links it. Empty means no link. |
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
