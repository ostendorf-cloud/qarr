{{/* SPDX-License-Identifier: Apache-2.0 */}}

{{- define "qarr.name" -}}
{{- default .Chart.Name .Values.nameOverride | trunc 63 | trimSuffix "-" }}
{{- end }}

{{- define "qarr.fullname" -}}
{{- if .Values.fullnameOverride }}
{{- .Values.fullnameOverride | trunc 63 | trimSuffix "-" }}
{{- else }}
{{- $name := default .Chart.Name .Values.nameOverride }}
{{- if contains $name .Release.Name }}
{{- .Release.Name | trunc 63 | trimSuffix "-" }}
{{- else }}
{{- printf "%s-%s" .Release.Name $name | trunc 63 | trimSuffix "-" }}
{{- end }}
{{- end }}
{{- end }}

{{- define "qarr.chart" -}}
{{- printf "%s-%s" .Chart.Name .Chart.Version | replace "+" "_" | trunc 63 | trimSuffix "-" }}
{{- end }}

{{/* The name of a resource of the site, at most 63 characters. Argument: dict "root" . "suffix" "metrics" (the suffix may be empty) */}}
{{- define "qarr.resourceName" -}}
{{- if .suffix -}}
{{- $room := sub 62 (len .suffix) | int }}
{{- printf "%s-%s" (include "qarr.fullname" .root | trunc $room | trimSuffix "-") .suffix }}
{{- else -}}
{{- include "qarr.fullname" .root }}
{{- end -}}
{{- end }}

{{/* Selector labels. Argument: dict "root" . "component" "site" */}}
{{- define "qarr.selectorLabels" -}}
app.kubernetes.io/name: {{ include "qarr.name" .root }}
app.kubernetes.io/instance: {{ .root.Release.Name }}
app.kubernetes.io/component: {{ .component }}
{{- end }}

{{/* All labels. Argument: dict "root" . "component" "site" */}}
{{- define "qarr.labels" -}}
helm.sh/chart: {{ include "qarr.chart" .root }}
{{ include "qarr.selectorLabels" . }}
app.kubernetes.io/version: {{ .root.Chart.AppVersion | quote }}
app.kubernetes.io/managed-by: {{ .root.Release.Service }}
{{- end }}

{{/* The image reference of the site. */}}
{{- define "qarr.image" -}}
{{- if .Values.image.digest -}}
{{ .Values.image.repository }}@{{ .Values.image.digest }}
{{- else -}}
{{ .Values.image.repository }}:{{ default .Chart.AppVersion .Values.image.tag }}
{{- end -}}
{{- end }}

{{/* The image of the test pod. Argument: the value testImage. */}}
{{- define "qarr.testImage" -}}
{{- if .digest -}}
{{- printf "%s:%s@%s" .repository .tag .digest -}}
{{- else -}}
{{- printf "%s:%s" .repository .tag -}}
{{- end -}}
{{- end }}

{{/* The name of the ServiceAccount. */}}
{{- define "qarr.serviceAccountName" -}}
{{- if .Values.serviceAccount.create -}}
{{- default (include "qarr.resourceName" (dict "root" . "suffix" "")) .Values.serviceAccount.name }}
{{- else -}}
{{- default "default" .Values.serviceAccount.name }}
{{- end -}}
{{- end }}

{{/* The path prefix without a trailing slash: empty for the root. */}}
{{- define "qarr.path" -}}
{{- trimSuffix "/" (default "" .Values.ingressPath) -}}
{{- end }}

{{/* The path of an Ingress or HTTPRoute rule: `/` for the root. */}}
{{- define "qarr.rulePath" -}}
{{- default "/" (include "qarr.path" .) -}}
{{- end }}

{{/* The public address of the site: https, the host and the path. Empty without a host. */}}
{{- define "qarr.publicUrl" -}}
{{- if .Values.ingressHost -}}
{{- printf "https://%s%s" .Values.ingressHost (include "qarr.path" .) -}}
{{- end -}}
{{- end }}

{{/* The security context of the pod. It is fixed: the site runs as a user without rights. */}}
{{- define "qarr.podSecurityContext" -}}
fsGroup: 65532
runAsGroup: 65532
runAsNonRoot: true
runAsUser: 65532
seccompProfile:
  type: RuntimeDefault
{{- end }}

{{/* The security context of the container. It is fixed. */}}
{{- define "qarr.securityContext" -}}
allowPrivilegeEscalation: false
capabilities:
  drop:
  - ALL
privileged: false
readOnlyRootFilesystem: true
{{- end }}

{{/* The operator of the imprint and of the privacy page, one variable for each value that is set, as the items of an env list. */}}
{{- define "qarr.operatorEnv" -}}
{{- $operator := .Values.operator }}
{{- range $field := list "name" "street" "postalCode" "city" "email" "country" "phone" "representative" "register" "vatId" "contentResponsible" "dataProtection" }}
{{- with index $operator $field }}
- name: STATIC_SERVER_VAR_OPERATOR_{{ $field | snakecase | upper }}
  value: {{ . | toString | quote }}
{{- end }}
{{- end }}
{{- end }}

