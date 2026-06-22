{{/* vim: set filetype=mustache: */}}
{{- define "thanos-ruler.name" -}}
{{- default .Chart.Name .Values.nameOverride | trunc 63 | trimSuffix "-" }}
{{- end }}

{{- define "thanos-ruler.fullname" -}}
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

{{- define "thanos-ruler.chart" -}}
{{- printf "%s-%s" .Chart.Name .Chart.Version | replace "+" "_" | trunc 63 | trimSuffix "-" }}
{{- end }}

{{- define "thanos-ruler.labels" -}}
helm.sh/chart: {{ include "thanos-ruler.chart" . }}
{{ include "thanos-ruler.selectorLabels" . }}
{{- if .Chart.AppVersion }}
app.kubernetes.io/version: {{ .Chart.AppVersion | quote }}
{{- end }}
app.kubernetes.io/managed-by: {{ .Release.Service }}
{{- end }}

{{- define "thanos-ruler.selectorLabels" -}}
app.kubernetes.io/name: {{ include "thanos-ruler.name" . }}
app.kubernetes.io/instance: {{ .Release.Name }}
{{- end }}

{{- define "thanos-ruler.commonImage" -}}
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

{{- define "thanos-ruler.image" -}}
{{- $image := dict "registry" .Values.image.registry "repository" .Values.image.repository "tag" (.Values.image.tag | default .Chart.AppVersion) -}}
{{- include "thanos-ruler.commonImage" (dict "image" $image "global" .Values.global) -}}
{{- end }}

{{- define "thanos-ruler.testImage" -}}
{{- $image := dict "registry" "" "repository" "busybox" "tag" "1.36" -}}
{{- include "thanos-ruler.commonImage" (dict "image" $image "global" .Values.global) -}}
{{- end }}

{{- define "thanos-ruler.serviceAccountName" -}}
{{- if .Values.serviceAccount.create }}
{{- default (include "thanos-ruler.fullname" .) .Values.serviceAccount.name }}
{{- else }}
{{- default "default" .Values.serviceAccount.name }}
{{- end }}
{{- end }}

{{- define "thanos-ruler.remoteWriteSecretName" -}}
{{- printf "%s-remote-write" (include "thanos-ruler.fullname" .) }}
{{- end }}

{{/*
Resolve the reporting scope identity configured for this fleet package.
*/}}
{{- define "thanos-ruler.fleet" -}}
{{- .Values.config.fleet -}}
{{- end }}

{{/*
Render external labels for Thanos Ruler. The fleet label is always present so
recording-rule output remains compatible with the current Global contract.
*/}}
{{- define "thanos-ruler.externalLabels" -}}
{{- $labels := dict -}}
{{- range $key, $value := .Values.config.remoteWrite.externalLabels }}
{{- $_ := set $labels $key $value }}
{{- end }}
{{- if not (hasKey $labels "fleet") }}
{{- $_ := set $labels "fleet" (include "thanos-ruler.fleet" .) }}
{{- end }}
{{- range $key := keys $labels | sortAlpha }}
- --label={{ $key }}="{{ get $labels $key }}"
{{- end }}
{{- end }}

{{/*
Render a Prometheus-compatible remote_write config for stateless Thanos Ruler.
*/}}
{{- define "thanos-ruler.remoteWriteConfig" -}}
remote_write:
  - name: global-prometheus
    url: {{ .Values.config.remoteWriteEndpoint | quote }}
    remote_timeout: {{ .Values.config.remoteWrite.writeTimeout | quote }}
    queue_config:
      max_samples_per_send: {{ .Values.config.remoteWrite.maxSamplesPerSend }}
      max_shards: {{ .Values.config.remoteWrite.maxShards }}
      min_shards: {{ .Values.config.remoteWrite.minShards }}
{{- end }}

