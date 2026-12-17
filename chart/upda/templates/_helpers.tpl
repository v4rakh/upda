{{- define "upda.fullname" -}}
{{- if contains .Chart.Name .Release.Name -}}
{{- .Release.Name | trunc 63 | trimSuffix "-" -}}
{{- else -}}
{{- printf "%s-%s" .Release.Name .Chart.Name | trunc 63 | trimSuffix "-" -}}
{{- end -}}
{{- end -}}

{{- define "upda.selectorLabels" -}}
app.kubernetes.io/name: {{ .Chart.Name }}
app.kubernetes.io/instance: {{ .Release.Name }}
{{- end -}}

{{- define "upda.labels" -}}
{{ include "upda.selectorLabels" . }}
app.kubernetes.io/version: {{ .Chart.AppVersion | quote }}
app.kubernetes.io/managed-by: {{ .Release.Service }}
helm.sh/chart: {{ printf "%s-%s" .Chart.Name .Chart.Version }}
{{- end -}}

{{- define "upda.secretName" -}}
{{- .Values.existingSecret | default (include "upda.fullname" .) -}}
{{- end -}}

{{- define "upda.port" -}}
{{- .Values.env.SERVER_PORT | default 8080 -}}
{{- end -}}

{{- define "upda.basePath" -}}
{{- .Values.env.SERVER_BASE_PATH | default "/" -}}
{{- end -}}

{{- define "upda.metricsPort" -}}
{{- $port := int (.Values.env.PROMETHEUS_PORT | default 8080) -}}
{{- if and (eq (toString .Values.env.PROMETHEUS_ENABLED) "true") (ne $port (int (include "upda.port" .))) -}}
{{- $port -}}
{{- end -}}
{{- end -}}
