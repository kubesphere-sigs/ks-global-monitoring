{{/* vim: set filetype=mustache: */}}
{{/*
Expand the name of the chart.
*/}}
{{- define "global-monitoring.name" -}}
{{- default .Chart.Name .Values.nameOverride | trunc 63 | trimSuffix "-" }}
{{- end }}

{{/*
Create a default fully qualified app name.
*/}}
{{- define "global-monitoring.fullname" -}}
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

{{/*
Create chart name and version as used by the chart label.
*/}}
{{- define "global-monitoring.chart" -}}
{{- printf "%s-%s" .Chart.Name .Chart.Version | replace "+" "_" | trunc 63 | trimSuffix "-" }}
{{- end }}

{{/*
Common labels
*/}}
{{- define "global-monitoring.labels" -}}
helm.sh/chart: {{ include "global-monitoring.chart" . }}
{{ include "global-monitoring.selectorLabels" . }}
{{- if .Chart.AppVersion }}
app.kubernetes.io/version: {{ .Chart.AppVersion | quote }}
{{- end }}
app.kubernetes.io/managed-by: {{ .Release.Service }}
{{- end }}

{{/*
Default Prometheus URL for the global-api-server.
*/}}
{{- define "global-monitoring.prometheusUrl" -}}
{{- if .Values.globalApiServer.config.prometheusUrl }}
{{- .Values.globalApiServer.config.prometheusUrl }}
{{- else }}
{{- printf "%s://%s-prometheus:9090" (include "global-monitoring.prometheusScheme" .) (include "global-monitoring.fullname" .) }}
{{- end }}
{{- end }}

{{/*
Prometheus URL scheme based on TLS configuration.
*/}}
{{- define "global-monitoring.prometheusScheme" -}}
{{- if .Values.prometheus.tls.enabled }}https{{ else }}http{{ end }}
{{- end }}

{{- define "global-monitoring.selectorLabels" -}}
app.kubernetes.io/name: {{ include "global-monitoring.name" . }}
app.kubernetes.io/instance: {{ .Release.Name }}
{{- end }}