{{/*
Renders the complete recording rules YAML for the current fleet package.
Each rule group corresponds to a metric group from the adapter's groups.go.
The fleet label is injected statically for all emitted summary metrics.
*/}}
{{- define "thanos-ruler.recordingRules" -}}
{{- $fleet := include "thanos-ruler.fleet" . -}}
{{- $groups := list -}}
{{- $enabledGroups := .Values.config.ruleGroups -}}
{{- if or (not $enabledGroups) (has "platform_overview" $enabledGroups) }}
{{- $groups = append $groups (dict
  "name" "platform_overview"
  "interval" .Values.config.evaluationInterval
  "rules" (list
    (dict "record" "global_fleet_cpu_usage_cores" "expr" "sum(sum(irate(node_cpu_seconds_total{mode!=\"idle\",mode!=\"iowait\"}[5m])) by (cluster))" "labels" (dict "fleet" $fleet))
    (dict "record" "global_fleet_cpu_requests_cores" "expr" "sum(kube_pod_container_resource_requests{resource=\"cpu\"})" "labels" (dict "fleet" $fleet))
    (dict "record" "global_fleet_cpu_limits_cores" "expr" "sum(kube_pod_container_resource_limits{resource=\"cpu\"})" "labels" (dict "fleet" $fleet))
    (dict "record" "global_fleet_cpu_capacity_cores" "expr" "sum(count(node_cpu_seconds_total{mode=\"idle\"}) by (instance,cluster))" "labels" (dict "fleet" $fleet))
    (dict "record" "global_fleet_memory_usage_bytes" "expr" "sum(node_memory_MemTotal_bytes - node_memory_MemAvailable_bytes)" "labels" (dict "fleet" $fleet))
    (dict "record" "global_fleet_memory_requests_bytes" "expr" "sum(kube_pod_container_resource_requests{resource=\"memory\"})" "labels" (dict "fleet" $fleet))
    (dict "record" "global_fleet_memory_limits_bytes" "expr" "sum(kube_pod_container_resource_limits{resource=\"memory\"})" "labels" (dict "fleet" $fleet))
    (dict "record" "global_fleet_memory_capacity_bytes" "expr" "sum(node_memory_MemTotal_bytes)" "labels" (dict "fleet" $fleet))
    (dict "record" "global_fleet_storage_usage_bytes" "expr" "sum(container_fs_usage_bytes{namespace!=\"\",container!=\"POD\"})" "labels" (dict "fleet" $fleet))
    (dict "record" "global_fleet_storage_capacity_bytes" "expr" "sum(kube_node_status_capacity{resource=\"ephemeral_storage\"})" "labels" (dict "fleet" $fleet))
    (dict "record" "global_fleet_node_total" "expr" "count(kube_node_info)" "labels" (dict "fleet" $fleet))
    (dict "record" "global_fleet_node_ready_total" "expr" "count(kube_node_status_condition{condition=\"Ready\",status=\"true\"})" "labels" (dict "fleet" $fleet))
    (dict "record" "global_fleet_cluster_total" "expr" "count(count(kube_node_info) by (cluster))" "labels" (dict "fleet" $fleet))
  )
) }}
{{- end }}
{{- if or (not $enabledGroups) (has "zone_resources" $enabledGroups) }}
{{- $groups = append $groups (dict
  "name" "zone_resources"
  "interval" .Values.config.evaluationInterval
  "rules" (list
    (dict "record" "global_zone_cpu_usage_cores" "expr" "sum(irate(node_cpu_seconds_total{mode!=\"idle\",mode!=\"iowait\"}[5m])) by (cluster)" "labels" (dict "fleet" $fleet))
    (dict "record" "global_zone_cpu_requests_cores" "expr" "sum(kube_pod_container_resource_requests{resource=\"cpu\"}) by (cluster)" "labels" (dict "fleet" $fleet))
    (dict "record" "global_zone_cpu_limits_cores" "expr" "sum(kube_pod_container_resource_limits{resource=\"cpu\"}) by (cluster)" "labels" (dict "fleet" $fleet))
    (dict "record" "global_zone_cpu_capacity_cores" "expr" "count(node_cpu_seconds_total{mode=\"idle\"}) by (cluster)" "labels" (dict "fleet" $fleet))
    (dict "record" "global_zone_memory_usage_bytes" "expr" "sum(node_memory_MemTotal_bytes - node_memory_MemAvailable_bytes) by (cluster)" "labels" (dict "fleet" $fleet))
    (dict "record" "global_zone_memory_requests_bytes" "expr" "sum(kube_pod_container_resource_requests{resource=\"memory\"}) by (cluster)" "labels" (dict "fleet" $fleet))
    (dict "record" "global_zone_memory_limits_bytes" "expr" "sum(kube_pod_container_resource_limits{resource=\"memory\"}) by (cluster)" "labels" (dict "fleet" $fleet))
    (dict "record" "global_zone_memory_capacity_bytes" "expr" "sum(node_memory_MemTotal_bytes) by (cluster)" "labels" (dict "fleet" $fleet))
    (dict "record" "global_zone_storage_usage_bytes" "expr" "sum(container_fs_usage_bytes{namespace!=\"\",container!=\"POD\"}) by (cluster)" "labels" (dict "fleet" $fleet))
    (dict "record" "global_zone_storage_capacity_bytes" "expr" "sum(kube_node_status_capacity{resource=\"ephemeral_storage\"}) by (cluster)" "labels" (dict "fleet" $fleet))
    (dict "record" "global_zone_node_total" "expr" "count(kube_node_info) by (cluster)" "labels" (dict "fleet" $fleet))
    (dict "record" "global_zone_node_ready_total" "expr" "count(kube_node_status_condition{condition=\"Ready\",status=\"true\"}) by (cluster)" "labels" (dict "fleet" $fleet))
    (dict "record" "global_zone_cluster_total" "expr" "count(count(kube_node_info) by (cluster)) by (cluster)" "labels" (dict "fleet" $fleet))
  )
) }}
{{- end }}
{{- if or (not $enabledGroups) (has "cluster_resources" $enabledGroups) }}
{{- $groups = append $groups (dict
  "name" "cluster_resources"
  "interval" .Values.config.evaluationInterval
  "rules" (list
    (dict "record" "global_cluster_cpu_usage_cores" "expr" "sum(irate(node_cpu_seconds_total{mode!=\"idle\",mode!=\"iowait\"}[5m])) by (cluster)" "labels" (dict "fleet" $fleet))
    (dict "record" "global_cluster_cpu_requests_cores" "expr" "sum(kube_pod_container_resource_requests{resource=\"cpu\"}) by (cluster)" "labels" (dict "fleet" $fleet))
    (dict "record" "global_cluster_cpu_limits_cores" "expr" "sum(kube_pod_container_resource_limits{resource=\"cpu\"}) by (cluster)" "labels" (dict "fleet" $fleet))
    (dict "record" "global_cluster_cpu_capacity_cores" "expr" "count(node_cpu_seconds_total{mode=\"idle\"}) by (cluster)" "labels" (dict "fleet" $fleet))
    (dict "record" "global_cluster_memory_usage_bytes" "expr" "sum(node_memory_MemTotal_bytes - node_memory_MemAvailable_bytes) by (cluster)" "labels" (dict "fleet" $fleet))
    (dict "record" "global_cluster_memory_requests_bytes" "expr" "sum(kube_pod_container_resource_requests{resource=\"memory\"}) by (cluster)" "labels" (dict "fleet" $fleet))
    (dict "record" "global_cluster_memory_limits_bytes" "expr" "sum(kube_pod_container_resource_limits{resource=\"memory\"}) by (cluster)" "labels" (dict "fleet" $fleet))
    (dict "record" "global_cluster_memory_capacity_bytes" "expr" "sum(node_memory_MemTotal_bytes) by (cluster)" "labels" (dict "fleet" $fleet))
    (dict "record" "global_cluster_storage_usage_bytes" "expr" "sum(container_fs_usage_bytes{namespace!=\"\",container!=\"POD\"}) by (cluster)" "labels" (dict "fleet" $fleet))
    (dict "record" "global_cluster_storage_capacity_bytes" "expr" "sum(kube_node_status_capacity{resource=\"ephemeral_storage\"}) by (cluster)" "labels" (dict "fleet" $fleet))
    (dict "record" "global_cluster_node_total" "expr" "count(kube_node_info) by (cluster)" "labels" (dict "fleet" $fleet))
    (dict "record" "global_cluster_node_ready_total" "expr" "count(kube_node_status_condition{condition=\"Ready\",status=\"true\"}) by (cluster)" "labels" (dict "fleet" $fleet))
    (dict "record" "global_cluster_pod_total" "expr" "count(kube_pod_info) by (cluster)" "labels" (dict "fleet" $fleet))
    (dict "record" "global_cluster_running_pod_total" "expr" "count(kube_pod_status_phase{phase=\"Running\"}) by (cluster)" "labels" (dict "fleet" $fleet))
    (dict "record" "global_cluster_workload_total" "expr" "count by (cluster) (kube_deployment_status_replicas or kube_statefulset_replicas or kube_daemonset_status_number_available)" "labels" (dict "fleet" $fleet))
  )
) }}
{{- end }}
{{- if or (not $enabledGroups) (has "node_summary" $enabledGroups) }}
{{- $groups = append $groups (dict
  "name" "node_summary"
  "interval" .Values.config.evaluationInterval
  "rules" (list
    (dict "record" "global_node_cpu_usage_cores" "expr" "label_replace(sum(irate(node_cpu_seconds_total{mode!=\"idle\",mode!=\"iowait\"}[5m])) by (cluster,instance), \"node\", \"$1\", \"instance\", \"([^:]+)(?::.*)?\")" "labels" (dict "fleet" $fleet))
    (dict "record" "global_node_cpu_allocatable_cores" "expr" "max(kube_node_status_allocatable{resource=\"cpu\"}) by (cluster,node)" "labels" (dict "fleet" $fleet))
    (dict "record" "global_node_memory_usage_bytes" "expr" "label_replace(sum(node_memory_MemTotal_bytes - node_memory_MemAvailable_bytes) by (cluster,instance), \"node\", \"$1\", \"instance\", \"([^:]+)(?::.*)?\")" "labels" (dict "fleet" $fleet))
    (dict "record" "global_node_memory_allocatable_bytes" "expr" "max(kube_node_status_allocatable{resource=\"memory\"}) by (cluster,node)" "labels" (dict "fleet" $fleet))
    (dict "record" "global_node_pod_total" "expr" "count(kube_pod_info) by (cluster,node)" "labels" (dict "fleet" $fleet))
    (dict "record" "global_node_pod_capacity" "expr" "sum(kube_node_status_capacity{resource=\"pods\"}) by (cluster,node)" "labels" (dict "fleet" $fleet))
    (dict "record" "global_node_ready" "expr" "kube_node_status_condition{condition=\"Ready\",status=\"true\"}" "labels" (dict "fleet" $fleet))
  )
) }}
{{- end }}
{{- if or (not $enabledGroups) (has "control_plane" $enabledGroups) }}
{{- $groups = append $groups (dict
  "name" "control_plane"
  "interval" .Values.config.evaluationInterval
  "rules" (list
    (dict "record" "global_etcd_up" "expr" "label_replace(up{job=\"kube-etcd\"}, \"component\", \"etcd\", \"\", \"\")" "labels" (dict "fleet" $fleet))
    (dict "record" "global_etcd_has_leader" "expr" "label_replace(etcd_server_has_leader, \"component\", \"etcd\", \"\", \"\")" "labels" (dict "fleet" $fleet))
    (dict "record" "global_etcd_backend_commit_duration_seconds_p99" "expr" "histogram_quantile(0.99, sum(rate(etcd_disk_backend_commit_duration_seconds_bucket[5m])) by (cluster, le))" "labels" (dict "fleet" $fleet "component" "etcd"))
    (dict "record" "global_etcd_request_failures_total" "expr" "sum(rate(etcd_request_failures_total[5m])) by (cluster)" "labels" (dict "fleet" $fleet "component" "etcd"))
    (dict "record" "global_apiserver_request_qps" "expr" "sum(rate(apiserver_request_total[5m])) by (cluster)" "labels" (dict "fleet" $fleet "component" "apiserver"))
    (dict "record" "global_apiserver_request_duration_seconds_p99" "expr" "histogram_quantile(0.99, sum(rate(apiserver_request_duration_seconds_bucket[5m])) by (cluster, le))" "labels" (dict "fleet" $fleet "component" "apiserver"))
    (dict "record" "global_apiserver_request_errors_total" "expr" "sum(rate(apiserver_request_total{code=~\"5..\"}[5m])) by (cluster)" "labels" (dict "fleet" $fleet "component" "apiserver"))
    (dict "record" "global_scheduler_schedule_attempts_total" "expr" "sum(rate(scheduler_schedule_attempts_total[5m])) by (cluster)" "labels" (dict "fleet" $fleet "component" "scheduler"))
    (dict "record" "global_scheduler_e2e_scheduling_duration_seconds_p99" "expr" "histogram_quantile(0.99, sum(rate(scheduler_e2e_scheduling_duration_seconds_bucket[5m])) by (cluster, le))" "labels" (dict "fleet" $fleet "component" "scheduler"))
    (dict "record" "global_scheduler_schedule_failures_total" "expr" "sum(rate(scheduler_schedule_attempts_total{result=\"unschedulable\"}[5m])) by (cluster)" "labels" (dict "fleet" $fleet "component" "scheduler"))
  )
) }}
{{- end }}
{{- if or (not $enabledGroups) (has "workspace_usage" $enabledGroups) }}
{{- $groups = append $groups (dict
  "name" "workspace_usage"
  "interval" .Values.config.evaluationInterval
  "rules" (list
    (dict "record" "global_workspace_cpu_used_cores" "expr" "label_replace(sum by (cluster, label_kubesphere_io_workspace) (sum(irate(container_cpu_usage_seconds_total{namespace!=\"\"}[5m])) by (cluster,namespace) * on(cluster,namespace) group_left(label_kubesphere_io_workspace) max by (cluster, namespace, label_kubesphere_io_workspace) (kube_namespace_labels{label_kubesphere_io_workspace!=\"\"})), \"workspace\", \"$1\", \"label_kubesphere_io_workspace\", \"(.+)\")" "labels" (dict "fleet" $fleet))
    (dict "record" "global_workspace_memory_used_bytes" "expr" "label_replace(sum by (cluster, label_kubesphere_io_workspace) (sum(container_memory_working_set_bytes{namespace!=\"\"}) by (cluster,namespace) * on(cluster,namespace) group_left(label_kubesphere_io_workspace) max by (cluster, namespace, label_kubesphere_io_workspace) (kube_namespace_labels{label_kubesphere_io_workspace!=\"\"})), \"workspace\", \"$1\", \"label_kubesphere_io_workspace\", \"(.+)\")" "labels" (dict "fleet" $fleet))
    (dict "record" "global_workspace_storage_used_bytes" "expr" "label_replace(sum by (cluster, label_kubesphere_io_workspace) (sum(container_fs_usage_bytes{namespace!=\"\",container!=\"POD\"}) by (cluster,namespace) * on(cluster,namespace) group_left(label_kubesphere_io_workspace) max by (cluster, namespace, label_kubesphere_io_workspace) (kube_namespace_labels{label_kubesphere_io_workspace!=\"\"})), \"workspace\", \"$1\", \"label_kubesphere_io_workspace\", \"(.+)\")" "labels" (dict "fleet" $fleet))
    (dict "record" "global_workspace_pod_total" "expr" "label_replace(sum by (cluster, label_kubesphere_io_workspace) (count(kube_pod_info) by (cluster,namespace) * on(cluster,namespace) group_left(label_kubesphere_io_workspace) max by (cluster, namespace, label_kubesphere_io_workspace) (kube_namespace_labels{label_kubesphere_io_workspace!=\"\"})), \"workspace\", \"$1\", \"label_kubesphere_io_workspace\", \"(.+)\")" "labels" (dict "fleet" $fleet))
    (dict "record" "global_workspace_running_pod_total" "expr" "label_replace(sum by (cluster, label_kubesphere_io_workspace) (count(kube_pod_status_phase{phase=\"Running\"}) by (cluster,namespace) * on(cluster,namespace) group_left(label_kubesphere_io_workspace) max by (cluster, namespace, label_kubesphere_io_workspace) (kube_namespace_labels{label_kubesphere_io_workspace!=\"\"})), \"workspace\", \"$1\", \"label_kubesphere_io_workspace\", \"(.+)\")" "labels" (dict "fleet" $fleet))
    (dict "record" "global_workspace_workload_total" "expr" "label_replace(sum by (cluster, label_kubesphere_io_workspace) (count by (cluster,namespace) (kube_deployment_status_replicas or kube_statefulset_replicas or kube_daemonset_status_number_available) * on(cluster,namespace) group_left(label_kubesphere_io_workspace) max by (cluster, namespace, label_kubesphere_io_workspace) (kube_namespace_labels{label_kubesphere_io_workspace!=\"\"})), \"workspace\", \"$1\", \"label_kubesphere_io_workspace\", \"(.+)\")" "labels" (dict "fleet" $fleet))
    (dict "record" "global_workspace_namespace_total" "expr" "label_replace(count by (cluster, label_kubesphere_io_workspace) (max by (cluster, namespace, label_kubesphere_io_workspace) (kube_namespace_labels{label_kubesphere_io_workspace!=\"\"})), \"workspace\", \"$1\", \"label_kubesphere_io_workspace\", \"(.+)\")" "labels" (dict "fleet" $fleet))
  )
) }}
{{- end }}
{{- if or (not $enabledGroups) (has "namespace_usage" $enabledGroups) }}
{{- $groups = append $groups (dict
  "name" "namespace_usage"
  "interval" .Values.config.evaluationInterval
  "rules" (list
    (dict "record" "global_namespace_cpu_used_cores" "expr" "label_replace(sum(irate(container_cpu_usage_seconds_total{namespace!=\"\"}[5m])) by (cluster,namespace) * on(cluster,namespace) group_left(label_kubesphere_io_workspace) max by (cluster, namespace, label_kubesphere_io_workspace) (kube_namespace_labels{label_kubesphere_io_workspace!=\"\"}), \"workspace\", \"$1\", \"label_kubesphere_io_workspace\", \"(.+)\")" "labels" (dict "fleet" $fleet))
    (dict "record" "global_namespace_memory_used_bytes" "expr" "label_replace(sum(container_memory_working_set_bytes{namespace!=\"\"}) by (cluster,namespace) * on(cluster,namespace) group_left(label_kubesphere_io_workspace) max by (cluster, namespace, label_kubesphere_io_workspace) (kube_namespace_labels{label_kubesphere_io_workspace!=\"\"}), \"workspace\", \"$1\", \"label_kubesphere_io_workspace\", \"(.+)\")" "labels" (dict "fleet" $fleet))
    (dict "record" "global_namespace_storage_used_bytes" "expr" "label_replace(sum(container_fs_usage_bytes{namespace!=\"\",container!=\"POD\"}) by (cluster,namespace) * on(cluster,namespace) group_left(label_kubesphere_io_workspace) max by (cluster, namespace, label_kubesphere_io_workspace) (kube_namespace_labels{label_kubesphere_io_workspace!=\"\"}), \"workspace\", \"$1\", \"label_kubesphere_io_workspace\", \"(.+)\")" "labels" (dict "fleet" $fleet))
    (dict "record" "global_namespace_pod_total" "expr" "label_replace(count(kube_pod_info) by (cluster,namespace) * on(cluster,namespace) group_left(label_kubesphere_io_workspace) max by (cluster, namespace, label_kubesphere_io_workspace) (kube_namespace_labels{label_kubesphere_io_workspace!=\"\"}), \"workspace\", \"$1\", \"label_kubesphere_io_workspace\", \"(.+)\")" "labels" (dict "fleet" $fleet))
    (dict "record" "global_namespace_running_pod_total" "expr" "label_replace(count(kube_pod_status_phase{phase=\"Running\"}) by (cluster,namespace) * on(cluster,namespace) group_left(label_kubesphere_io_workspace) max by (cluster, namespace, label_kubesphere_io_workspace) (kube_namespace_labels{label_kubesphere_io_workspace!=\"\"}), \"workspace\", \"$1\", \"label_kubesphere_io_workspace\", \"(.+)\")" "labels" (dict "fleet" $fleet))
    (dict "record" "global_namespace_workload_total" "expr" "label_replace(count by (cluster,namespace) (kube_deployment_status_replicas or kube_statefulset_replicas or kube_daemonset_status_number_available) * on(cluster,namespace) group_left(label_kubesphere_io_workspace) max by (cluster, namespace, label_kubesphere_io_workspace) (kube_namespace_labels{label_kubesphere_io_workspace!=\"\"}), \"workspace\", \"$1\", \"label_kubesphere_io_workspace\", \"(.+)\")" "labels" (dict "fleet" $fleet))
  )
) }}
{{- end }}
{{- if or (not $enabledGroups) (has "resource_listing" $enabledGroups) }}
{{- $groups = append $groups (dict
  "name" "resource_listing"
  "interval" .Values.config.evaluationInterval
  "rules" (list
    (dict "record" "global_namespace_info" "expr" "label_replace(max by (cluster,namespace,label_kubesphere_io_workspace) (kube_namespace_labels) * 0 + 1, \"workspace\", \"$1\", \"label_kubesphere_io_workspace\", \"(.+)\")" "labels" (dict "fleet" $fleet))
    (dict "record" "global_pod_info" "expr" "max by (cluster,namespace,pod,node) (kube_pod_info) * 0 + 1" "labels" (dict "fleet" $fleet))
    (dict "record" "global_pod_phase" "expr" "label_replace(max by (cluster,namespace,pod,phase) (kube_pod_status_phase == 1) * on(cluster,namespace) group_left(label_kubesphere_io_workspace) max by (cluster, namespace, label_kubesphere_io_workspace) (kube_namespace_labels{label_kubesphere_io_workspace!=\"\"}), \"workspace\", \"$1\", \"label_kubesphere_io_workspace\", \"(.+)\")" "labels" (dict "fleet" $fleet))
    (dict "record" "global_pod_restart_count" "expr" "sum by (cluster,namespace,pod) (kube_pod_container_status_restarts_total)" "labels" (dict "fleet" $fleet))
    (dict "record" "global_deployment_info" "expr" "max by (cluster,namespace,deployment) (kube_deployment_created) * 0 + 1" "labels" (dict "fleet" $fleet))
    (dict "record" "global_deployment_replicas_desired" "expr" "max by (cluster,namespace,deployment) (kube_deployment_spec_replicas)" "labels" (dict "fleet" $fleet))
    (dict "record" "global_deployment_replicas_available" "expr" "max by (cluster,namespace,deployment) (kube_deployment_status_replicas_available)" "labels" (dict "fleet" $fleet))
    (dict "record" "global_deployment_replicas_ready" "expr" "max by (cluster,namespace,deployment) (kube_deployment_status_replicas_ready)" "labels" (dict "fleet" $fleet))
    (dict "record" "global_statefulset_info" "expr" "max by (cluster,namespace,statefulset) (kube_statefulset_created) * 0 + 1" "labels" (dict "fleet" $fleet))
    (dict "record" "global_statefulset_replicas_desired" "expr" "max by (cluster,namespace,statefulset) (kube_statefulset_replicas)" "labels" (dict "fleet" $fleet))
    (dict "record" "global_statefulset_replicas_ready" "expr" "max by (cluster,namespace,statefulset) (kube_statefulset_status_replicas_ready)" "labels" (dict "fleet" $fleet))
    (dict "record" "global_daemonset_info" "expr" "max by (cluster,namespace,daemonset) (kube_daemonset_created) * 0 + 1" "labels" (dict "fleet" $fleet))
    (dict "record" "global_daemonset_replicas_desired" "expr" "max by (cluster,namespace,daemonset) (kube_daemonset_status_desired_number_scheduled)" "labels" (dict "fleet" $fleet))
    (dict "record" "global_daemonset_replicas_ready" "expr" "max by (cluster,namespace,daemonset) (kube_daemonset_status_number_ready)" "labels" (dict "fleet" $fleet))
    (dict "record" "global_job_info" "expr" "label_replace(max by (cluster,namespace,job_name) (kube_job_info) * 0 + 1, \"job\", \"$1\", \"job_name\", \"(.+)\")" "labels" (dict "fleet" $fleet))
    (dict "record" "global_cronjob_info" "expr" "max by (cluster,namespace,cronjob) (kube_cronjob_info) * 0 + 1" "labels" (dict "fleet" $fleet))
    (dict "record" "global_pvc_info" "expr" "max by (cluster,namespace,persistentvolumeclaim) (kube_persistentvolumeclaim_info) * 0 + 1" "labels" (dict "fleet" $fleet))
    (dict "record" "global_service_info" "expr" "max by (cluster,namespace,service) (kube_service_info) * 0 + 1" "labels" (dict "fleet" $fleet))
    (dict "record" "global_ingress_info" "expr" "max by (cluster,namespace,ingress) (kube_ingress_info) * 0 + 1" "labels" (dict "fleet" $fleet))
  )
) }}
{{- end }}
groups:
{{- $groups | toYaml | nindent 0 }}
{{- end }}