{{/* Fails when extraEnv sets a setting that the chart owns, so the value would silently lose. Argument: the list. */}}
{{- define "qarr.checkExtraEnv" -}}
{{- range . }}
{{- if has .name (list "STATIC_SERVER_PUBLIC_URL" "STATIC_SERVER_VAR_IMPRINT_URL" "STATIC_SERVER_VAR_PRIVACY_URL" "STATIC_SERVER_VAR_DOCS_URL" "STATIC_SERVER_LISTEN_ADDR" "STATIC_SERVER_METRICS_LISTEN_ADDR") }}
{{- fail (printf "extraEnv: %s is set by the chart. Use its value instead (ingressHost, imprintUrl, privacyUrl, docsUrl)" .name) }}
{{- end }}
{{- if or (has .name (list "STATIC_SERVER_VAR_PRIVACY_SELF_HOSTING" "STATIC_SERVER_VAR_PRIVACY_HETZNER_HOSTING" "STATIC_SERVER_VAR_PRIVACY_CLOUDFLARE" "STATIC_SERVER_VAR_PRIVACY_HETZNER_MAIL")) (hasPrefix "STATIC_SERVER_VAR_OPERATOR_" .name) }}
{{- fail (printf "extraEnv: %s is set by the chart. Use its value instead (privacySelfHosting, privacyHetznerHosting, privacyCloudflare, privacyHetznerMail, operator)" .name) }}
{{- end }}
{{- end }}
{{- end }}

{{/* The image reference of the API. */}}
{{- define "qarr.apiImage" -}}
{{- if .Values.api.image.digest -}}
{{ .Values.api.image.repository }}@{{ .Values.api.image.digest }}
{{- else -}}
{{ .Values.api.image.repository }}:{{ default .Chart.AppVersion .Values.api.image.tag }}
{{- end -}}
{{- end }}

{{/* The path of the API on the host of the site: `/api` below the path of the site. The service itself serves /v1/codes, the route removes this prefix. Not used when the API has a host of its own. */}}
{{- define "qarr.apiPath" -}}
{{- printf "%s/api" (include "qarr.path" .) -}}
{{- end }}

{{/* The public address of the API: its own host, else the path on the host of the site. Empty without a host. */}}
{{- define "qarr.apiPublicUrl" -}}
{{- if .Values.api.ingressHost -}}
{{- printf "https://%s" .Values.api.ingressHost -}}
{{- else if .Values.ingressHost -}}
{{- printf "https://%s%s" .Values.ingressHost (include "qarr.apiPath" .) -}}
{{- end -}}
{{- end }}

{{/* Fails when the API and the site share one host by name: api.ingressHost is for a host of its own. */}}
{{- define "qarr.checkApiHost" -}}
{{- if and .Values.api.ingressHost .Values.ingressHost (eq (lower .Values.api.ingressHost) (lower .Values.ingressHost)) }}
{{- fail "api.ingressHost: the API needs a host of its own here. Leave it empty to serve the API below /api on ingressHost" }}
{{- end }}
{{- end }}

{{/* Fails when api.extraEnv sets a setting that the chart owns, so the value would silently lose. Argument: the list. */}}
{{- define "qarr.checkApiExtraEnv" -}}
{{- range . }}
{{- if has .name (list "QARR_API_KEYS" "QARR_API_KEYS_FILE" "QARR_MCP_TOKENS_FILE" "QARR_MCP_ORIGINS" "QARR_TRUSTED_PROXIES" "QARR_LISTEN_ADDR" "QARR_METRICS_ADDR" "QARR_LOG_LEVEL") }}
{{- fail (printf "api.extraEnv: %s is set by the chart. Use its value instead (api.keysSecret, api.mcp.tokensSecret, api.mcp.origins, api.trustedProxies, api.logLevel)" .name) }}
{{- end }}
{{- end }}
{{- end }}

{{/* The image reference of the documentation. */}}
{{- define "qarr.docsImage" -}}
{{- if .Values.docs.image.digest -}}
{{ .Values.docs.image.repository }}@{{ .Values.docs.image.digest }}
{{- else -}}
{{ .Values.docs.image.repository }}:{{ default .Chart.AppVersion .Values.docs.image.tag }}
{{- end -}}
{{- end }}

{{/* The public address of the documentation: https and its host. Empty without a host. */}}
{{- define "qarr.docsPublicUrl" -}}
{{- if .Values.docs.ingressHost -}}
{{- printf "https://%s" .Values.docs.ingressHost -}}
{{- end -}}
{{- end }}

{{/* The address of the documentation that the site links: docsUrl, else the host of the documentation when it is deployed. Empty means no link. */}}
{{- define "qarr.docsUrl" -}}
{{- if .Values.docsUrl -}}
{{- .Values.docsUrl -}}
{{- else if .Values.docs.enabled -}}
{{- include "qarr.docsPublicUrl" . -}}
{{- end -}}
{{- end }}

{{/* Fails when docs.extraEnv sets a setting that the chart owns, so the value would silently lose. Argument: the list. */}}
{{- define "qarr.checkDocsExtraEnv" -}}
{{- range . }}
{{- if has .name (list "STATIC_SERVER_PUBLIC_URL" "STATIC_SERVER_VAR_IMPRINT_URL" "STATIC_SERVER_VAR_PRIVACY_URL" "STATIC_SERVER_LISTEN_ADDR" "STATIC_SERVER_BEHIND_TLS_PROXY" "STATIC_SERVER_LOG_LEVEL") }}
{{- fail (printf "docs.extraEnv: %s is set by the chart. Use its value instead (docs.ingressHost, imprintUrl, privacyUrl, docs.behindTlsProxy, docs.logLevel)" .name) }}
{{- end }}
{{- end }}
{{- end }}
