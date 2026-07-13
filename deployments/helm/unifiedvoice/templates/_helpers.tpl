{{- define "unifiedvoice.labels" -}}
app.kubernetes.io/managed-by: Helm
app.kubernetes.io/part-of: unifiedvoice
{{- end -}}

{{- define "unifiedvoice.selectorLabels" -}}
app.kubernetes.io/part-of: unifiedvoice
{{- end -}}

{{- define "unifiedvoice.image" -}}
{{ .registry }}/{{ .name }}:{{ .tag | default "latest" }}
{{- end -}}

{{- define "unifiedvoice.securityContext" -}}
runAsNonRoot: true
runAsUser: 65534
readOnlyRootFilesystem: true
allowPrivilegeEscalation: false
capabilities:
  drop:
    - ALL
{{- end -}}

{{- define "unifiedvoice.kafkaBroker" -}}
kafka-0.kafka.{{ .Values.global.namespace }}.svc.cluster.local:9092
{{- end -}}