{{/*
Renders the compatibility metrics rules that recreate adapter status signals.
These ensure Global API can continue to determine fleet health, freshness,
and failure state without the adapter. See migration-plan.md §Runtime Compatibility.
*/}}
{{- define "thanos-ruler.compatibilityRules" -}}
{{- $fleet := include "thanos-ruler.fleet" . -}}
groups:
  - name: adapter_compatibility
    interval: {{ .Values.config.evaluationInterval }}
    rules:
      # The compatibility metrics below keep the adapter-era Global queries
      # working while sourcing status from Thanos Ruler runtime metrics.
      - record: global_fleet_adapter_up
        expr: |
          label_replace(
            max(up{job=~".*thanos-ruler.*"}) or vector(0),
            "fleet", "{{ $fleet }}", "", ""
          )
      - record: global_fleet_adapter_last_collect_timestamp_seconds
        expr: |
          label_replace(
            max(prometheus_rule_group_last_evaluation_timestamp_seconds{job=~".*thanos-ruler.*"}) or vector(0),
            "fleet", "{{ $fleet }}", "", ""
          )
      - record: global_fleet_adapter_last_successful_collect_timestamp_seconds
        expr: |
          label_replace(
            max(prometheus_rule_group_last_evaluation_timestamp_seconds{job=~".*thanos-ruler.*"}) or vector(0),
            "fleet", "{{ $fleet }}", "", ""
          )
      - record: global_fleet_adapter_query_failure_total
        expr: |
          label_replace(
            sum(prometheus_rule_evaluation_failures_total{job=~".*thanos-ruler.*"}) or vector(0),
            "fleet", "{{ $fleet }}", "", ""
          )
      - record: global_fleet_adapter_collection_duration_seconds
        expr: |
          label_replace(
            max(prometheus_rule_group_last_duration_seconds{job=~".*thanos-ruler.*"}) or vector(0),
            "fleet", "{{ $fleet }}", "", ""
          )
      - record: global_fleet_adapter_exported_series_total
        expr: |
          label_replace(
            max(thanos_rule_loaded_rules{job=~".*thanos-ruler.*"}) or vector(0),
            "fleet", "{{ $fleet }}", "", ""
          )
{{- end }}

{{/*
Renders the Thanos Ruler command-line arguments.
*/}}
{{- define "thanos-ruler.args" -}}
- rule
- --query={{ .Values.config.queryEndpoint }}
- --eval-interval={{ .Values.config.evaluationInterval }}
- --data-dir=/data
- --rule-file=/etc/thanos-ruler/rules/recording-rules.yaml
{{- if .Values.config.compatibilityMetricsRules }}
- --rule-file=/etc/thanos-ruler/rules/compatibility-rules.yaml
{{- end }}
- --remote-write.config-file=/etc/thanos-ruler/remote-write/remote-write.yaml
- --http-address=0.0.0.0:{{ .Values.service.httpPort }}
- --grpc-address=0.0.0.0:{{ .Values.service.grpcPort }}
- --log.level=info
- --log.format=logfmt
{{ include "thanos-ruler.externalLabels" . }}
- --web.external-prefix=
{{- end }}
