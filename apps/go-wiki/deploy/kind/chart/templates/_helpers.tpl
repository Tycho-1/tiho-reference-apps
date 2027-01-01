{{- define "gowiki.name" -}}
{{- default .Chart.Name .Values.nameOverride | trunc 63 | trimSuffix "-" }}
{{- end }}

{{- define "gowiki.fullname" -}}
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

{{- define "gowiki.labels" -}}
helm.sh/chart: {{ .Chart.Name }}-{{ .Chart.Version | replace "+" "_" }}
{{ include "gowiki.selectorLabels" . }}
app.kubernetes.io/version: {{ .Chart.AppVersion | quote }}
app.kubernetes.io/managed-by: {{ .Release.Service }}
{{- end }}

{{- define "gowiki.selectorLabels" -}}
app.kubernetes.io/name: {{ include "gowiki.name" . }}
app.kubernetes.io/instance: {{ .Release.Name }}
{{- end }}

{{- define "gowiki.postgresql.fullname" -}}
{{- printf "%s-postgresql" (include "gowiki.fullname" .) }}
{{- end }}

{{- define "gowiki.otel.collector.fullname" -}}
{{- printf "%s-otel-collector" (include "gowiki.fullname" .) }}
{{- end }}

{{- define "gowiki.otel.exporterEndpoint" -}}
{{- if .Values.opentelemetry.exporterEndpoint }}
{{- .Values.opentelemetry.exporterEndpoint }}
{{- else if .Values.opentelemetry.collector.enabled }}
{{- printf "http://%s:4318" (include "gowiki.otel.collector.fullname" .) }}
{{- else }}
{{- fail "opentelemetry.collector.enabled is false so opentelemetry.exporterEndpoint must be set" }}
{{- end }}
{{- end }}