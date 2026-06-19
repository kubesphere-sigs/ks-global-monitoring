{{/* vim: set filetype=mustache: */}}
{{- define "region-adapter.name" -}}
{{- default .Chart.Name .Values.nameOverride | trunc 63 | trimSuffix "-" }}
{{- end }}

{{- define "region-adapter.fullname" -}}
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

{{- define "region-adapter.chart" -}}
{{- printf "%s-%s" .Chart.Name .Chart.Version | replace "+" "_" | trunc 63 | trimSuffix "-" }}
{{- end }}

{{- define "region-adapter.labels" -}}
helm.sh/chart: {{ include "region-adapter.chart" . }}
{{ include "region-adapter.selectorLabels" . }}
{{- if .Chart.AppVersion }}
app.kubernetes.io/version: {{ .Chart.AppVersion | quote }}
{{- end }}
app.kubernetes.io/managed-by: {{ .Release.Service }}
{{- end }}

{{- define "region-adapter.selectorLabels" -}}
app.kubernetes.io/name: {{ include "region-adapter.name" . }}
app.kubernetes.io/instance: {{ .Release.Name }}
{{- end }}

{{- define "region-adapter.commonImage" -}}
{{- $registry := .image.registry -}}
{{- if and .global .global.imageRegistry -}}
{{- $registry = .global.imageRegistry -}}
{{- end -}}
{{- $tag := .image.tag -}}
{{- if $registry -}}
{{- printf "%s/%s:%s" $registry .image.repository $tag -}}
{{- else -}}
{{- printf "%s:%s" .image.repository $tag -}}
{{- end -}}
{{- end }}

{{- define "region-adapter.image" -}}
{{- $image := dict "registry" .Values.image.registry "repository" .Values.image.repository "tag" (.Values.image.tag | default .Chart.AppVersion) -}}
{{- include "region-adapter.commonImage" (dict "image" $image "global" .Values.global) -}}
{{- end }}

{{- define "region-adapter.testImage" -}}
{{- $image := dict "registry" "" "repository" "busybox" "tag" "1.36" -}}
{{- include "region-adapter.commonImage" (dict "image" $image "global" .Values.global) -}}
{{- end }}

{{/*
Create the name of the service account to use
*/}}
{{- define "region-adapter.serviceAccountName" -}}
{{- if .Values.serviceAccount.create }}
{{- default (include "region-adapter.fullname" .) .Values.serviceAccount.name }}
{{- else }}
{{- default "default" .Values.serviceAccount.name }}
{{- end }}
{{- end }}

{{- define "region-adapter.vectorConfig" -}}
{{- $componentPrefix := include "region-adapter.fullname" . | replace "-" "_" -}}
data_dir: /vector-data-dir

api:
  enabled: true
  address: 0.0.0.0:8686

sources:
  {{ $componentPrefix }}_scrape_target_metrics:
    type: prometheus_scrape
    endpoints:
    {{- if eq .Values.vector.scrapeMode "endpoints" }}
    {{- range .Values.vector.scrapeEndpoints }}
      - {{ tpl . $ | quote }}
    {{- end }}
    {{- else }}
      - http://{{ tpl .Values.vector.adapterServiceDNS . }}/metrics
    {{- end }}
    scrape_interval_secs: {{ .Values.vector.scrapeIntervalSeconds }}
    honor_labels: {{ .Values.vector.honorLabels }}
  {{- if .Values.vector.staticMetrics.enabled }}
  {{ $componentPrefix }}_static_probe_metrics:
    type: static_metrics
    interval_secs: {{ .Values.vector.staticMetrics.intervalSeconds }}
    namespace: {{ .Values.vector.staticMetrics.namespace }}
    metrics:
    {{- range .Values.vector.staticMetrics.metrics }}
      - name: {{ .name }}
        kind: {{ default "absolute" .kind }}
        {{- with .tags }}
        tags:
        {{- range $key, $value := . }}
          {{ $key }}: {{ $value | quote }}
        {{- end }}
        {{- end }}
        value:
        {{- if .gauge }}
          gauge:
            value: {{ .gauge.value }}
        {{- else if .counter }}
          counter:
            value: {{ .counter.value }}
        {{- else }}
          gauge:
            value: 1
        {{- end }}
    {{- end }}
  {{- end }}

transforms:
  {{ $componentPrefix }}_keep_global_metrics:
    type: filter
    inputs:
      - {{ $componentPrefix }}_scrape_target_metrics
      {{- if .Values.vector.staticMetrics.enabled }}
      - {{ $componentPrefix }}_static_probe_metrics
      {{- end }}
    condition:
      type: vrl
      source: 'match(string!(.name), r''^global_.*$'')'

sinks:
  {{ $componentPrefix }}_global_prometheus_rw:
    type: prometheus_remote_write
    inputs:
      - {{ $componentPrefix }}_keep_global_metrics
    endpoint: {{ tpl .Values.vector.globalPrometheusRemoteWriteEndpoint . }}
    compression: snappy
    healthcheck:
      enabled: {{ .Values.vector.healthcheck.enabled }}
    batch:
      max_events: 1000
      timeout_secs: 1
    # Enforce the phase-1 architecture boundary: only adapter-produced summary
    # metrics (global_*) are forwarded to Global Prometheus via the keep_global_metrics filter.
    {{- if .Values.vector.buffer.enabled }}
    buffer:
      type: disk
      max_size: {{ printf "%d" (int .Values.vector.buffer.maxSizeBytes) }}
    {{- end }}
{{- end }}
