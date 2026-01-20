{{/*
Expand the name of the chart.
*/}}
{{- define "kubefence.name" -}}
{{- default .Chart.Name -}}
{{- end }}

{{/*
Create a default fully qualified app name.
*/}}
{{- define "kubefence.fullname" -}}
{{- printf "%s-%s" .Release.Name .Chart.Name -}}
{{- end }}

{{/*
Create chart name and version as used by the chart label.
*/}}
{{- define "kubefence.chart" -}}
{{- printf "%s-%s" .Chart.Name .Chart.Version | replace "+" "_" | trunc 63 | trimSuffix "-" -}}
{{- end }}

{{/*
Common labels
*/}}
{{- define "kubefence.labels" -}}
helm.sh/chart: {{ include "kubefence.chart" . }}
{{ include "kubefence.selectorLabels" . }}
{{- end }}

{{/*
Selector labels
*/}}
{{- define "kubefence.selectorLabels" -}}
app.kubernetes.io/name: {{ include "kubefence.name" . }}
app.kubernetes.io/instance: {{ .Release.Name }}
{{- end }}

{{/*
Create the name of the service account to use
*/}}
{{- define "kubefence.serviceAccountName" -}}
{{- if .Values.serviceAccount.create }}
{{- default (include "kubefence.fullname" .) -}}
{{- else }}
{{- default "default" -}}
{{- end }}
{{- end }}