{{/* vim: set filetype=mustache: */}}
{{- define "global-relay.name" -}}
{{- default .Chart.Name .Values.nameOverride | trunc 63 | trimSuffix "-" }}
{{- end }}

{{- define "global-relay.fullname" -}}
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

{{- define "global-relay.chart" -}}
{{- printf "%s-%s" .Chart.Name .Chart.Version | replace "+" "_" | trunc 63 | trimSuffix "-" }}
{{- end }}

{{- define "global-relay.labels" -}}
helm.sh/chart: {{ include "global-relay.chart" . }}
{{ include "global-relay.selectorLabels" . }}
{{- if .Chart.AppVersion }}
app.kubernetes.io/version: {{ .Chart.AppVersion | quote }}
{{- end }}
app.kubernetes.io/managed-by: {{ .Release.Service }}
{{- end }}

{{- define "global-relay.selectorLabels" -}}
app.kubernetes.io/name: {{ include "global-relay.name" . }}
app.kubernetes.io/instance: {{ .Release.Name }}
{{- end }}

{{- define "global-relay.commonImage" -}}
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

{{- define "global-relay.image" -}}
{{- $image := dict "registry" .Values.image.registry "repository" .Values.image.repository "tag" (.Values.image.tag | default .Chart.AppVersion) -}}
{{- include "global-relay.commonImage" (dict "image" $image "global" .Values.global) -}}
{{- end }}

{{- define "global-relay.testImage" -}}
{{- $image := dict "registry" "" "repository" "busybox" "tag" "1.36" -}}
{{- include "global-relay.commonImage" (dict "image" $image "global" .Values.global) -}}
{{- end }}

{{- define "global-relay.serviceAccountName" -}}
{{- if .Values.serviceAccount.create }}
{{- default (include "global-relay.fullname" .) .Values.serviceAccount.name }}
{{- else }}
{{- default "default" .Values.serviceAccount.name }}
{{- end }}
{{- end }}

{{- define "global-relay.remoteWriteSecretName" -}}
{{- printf "%s-remote-write" (include "global-relay.fullname" .) }}
{{- end }}

{{/*
Resolve the reporting scope identity configured for this fleet package.
*/}}
{{- define "global-relay.fleet" -}}
{{- .Values.config.fleet -}}
{{- end }}

{{/*
Render external labels for Global Relay. The fleet label is always present so
recording-rule output remains compatible with the current Global contract.
*/}}
{{- define "global-relay.externalLabels" -}}
{{- $labels := dict -}}
{{- range $key, $value := .Values.config.remoteWrite.externalLabels }}
{{- $_ := set $labels $key $value }}
{{- end }}
{{- if not (hasKey $labels "fleet") }}
{{- $_ := set $labels "fleet" (include "global-relay.fleet" .) }}
{{- end }}
{{- range $key := keys $labels | sortAlpha }}
- --label={{ $key }}="{{ get $labels $key }}"
{{- end }}
{{- end }}

{{/*
Render a Prometheus-compatible remote_write config for stateless Global Relay.
*/}}
{{- define "global-relay.remoteWriteConfig" -}}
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
Each rule group corresponds to a phase-1 monitoring view.
The fleet label is injected statically for all emitted summary metrics.
*/}}
{{- define "global-relay.recordingRules" -}}
{{- $fleet := include "global-relay.fleet" . -}}
{{- $groups := list -}}
{{- $enabledGroups := .Values.config.ruleGroups -}}
{{- $containerUsageSelector := "namespace!=\"\",container!=\"\",container!=\"POD\"" -}}
{{- $podUsageFallbackSelector := "namespace!=\"\",container!=\"POD\"" -}}
{{- $cpuUsedByNamespace := printf "sum by (cluster, namespace) ((irate(container_cpu_usage_seconds_total{%s}[5m])) or (irate(container_cpu_usage_seconds_total{%s}[5m]) unless on(cluster, namespace, pod) irate(container_cpu_usage_seconds_total{%s}[5m])))" $containerUsageSelector $podUsageFallbackSelector $containerUsageSelector -}}
{{- $memoryUsedByNamespace := printf "sum by (cluster, namespace) ((container_memory_working_set_bytes{%s}) or (container_memory_working_set_bytes{%s} unless on(cluster, namespace, pod) container_memory_working_set_bytes{%s}))" $containerUsageSelector $podUsageFallbackSelector $containerUsageSelector -}}
{{- $pvcStorageTypeLabels := "label_replace(max by (cluster, storageclass, label_storage_kubesphere_io_storagetype) (kube_storageclass_labels{label_storage_kubesphere_io_storagetype!=\"\"}), \"storage_type\", \"$1\", \"label_storage_kubesphere_io_storagetype\", \"(.+)\")" -}}
{{- $pvcInfoWithStorageType := printf "(max by (cluster, namespace, persistentvolumeclaim, storageclass) (kube_persistentvolumeclaim_info) * on(cluster, storageclass) group_left(storage_type) %s or label_replace((max by (cluster, namespace, persistentvolumeclaim, storageclass) (kube_persistentvolumeclaim_info) unless on(cluster, storageclass) max by (cluster, storageclass) (kube_storageclass_labels{label_storage_kubesphere_io_storagetype!=\"\"})), \"storage_type\", \"Unclassified\", \"storageclass\", \".*\"))" $pvcStorageTypeLabels -}}
{{- $pvcRequestedByNamespaceStorageType := printf "sum by (cluster, namespace, storage_type) (kubelet_volume_stats_capacity_bytes * on(cluster, namespace, persistentvolumeclaim) group_left(storage_type) %s)" $pvcInfoWithStorageType -}}
{{- $pvcUsedByNamespaceStorageType := printf "sum by (cluster, namespace, storage_type) (kubelet_volume_stats_used_bytes * on(cluster, namespace, persistentvolumeclaim) group_left(storage_type) %s)" $pvcInfoWithStorageType -}}
{{- $pvcTotalByNamespaceStorageType := printf "count by (cluster, namespace, storage_type) (%s)" $pvcInfoWithStorageType -}}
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
    (dict "record" "global_fleet_storage_usage_bytes" "expr" "sum(node:node_filesystem_used_bytes:sum) by ()" "labels" (dict "fleet" $fleet))
    (dict "record" "global_fleet_storage_capacity_bytes" "expr" "sum(node:node_filesystem_bytes_total:sum) by ()" "labels" (dict "fleet" $fleet))
    (dict "record" "global_fleet_disk_used_bytes" "expr" "sum(node:node_filesystem_used_bytes:sum) by ()" "labels" (dict "fleet" $fleet))
    (dict "record" "global_fleet_disk_capacity_bytes" "expr" "sum(node:node_filesystem_bytes_total:sum) by ()" "labels" (dict "fleet" $fleet))
    (dict "record" "global_fleet_node_total" "expr" "count(kube_node_info)" "labels" (dict "fleet" $fleet))
    (dict "record" "global_fleet_node_ready_total" "expr" "sum(kube_node_status_condition{condition=\"Ready\",status=\"true\"} == 1)" "labels" (dict "fleet" $fleet))
    (dict "record" "global_fleet_cluster_total" "expr" "count(count(kube_node_info) by (cluster))" "labels" (dict "fleet" $fleet))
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
    (dict "record" "global_cluster_storage_usage_bytes" "expr" "sum(node:node_filesystem_used_bytes:sum) by (cluster)" "labels" (dict "fleet" $fleet))
    (dict "record" "global_cluster_storage_capacity_bytes" "expr" "sum(node:node_filesystem_bytes_total:sum) by (cluster)" "labels" (dict "fleet" $fleet))
    (dict "record" "global_cluster_disk_used_bytes" "expr" "sum(node:node_filesystem_used_bytes:sum) by (cluster)" "labels" (dict "fleet" $fleet))
    (dict "record" "global_cluster_disk_capacity_bytes" "expr" "sum(node:node_filesystem_bytes_total:sum) by (cluster)" "labels" (dict "fleet" $fleet))
    (dict "record" "global_cluster_node_total" "expr" "count(kube_node_info) by (cluster)" "labels" (dict "fleet" $fleet))
    (dict "record" "global_cluster_node_ready_total" "expr" "sum(kube_node_status_condition{condition=\"Ready\",status=\"true\"} == 1) by (cluster)" "labels" (dict "fleet" $fleet))
    (dict "record" "global_cluster_ready" "expr" "sum without (kubesphere_cluster) (label_replace(max by (kubesphere_cluster) (kubesphere_cluster_status_conditions{type=\"Ready\"}), \"cluster\", \"$1\", \"kubesphere_cluster\", \"(.+)\"))" "labels" (dict "fleet" $fleet))
    (dict "record" "global_cluster_pod_total" "expr" "count(kube_pod_info) by (cluster)" "labels" (dict "fleet" $fleet))
    (dict "record" "global_cluster_pod_capacity" "expr" "sum(kube_node_status_capacity{resource=\"pods\"}) by (cluster)" "labels" (dict "fleet" $fleet))
    (dict "record" "global_cluster_running_pod_total" "expr" "sum(kube_pod_status_phase{phase=\"Running\"} == 1) by (cluster)" "labels" (dict "fleet" $fleet))
    (dict "record" "global_cluster_workload_total" "expr" "count by (cluster) (kube_deployment_status_replicas or kube_statefulset_replicas or kube_daemonset_status_number_available)" "labels" (dict "fleet" $fleet))
  )
) }}
{{- end }}
{{- if or (not $enabledGroups) (has "node_summary" $enabledGroups) }}
{{- $nodeRoleMap := "(\n  label_replace(max by (cluster, node) (kube_node_role{role=~\"control-plane|master\"}), \"node_role\", \"control-plane\", \"\", \"\")\n  or\n  label_replace(max by (cluster, node) (kube_node_role{role=\"compute\"}) unless on (cluster, node) max by (cluster, node) (kube_node_role{role=~\"control-plane|master\"}), \"node_role\", \"compute\", \"\", \"\")\n  or\n  label_replace(max by (cluster, node) (kube_node_role{role!~\"control-plane|master|compute\"}) unless on (cluster, node) max by (cluster, node) (kube_node_role{role=~\"control-plane|master|compute\"}), \"node_role\", \"worker\", \"\", \"\")\n  or\n  label_replace(max by (cluster, node) (kube_node_info) unless on (cluster, node) max by (cluster, node) (kube_node_role), \"node_role\", \"worker\", \"\", \"\")\n)" -}}
{{- $nodeCPUUsage := "(\n  label_replace(\n    sum(irate(node_cpu_seconds_total{mode!=\"idle\",mode!=\"iowait\"}[5m])) by (cluster,instance)\n      * on (cluster, instance) group_left(nodename)\n        max by (cluster, instance, nodename) (node_uname_info),\n    \"node\", \"$1\", \"nodename\", \"(.+)\"\n  )\n  or\n  label_replace(\n    sum(irate(node_cpu_seconds_total{mode!=\"idle\",mode!=\"iowait\"}[5m])) by (cluster,instance)\n      unless on (cluster, instance) max by (cluster, instance) (node_uname_info),\n    \"node\", \"$1\", \"instance\", \"([^:]+)(?::.*)?\"\n  )\n)" -}}
{{- $nodeMemoryUsage := "(\n  label_replace(\n    sum(node_memory_MemTotal_bytes - node_memory_MemAvailable_bytes) by (cluster,instance)\n      * on (cluster, instance) group_left(nodename)\n        max by (cluster, instance, nodename) (node_uname_info),\n    \"node\", \"$1\", \"nodename\", \"(.+)\"\n  )\n  or\n  label_replace(\n    sum(node_memory_MemTotal_bytes - node_memory_MemAvailable_bytes) by (cluster,instance)\n      unless on (cluster, instance) max by (cluster, instance) (node_uname_info),\n    \"node\", \"$1\", \"instance\", \"([^:]+)(?::.*)?\"\n  )\n)" -}}
{{- $groups = append $groups (dict
  "name" "node_summary"
  "interval" .Values.config.evaluationInterval
  "rules" (list
    (dict "record" "global_node_cpu_usage_cores" "expr" (printf "max by (cluster, node, node_role) (%s * on (cluster, node) group_left(node_role) %s)" $nodeCPUUsage $nodeRoleMap) "labels" (dict "fleet" $fleet))
    (dict "record" "global_node_cpu_allocatable_cores" "expr" (printf "max(kube_node_status_allocatable{resource=\"cpu\"}) by (cluster,node) * on (cluster, node) group_left(node_role) %s" $nodeRoleMap) "labels" (dict "fleet" $fleet))
    (dict "record" "global_node_memory_usage_bytes" "expr" (printf "max by (cluster, node, node_role) (%s * on (cluster, node) group_left(node_role) %s)" $nodeMemoryUsage $nodeRoleMap) "labels" (dict "fleet" $fleet))
    (dict "record" "global_node_memory_allocatable_bytes" "expr" (printf "max(kube_node_status_allocatable{resource=\"memory\"}) by (cluster,node) * on (cluster, node) group_left(node_role) %s" $nodeRoleMap) "labels" (dict "fleet" $fleet))
    (dict "record" "global_node_pod_total" "expr" (printf "count(kube_pod_info) by (cluster,node) * on (cluster, node) group_left(node_role) %s" $nodeRoleMap) "labels" (dict "fleet" $fleet))
    (dict "record" "global_node_pod_capacity" "expr" (printf "sum(kube_node_status_capacity{resource=\"pods\"}) by (cluster,node) * on (cluster, node) group_left(node_role) %s" $nodeRoleMap) "labels" (dict "fleet" $fleet))
    (dict "record" "global_node_ready" "expr" (printf "max by (cluster, node, node_role, condition, status) ((kube_node_status_condition{condition=\"Ready\",status=\"true\"} == 1) * on (cluster, node) group_left(node_role) %s)" $nodeRoleMap) "labels" (dict "fleet" $fleet))
  )
) }}
{{- end }}
{{- if or (not $enabledGroups) (has "control_plane" $enabledGroups) }}
{{- $groups = append $groups (dict
  "name" "control_plane"
  "interval" .Values.config.evaluationInterval
  "rules" (list
    (dict "record" "global_etcd_up" "expr" "sum by (cluster, component) (label_replace(up{job=\"kube-etcd\"}, \"component\", \"etcd\", \"\", \"\"))" "labels" (dict "fleet" $fleet))
    (dict "record" "global_etcd_has_leader" "expr" "sum by (cluster, component) (label_replace(etcd_server_has_leader, \"component\", \"etcd\", \"\", \"\"))" "labels" (dict "fleet" $fleet))
    (dict "record" "global_etcd_backend_commit_duration_seconds_p99" "expr" "histogram_quantile(0.99, sum(rate(etcd_disk_backend_commit_duration_seconds_bucket[5m])) by (cluster, le))" "labels" (dict "fleet" $fleet "component" "etcd"))
    (dict "record" "global_etcd_request_failures_rate" "expr" "sum(rate(etcd_server_proposals_failed_total[5m])) by (cluster)" "labels" (dict "fleet" $fleet "component" "etcd"))
    (dict "record" "global_apiserver_request_qps" "expr" "sum(rate(apiserver_request_total[5m])) by (cluster)" "labels" (dict "fleet" $fleet "component" "apiserver"))
    (dict "record" "global_apiserver_request_duration_seconds_p99" "expr" "histogram_quantile(0.99, sum(rate(apiserver_request_duration_seconds_bucket[5m])) by (cluster, le))" "labels" (dict "fleet" $fleet "component" "apiserver"))
    (dict "record" "global_apiserver_request_errors_rate" "expr" "sum(rate(apiserver_request_total{code=~\"5..\"}[5m])) by (cluster)" "labels" (dict "fleet" $fleet "component" "apiserver"))
    (dict "record" "global_scheduler_schedule_attempts_rate" "expr" "sum(rate(scheduler_schedule_attempts_total[5m])) by (cluster)" "labels" (dict "fleet" $fleet "component" "scheduler"))
    (dict "record" "global_scheduler_e2e_scheduling_duration_seconds_p99" "expr" "histogram_quantile(0.99, sum(rate(scheduler_pod_scheduling_sli_duration_seconds_bucket[5m])) by (cluster, le))" "labels" (dict "fleet" $fleet "component" "scheduler"))
    (dict "record" "global_scheduler_schedule_failures_rate" "expr" "sum(rate(scheduler_schedule_attempts_total{result=\"unschedulable\"}[5m])) by (cluster)" "labels" (dict "fleet" $fleet "component" "scheduler"))
  )
) }}
{{- end }}
{{- if or (not $enabledGroups) (has "workspace_usage" $enabledGroups) }}
{{- $groups = append $groups (dict
  "name" "workspace_usage"
  "interval" .Values.config.evaluationInterval
  "rules" (list
    (dict "record" "global_workspace_cpu_used_cores" "expr" (printf "sum without (label_kubesphere_io_workspace) (label_replace(sum by (cluster, label_kubesphere_io_workspace) (%s * on(cluster,namespace) group_left(label_kubesphere_io_workspace) max by (cluster, namespace, label_kubesphere_io_workspace) (kube_namespace_labels{label_kubesphere_io_workspace!=\"\"})), \"workspace\", \"$1\", \"label_kubesphere_io_workspace\", \"(.+)\"))" $cpuUsedByNamespace) "labels" (dict "fleet" $fleet))
    (dict "record" "global_workspace_memory_used_bytes" "expr" (printf "sum without (label_kubesphere_io_workspace) (label_replace(sum by (cluster, label_kubesphere_io_workspace) (%s * on(cluster,namespace) group_left(label_kubesphere_io_workspace) max by (cluster, namespace, label_kubesphere_io_workspace) (kube_namespace_labels{label_kubesphere_io_workspace!=\"\"})), \"workspace\", \"$1\", \"label_kubesphere_io_workspace\", \"(.+)\"))" $memoryUsedByNamespace) "labels" (dict "fleet" $fleet))
    (dict "record" "global_workspace_pod_total" "expr" "sum without (label_kubesphere_io_workspace) (label_replace(sum by (cluster, label_kubesphere_io_workspace) (count(kube_pod_info) by (cluster,namespace) * on(cluster,namespace) group_left(label_kubesphere_io_workspace) max by (cluster, namespace, label_kubesphere_io_workspace) (kube_namespace_labels{label_kubesphere_io_workspace!=\"\"})), \"workspace\", \"$1\", \"label_kubesphere_io_workspace\", \"(.+)\"))" "labels" (dict "fleet" $fleet))
    (dict "record" "global_workspace_running_pod_total" "expr" "sum without (label_kubesphere_io_workspace) (label_replace(sum by (cluster, label_kubesphere_io_workspace) (sum(kube_pod_status_phase{phase=\"Running\"} == 1) by (cluster,namespace) * on(cluster,namespace) group_left(label_kubesphere_io_workspace) max by (cluster, namespace, label_kubesphere_io_workspace) (kube_namespace_labels{label_kubesphere_io_workspace!=\"\"})), \"workspace\", \"$1\", \"label_kubesphere_io_workspace\", \"(.+)\"))" "labels" (dict "fleet" $fleet))
    (dict "record" "global_workspace_workload_total" "expr" "sum without (label_kubesphere_io_workspace) (label_replace(sum by (cluster, label_kubesphere_io_workspace) (count by (cluster,namespace) (kube_deployment_status_replicas or kube_statefulset_replicas or kube_daemonset_status_number_available) * on(cluster,namespace) group_left(label_kubesphere_io_workspace) max by (cluster, namespace, label_kubesphere_io_workspace) (kube_namespace_labels{label_kubesphere_io_workspace!=\"\"})), \"workspace\", \"$1\", \"label_kubesphere_io_workspace\", \"(.+)\"))" "labels" (dict "fleet" $fleet))
    (dict "record" "global_workspace_namespace_total" "expr" "sum without (label_kubesphere_io_workspace) (label_replace(count by (cluster, label_kubesphere_io_workspace) (max by (cluster, namespace, label_kubesphere_io_workspace) (kube_namespace_labels{label_kubesphere_io_workspace!=\"\"})), \"workspace\", \"$1\", \"label_kubesphere_io_workspace\", \"(.+)\"))" "labels" (dict "fleet" $fleet))
    (dict "record" "global_workspace_cpu_requests_cores" "expr" "sum without (label_kubesphere_io_workspace) (label_replace(sum by (cluster, label_kubesphere_io_workspace) (sum(kube_pod_container_resource_requests{resource=\"cpu\"}) by (cluster,namespace) * on(cluster,namespace) group_left(label_kubesphere_io_workspace) max by (cluster, namespace, label_kubesphere_io_workspace) (kube_namespace_labels{label_kubesphere_io_workspace!=\"\"})), \"workspace\", \"$1\", \"label_kubesphere_io_workspace\", \"(.+)\"))" "labels" (dict "fleet" $fleet))
    (dict "record" "global_workspace_cpu_limits_cores" "expr" "sum without (label_kubesphere_io_workspace) (label_replace(sum by (cluster, label_kubesphere_io_workspace) (sum(kube_pod_container_resource_limits{resource=\"cpu\"}) by (cluster,namespace) * on(cluster,namespace) group_left(label_kubesphere_io_workspace) max by (cluster, namespace, label_kubesphere_io_workspace) (kube_namespace_labels{label_kubesphere_io_workspace!=\"\"})), \"workspace\", \"$1\", \"label_kubesphere_io_workspace\", \"(.+)\"))" "labels" (dict "fleet" $fleet))
    (dict "record" "global_workspace_memory_requests_bytes" "expr" "sum without (label_kubesphere_io_workspace) (label_replace(sum by (cluster, label_kubesphere_io_workspace) (sum(kube_pod_container_resource_requests{resource=\"memory\"}) by (cluster,namespace) * on(cluster,namespace) group_left(label_kubesphere_io_workspace) max by (cluster, namespace, label_kubesphere_io_workspace) (kube_namespace_labels{label_kubesphere_io_workspace!=\"\"})), \"workspace\", \"$1\", \"label_kubesphere_io_workspace\", \"(.+)\"))" "labels" (dict "fleet" $fleet))
    (dict "record" "global_workspace_memory_limits_bytes" "expr" "sum without (label_kubesphere_io_workspace) (label_replace(sum by (cluster, label_kubesphere_io_workspace) (sum(kube_pod_container_resource_limits{resource=\"memory\"}) by (cluster,namespace) * on(cluster,namespace) group_left(label_kubesphere_io_workspace) max by (cluster, namespace, label_kubesphere_io_workspace) (kube_namespace_labels{label_kubesphere_io_workspace!=\"\"})), \"workspace\", \"$1\", \"label_kubesphere_io_workspace\", \"(.+)\"))" "labels" (dict "fleet" $fleet))
    (dict "record" "global_workspace_pvc_requested_bytes" "expr" (printf "sum without (label_kubesphere_io_workspace) (label_replace(sum by (cluster, label_kubesphere_io_workspace, storage_type) (%s * on(cluster,namespace) group_left(label_kubesphere_io_workspace) max by (cluster, namespace, label_kubesphere_io_workspace) (kube_namespace_labels{label_kubesphere_io_workspace!=\"\"})), \"workspace\", \"$1\", \"label_kubesphere_io_workspace\", \"(.+)\"))" $pvcRequestedByNamespaceStorageType) "labels" (dict "fleet" $fleet))
    (dict "record" "global_workspace_pvc_used_bytes" "expr" (printf "sum without (label_kubesphere_io_workspace) (label_replace(sum by (cluster, label_kubesphere_io_workspace, storage_type) (%s * on(cluster,namespace) group_left(label_kubesphere_io_workspace) max by (cluster, namespace, label_kubesphere_io_workspace) (kube_namespace_labels{label_kubesphere_io_workspace!=\"\"})), \"workspace\", \"$1\", \"label_kubesphere_io_workspace\", \"(.+)\"))" $pvcUsedByNamespaceStorageType) "labels" (dict "fleet" $fleet))
    (dict "record" "global_workspace_pvc_total" "expr" (printf "sum without (label_kubesphere_io_workspace) (label_replace(sum by (cluster, label_kubesphere_io_workspace, storage_type) (%s * on(cluster,namespace) group_left(label_kubesphere_io_workspace) max by (cluster, namespace, label_kubesphere_io_workspace) (kube_namespace_labels{label_kubesphere_io_workspace!=\"\"})), \"workspace\", \"$1\", \"label_kubesphere_io_workspace\", \"(.+)\"))" $pvcTotalByNamespaceStorageType) "labels" (dict "fleet" $fleet))
    (dict "record" "global_workspace_resourcequota_hard" "expr" "max by (cluster, workspace, resource) (last_over_time(kubesphere_resourcequota_hard[24h]))" "labels" (dict "fleet" $fleet))
    (dict "record" "global_workspace_resourcequota_used" "expr" "max by (cluster, workspace, resource) (kubesphere_resourcequota_used)" "labels" (dict "fleet" $fleet))
    (dict "record" "global_workspace_pod_oomkilled_total" "expr" "sum without (label_kubesphere_io_workspace) (label_replace(sum by (cluster, label_kubesphere_io_workspace) (max by (cluster, namespace, pod) (kube_pod_container_status_last_terminated_reason{reason=\"OOMKilled\"} == 1) * on(cluster,namespace) group_left(label_kubesphere_io_workspace) max by (cluster, namespace, label_kubesphere_io_workspace) (kube_namespace_labels{label_kubesphere_io_workspace!=\"\"})), \"workspace\", \"$1\", \"label_kubesphere_io_workspace\", \"(.+)\"))" "labels" (dict "fleet" $fleet))
    (dict "record" "global_workspace_deployment_total" "expr" "sum without (label_kubesphere_io_workspace) (label_replace(count by (cluster, label_kubesphere_io_workspace) (max by (cluster, namespace, deployment, label_kubesphere_io_workspace) (kube_deployment_created * on(cluster,namespace) group_left(label_kubesphere_io_workspace) max by (cluster, namespace, label_kubesphere_io_workspace) (kube_namespace_labels{label_kubesphere_io_workspace!=\"\"}))), \"workspace\", \"$1\", \"label_kubesphere_io_workspace\", \"(.+)\"))" "labels" (dict "fleet" $fleet))
    (dict "record" "global_workspace_statefulset_total" "expr" "sum without (label_kubesphere_io_workspace) (label_replace(count by (cluster, label_kubesphere_io_workspace) (max by (cluster, namespace, statefulset, label_kubesphere_io_workspace) (kube_statefulset_created * on(cluster,namespace) group_left(label_kubesphere_io_workspace) max by (cluster, namespace, label_kubesphere_io_workspace) (kube_namespace_labels{label_kubesphere_io_workspace!=\"\"}))), \"workspace\", \"$1\", \"label_kubesphere_io_workspace\", \"(.+)\"))" "labels" (dict "fleet" $fleet))
    (dict "record" "global_workspace_daemonset_total" "expr" "sum without (label_kubesphere_io_workspace) (label_replace(count by (cluster, label_kubesphere_io_workspace) (max by (cluster, namespace, daemonset, label_kubesphere_io_workspace) (kube_daemonset_created * on(cluster,namespace) group_left(label_kubesphere_io_workspace) max by (cluster, namespace, label_kubesphere_io_workspace) (kube_namespace_labels{label_kubesphere_io_workspace!=\"\"}))), \"workspace\", \"$1\", \"label_kubesphere_io_workspace\", \"(.+)\"))" "labels" (dict "fleet" $fleet))
    (dict "record" "global_workspace_job_total" "expr" "sum without (label_kubesphere_io_workspace) (label_replace(count by (cluster, label_kubesphere_io_workspace) (max by (cluster, namespace, job_name, label_kubesphere_io_workspace) (kube_job_created * on(cluster,namespace) group_left(label_kubesphere_io_workspace) max by (cluster, namespace, label_kubesphere_io_workspace) (kube_namespace_labels{label_kubesphere_io_workspace!=\"\"}))), \"workspace\", \"$1\", \"label_kubesphere_io_workspace\", \"(.+)\"))" "labels" (dict "fleet" $fleet))
    (dict "record" "global_workspace_cronjob_total" "expr" "sum without (label_kubesphere_io_workspace) (label_replace(count by (cluster, label_kubesphere_io_workspace) (max by (cluster, namespace, cronjob, label_kubesphere_io_workspace) (kube_cronjob_info * on(cluster,namespace) group_left(label_kubesphere_io_workspace) max by (cluster, namespace, label_kubesphere_io_workspace) (kube_namespace_labels{label_kubesphere_io_workspace!=\"\"}))), \"workspace\", \"$1\", \"label_kubesphere_io_workspace\", \"(.+)\"))" "labels" (dict "fleet" $fleet))
    (dict "record" "global_workspace_service_total" "expr" "sum without (label_kubesphere_io_workspace) (label_replace(count by (cluster, label_kubesphere_io_workspace) (max by (cluster, namespace, service, label_kubesphere_io_workspace) (kube_service_info * on(cluster,namespace) group_left(label_kubesphere_io_workspace) max by (cluster, namespace, label_kubesphere_io_workspace) (kube_namespace_labels{label_kubesphere_io_workspace!=\"\"}))), \"workspace\", \"$1\", \"label_kubesphere_io_workspace\", \"(.+)\"))" "labels" (dict "fleet" $fleet))
    (dict "record" "global_workspace_ingress_total" "expr" "sum without (label_kubesphere_io_workspace) (label_replace(count by (cluster, label_kubesphere_io_workspace) (max by (cluster, namespace, ingress, label_kubesphere_io_workspace) (kube_ingress_created * on(cluster,namespace) group_left(label_kubesphere_io_workspace) max by (cluster, namespace, label_kubesphere_io_workspace) (kube_namespace_labels{label_kubesphere_io_workspace!=\"\"}))), \"workspace\", \"$1\", \"label_kubesphere_io_workspace\", \"(.+)\"))" "labels" (dict "fleet" $fleet))
  )
) }}
{{- end }}
{{- if or (not $enabledGroups) (has "namespace_usage" $enabledGroups) }}
{{- $groups = append $groups (dict
  "name" "namespace_usage"
  "interval" .Values.config.evaluationInterval
  "rules" (list
    (dict "record" "global_namespace_cpu_used_cores" "expr" (printf "sum without (label_kubesphere_io_workspace) (label_replace(%s * on(cluster,namespace) group_left(label_kubesphere_io_workspace) max by (cluster, namespace, label_kubesphere_io_workspace) (kube_namespace_labels{label_kubesphere_io_workspace!=\"\"}), \"workspace\", \"$1\", \"label_kubesphere_io_workspace\", \"(.+)\"))" $cpuUsedByNamespace) "labels" (dict "fleet" $fleet))
    (dict "record" "global_namespace_memory_used_bytes" "expr" (printf "sum without (label_kubesphere_io_workspace) (label_replace(%s * on(cluster,namespace) group_left(label_kubesphere_io_workspace) max by (cluster, namespace, label_kubesphere_io_workspace) (kube_namespace_labels{label_kubesphere_io_workspace!=\"\"}), \"workspace\", \"$1\", \"label_kubesphere_io_workspace\", \"(.+)\"))" $memoryUsedByNamespace) "labels" (dict "fleet" $fleet))
    (dict "record" "global_namespace_pod_total" "expr" "sum without (label_kubesphere_io_workspace) (label_replace(count(kube_pod_info) by (cluster,namespace) * on(cluster,namespace) group_left(label_kubesphere_io_workspace) max by (cluster, namespace, label_kubesphere_io_workspace) (kube_namespace_labels{label_kubesphere_io_workspace!=\"\"}), \"workspace\", \"$1\", \"label_kubesphere_io_workspace\", \"(.+)\"))" "labels" (dict "fleet" $fleet))
    (dict "record" "global_namespace_running_pod_total" "expr" "sum without (label_kubesphere_io_workspace) (label_replace(sum(kube_pod_status_phase{phase=\"Running\"} == 1) by (cluster,namespace) * on(cluster,namespace) group_left(label_kubesphere_io_workspace) max by (cluster, namespace, label_kubesphere_io_workspace) (kube_namespace_labels{label_kubesphere_io_workspace!=\"\"}), \"workspace\", \"$1\", \"label_kubesphere_io_workspace\", \"(.+)\"))" "labels" (dict "fleet" $fleet))
    (dict "record" "global_namespace_workload_total" "expr" "sum without (label_kubesphere_io_workspace) (label_replace(count by (cluster,namespace) (kube_deployment_status_replicas or kube_statefulset_replicas or kube_daemonset_status_number_available) * on(cluster,namespace) group_left(label_kubesphere_io_workspace) max by (cluster, namespace, label_kubesphere_io_workspace) (kube_namespace_labels{label_kubesphere_io_workspace!=\"\"}), \"workspace\", \"$1\", \"label_kubesphere_io_workspace\", \"(.+)\"))" "labels" (dict "fleet" $fleet))
    (dict "record" "global_namespace_cpu_requests_cores" "expr" "sum without (label_kubesphere_io_workspace) (label_replace(sum(kube_pod_container_resource_requests{resource=\"cpu\"}) by (cluster,namespace) * on(cluster,namespace) group_left(label_kubesphere_io_workspace) max by (cluster, namespace, label_kubesphere_io_workspace) (kube_namespace_labels{label_kubesphere_io_workspace!=\"\"}), \"workspace\", \"$1\", \"label_kubesphere_io_workspace\", \"(.+)\"))" "labels" (dict "fleet" $fleet))
    (dict "record" "global_namespace_cpu_limits_cores" "expr" "sum without (label_kubesphere_io_workspace) (label_replace(sum(kube_pod_container_resource_limits{resource=\"cpu\"}) by (cluster,namespace) * on(cluster,namespace) group_left(label_kubesphere_io_workspace) max by (cluster, namespace, label_kubesphere_io_workspace) (kube_namespace_labels{label_kubesphere_io_workspace!=\"\"}), \"workspace\", \"$1\", \"label_kubesphere_io_workspace\", \"(.+)\"))" "labels" (dict "fleet" $fleet))
    (dict "record" "global_namespace_memory_requests_bytes" "expr" "sum without (label_kubesphere_io_workspace) (label_replace(sum(kube_pod_container_resource_requests{resource=\"memory\"}) by (cluster,namespace) * on(cluster,namespace) group_left(label_kubesphere_io_workspace) max by (cluster, namespace, label_kubesphere_io_workspace) (kube_namespace_labels{label_kubesphere_io_workspace!=\"\"}), \"workspace\", \"$1\", \"label_kubesphere_io_workspace\", \"(.+)\"))" "labels" (dict "fleet" $fleet))
    (dict "record" "global_namespace_memory_limits_bytes" "expr" "sum without (label_kubesphere_io_workspace) (label_replace(sum(kube_pod_container_resource_limits{resource=\"memory\"}) by (cluster,namespace) * on(cluster,namespace) group_left(label_kubesphere_io_workspace) max by (cluster, namespace, label_kubesphere_io_workspace) (kube_namespace_labels{label_kubesphere_io_workspace!=\"\"}), \"workspace\", \"$1\", \"label_kubesphere_io_workspace\", \"(.+)\"))" "labels" (dict "fleet" $fleet))
    (dict "record" "global_namespace_pvc_requested_bytes" "expr" (printf "sum without (label_kubesphere_io_workspace) (label_replace(%s * on(cluster,namespace) group_left(label_kubesphere_io_workspace) max by (cluster, namespace, label_kubesphere_io_workspace) (kube_namespace_labels{label_kubesphere_io_workspace!=\"\"}), \"workspace\", \"$1\", \"label_kubesphere_io_workspace\", \"(.+)\"))" $pvcRequestedByNamespaceStorageType) "labels" (dict "fleet" $fleet))
    (dict "record" "global_namespace_pvc_used_bytes" "expr" (printf "sum without (label_kubesphere_io_workspace) (label_replace(%s * on(cluster,namespace) group_left(label_kubesphere_io_workspace) max by (cluster, namespace, label_kubesphere_io_workspace) (kube_namespace_labels{label_kubesphere_io_workspace!=\"\"}), \"workspace\", \"$1\", \"label_kubesphere_io_workspace\", \"(.+)\"))" $pvcUsedByNamespaceStorageType) "labels" (dict "fleet" $fleet))
    (dict "record" "global_namespace_resourcequota_hard" "expr" "sum without (label_kubesphere_io_workspace) (label_replace(sum by (cluster, namespace, label_kubesphere_io_workspace, resource) (kube_resourcequota{type=\"hard\"} * on(cluster,namespace) group_left(label_kubesphere_io_workspace) max by (cluster, namespace, label_kubesphere_io_workspace) (kube_namespace_labels{label_kubesphere_io_workspace!=\"\"})), \"workspace\", \"$1\", \"label_kubesphere_io_workspace\", \"(.+)\"))" "labels" (dict "fleet" $fleet))
    (dict "record" "global_namespace_resourcequota_used" "expr" "sum without (label_kubesphere_io_workspace) (label_replace(sum by (cluster, namespace, label_kubesphere_io_workspace, resource) (kube_resourcequota{type=\"used\"} * on(cluster,namespace) group_left(label_kubesphere_io_workspace) max by (cluster, namespace, label_kubesphere_io_workspace) (kube_namespace_labels{label_kubesphere_io_workspace!=\"\"})), \"workspace\", \"$1\", \"label_kubesphere_io_workspace\", \"(.+)\"))" "labels" (dict "fleet" $fleet))
    (dict "record" "global_namespace_pod_oomkilled_total" "expr" "sum without (label_kubesphere_io_workspace) (label_replace(sum by (cluster, namespace, label_kubesphere_io_workspace) (max by (cluster, namespace, pod) (kube_pod_container_status_last_terminated_reason{reason=\"OOMKilled\"} == 1) * on(cluster,namespace) group_left(label_kubesphere_io_workspace) max by (cluster, namespace, label_kubesphere_io_workspace) (kube_namespace_labels{label_kubesphere_io_workspace!=\"\"})), \"workspace\", \"$1\", \"label_kubesphere_io_workspace\", \"(.+)\"))" "labels" (dict "fleet" $fleet))
    (dict "record" "global_namespace_pod_waiting_total" "expr" "sum without (label_kubesphere_io_workspace) (label_replace(sum by (cluster, namespace, label_kubesphere_io_workspace, reason) ((kube_pod_container_status_waiting_reason == 1) * on(cluster,namespace) group_left(label_kubesphere_io_workspace) max by (cluster, namespace, label_kubesphere_io_workspace) (kube_namespace_labels{label_kubesphere_io_workspace!=\"\"})), \"workspace\", \"$1\", \"label_kubesphere_io_workspace\", \"(.+)\"))" "labels" (dict "fleet" $fleet))
  )
) }}
{{- end }}
{{- if or (not $enabledGroups) (has "resource_listing" $enabledGroups) }}
{{- $groups = append $groups (dict
  "name" "resource_listing"
  "interval" .Values.config.evaluationInterval
  "rules" (list
    (dict "record" "global_namespace_info" "expr" "sum without (label_kubesphere_io_workspace) (label_replace(max by (cluster,namespace,label_kubesphere_io_workspace) (kube_namespace_labels) * 0 + 1, \"workspace\", \"$1\", \"label_kubesphere_io_workspace\", \"(.+)\"))" "labels" (dict "fleet" $fleet))
    (dict "record" "global_pod_info" "expr" "max by (cluster,namespace,pod,node) (kube_pod_info) * 0 + 1" "labels" (dict "fleet" $fleet))
    (dict "record" "global_pod_phase" "expr" "sum without (label_kubesphere_io_workspace) (label_replace(max by (cluster,namespace,pod,phase) (kube_pod_status_phase == 1) * on(cluster,namespace) group_left(label_kubesphere_io_workspace) max by (cluster, namespace, label_kubesphere_io_workspace) (kube_namespace_labels{label_kubesphere_io_workspace!=\"\"}), \"workspace\", \"$1\", \"label_kubesphere_io_workspace\", \"(.+)\"))" "labels" (dict "fleet" $fleet))
    (dict "record" "global_pod_qos_class" "expr" "sum without (label_kubesphere_io_workspace) (label_replace(max by (cluster,namespace,pod,qos_class) (kube_pod_status_qos_class == 1) * on(cluster,namespace) group_left(label_kubesphere_io_workspace) max by (cluster, namespace, label_kubesphere_io_workspace) (kube_namespace_labels{label_kubesphere_io_workspace!=\"\"}), \"workspace\", \"$1\", \"label_kubesphere_io_workspace\", \"(.+)\"))" "labels" (dict "fleet" $fleet))
    (dict "record" "global_pod_restart_count" "expr" "sum without (label_kubesphere_io_workspace) (label_replace(sum by (cluster, namespace, pod, label_kubesphere_io_workspace) (sum by (cluster,namespace,pod) (kube_pod_container_status_restarts_total) * on(cluster,namespace) group_left(label_kubesphere_io_workspace) max by (cluster, namespace, label_kubesphere_io_workspace) (kube_namespace_labels{label_kubesphere_io_workspace!=\"\"})), \"workspace\", \"$1\", \"label_kubesphere_io_workspace\", \"(.+)\"))" "labels" (dict "fleet" $fleet))
    (dict "record" "global_deployment_info" "expr" "sum without (label_kubesphere_io_workspace) (label_replace(max by (cluster,namespace,deployment,label_kubesphere_io_workspace) (kube_deployment_created * on(cluster,namespace) group_left(label_kubesphere_io_workspace) max by (cluster, namespace, label_kubesphere_io_workspace) (kube_namespace_labels{label_kubesphere_io_workspace!=\"\"})) * 0 + 1, \"workspace\", \"$1\", \"label_kubesphere_io_workspace\", \"(.+)\"))" "labels" (dict "fleet" $fleet))
    (dict "record" "global_deployment_replicas_desired" "expr" "max by (cluster,namespace,deployment) (kube_deployment_spec_replicas)" "labels" (dict "fleet" $fleet))
    (dict "record" "global_deployment_replicas_available" "expr" "max by (cluster,namespace,deployment) (kube_deployment_status_replicas_available)" "labels" (dict "fleet" $fleet))
    (dict "record" "global_deployment_replicas_ready" "expr" "max by (cluster,namespace,deployment) (kube_deployment_status_replicas_ready)" "labels" (dict "fleet" $fleet))
    (dict "record" "global_statefulset_info" "expr" "sum without (label_kubesphere_io_workspace) (label_replace(max by (cluster,namespace,statefulset,label_kubesphere_io_workspace) (kube_statefulset_created * on(cluster,namespace) group_left(label_kubesphere_io_workspace) max by (cluster, namespace, label_kubesphere_io_workspace) (kube_namespace_labels{label_kubesphere_io_workspace!=\"\"})) * 0 + 1, \"workspace\", \"$1\", \"label_kubesphere_io_workspace\", \"(.+)\"))" "labels" (dict "fleet" $fleet))
    (dict "record" "global_statefulset_replicas_desired" "expr" "max by (cluster,namespace,statefulset) (kube_statefulset_replicas)" "labels" (dict "fleet" $fleet))
    (dict "record" "global_statefulset_replicas_ready" "expr" "max by (cluster,namespace,statefulset) (kube_statefulset_status_replicas_ready)" "labels" (dict "fleet" $fleet))
    (dict "record" "global_daemonset_info" "expr" "sum without (label_kubesphere_io_workspace) (label_replace(max by (cluster,namespace,daemonset,label_kubesphere_io_workspace) (kube_daemonset_created * on(cluster,namespace) group_left(label_kubesphere_io_workspace) max by (cluster, namespace, label_kubesphere_io_workspace) (kube_namespace_labels{label_kubesphere_io_workspace!=\"\"})) * 0 + 1, \"workspace\", \"$1\", \"label_kubesphere_io_workspace\", \"(.+)\"))" "labels" (dict "fleet" $fleet))
    (dict "record" "global_daemonset_replicas_desired" "expr" "max by (cluster,namespace,daemonset) (kube_daemonset_status_desired_number_scheduled)" "labels" (dict "fleet" $fleet))
    (dict "record" "global_daemonset_replicas_ready" "expr" "max by (cluster,namespace,daemonset) (kube_daemonset_status_number_ready)" "labels" (dict "fleet" $fleet))
    (dict "record" "global_job_info" "expr" "sum without (label_kubesphere_io_workspace) (label_replace(label_replace(max by (cluster,namespace,job_name,label_kubesphere_io_workspace) (kube_job_created * on(cluster,namespace) group_left(label_kubesphere_io_workspace) max by (cluster, namespace, label_kubesphere_io_workspace) (kube_namespace_labels{label_kubesphere_io_workspace!=\"\"})) * 0 + 1, \"job\", \"$1\", \"job_name\", \"(.+)\"), \"workspace\", \"$1\", \"label_kubesphere_io_workspace\", \"(.+)\"))" "labels" (dict "fleet" $fleet))
    (dict "record" "global_cronjob_info" "expr" "sum without (label_kubesphere_io_workspace) (label_replace(max by (cluster,namespace,cronjob,label_kubesphere_io_workspace) (kube_cronjob_info * on(cluster,namespace) group_left(label_kubesphere_io_workspace) max by (cluster, namespace, label_kubesphere_io_workspace) (kube_namespace_labels{label_kubesphere_io_workspace!=\"\"})) * 0 + 1, \"workspace\", \"$1\", \"label_kubesphere_io_workspace\", \"(.+)\"))" "labels" (dict "fleet" $fleet))
    (dict "record" "global_pvc_info" "expr" "max by (cluster,namespace,persistentvolumeclaim) (kube_persistentvolumeclaim_info) * 0 + 1" "labels" (dict "fleet" $fleet))
    (dict "record" "global_service_info" "expr" "sum without (label_kubesphere_io_workspace) (label_replace(max by (cluster,namespace,service,label_kubesphere_io_workspace) (kube_service_info * on(cluster,namespace) group_left(label_kubesphere_io_workspace) max by (cluster, namespace, label_kubesphere_io_workspace) (kube_namespace_labels{label_kubesphere_io_workspace!=\"\"})) * 0 + 1, \"workspace\", \"$1\", \"label_kubesphere_io_workspace\", \"(.+)\"))" "labels" (dict "fleet" $fleet))
    (dict "record" "global_ingress_info" "expr" "max by (cluster,namespace,ingress) (kube_ingress_created) * 0 + 1" "labels" (dict "fleet" $fleet))
  )
) }}
{{- end }}
{{- if or (not $enabledGroups) (has "alert_summary" $enabledGroups) }}
{{- $groups = append $groups (dict
  "name" "alert_summary"
  "interval" .Values.config.evaluationInterval
  "rules" (list
    (dict "record" "global_alerts" "expr" "max by (alertname, alertstate, severity, alerttype, cluster) (ALERTS{alertstate=~\"pending|firing\",severity!=\"\"})" "labels" (dict "fleet" $fleet))
  )
) }}
{{- end }}
groups:
{{- $groups | toYaml | nindent 0 }}
{{- end }}

{{/*
Renders the compatibility metrics rules that expose Global Relay health,
freshness, and failure state for Global API Server. These metrics replace the
legacy adapter self-metrics while keeping the same semantics.
*/}}
{{- define "global-relay.compatibilityRules" -}}
{{- $fleet := include "global-relay.fleet" . -}}
groups:
  - name: relay_health
    interval: {{ .Values.config.evaluationInterval }}
    rules:
      # The metrics below source status from Global Relay runtime metrics so
      # Global API Server can determine fleet health and freshness.
      - record: global_fleet_relay_up
        expr: |
          label_replace(
            max(up{job=~".*global-relay.*"}) or vector(0),
            "fleet", "{{ $fleet }}", "", ""
          )
      - record: global_fleet_relay_last_collect_timestamp_seconds
        expr: |
          label_replace(
            max(prometheus_rule_group_last_evaluation_timestamp_seconds{job=~".*global-relay.*"}) or vector(0),
            "fleet", "{{ $fleet }}", "", ""
          )
      # Last timestamp when rule evaluation did not record any new failures in the
      # trailing window. This approximates "last successful collect" because the
      # raw rule_group timestamp advances even when evaluation fails.
      - record: global_fleet_relay_last_successful_collect_timestamp_seconds
        expr: |
          label_replace(
            (
              max(prometheus_rule_group_last_evaluation_timestamp_seconds{job=~".*global-relay.*"})
              * scalar(sum(increase(prometheus_rule_evaluation_failures_total{job=~".*global-relay.*"}[5m]) or vector(0)) == bool 0)
            ) or vector(0),
            "fleet", "{{ $fleet }}", "", ""
          )
      - record: global_fleet_relay_query_failure_total
        expr: |
          label_replace(
            sum(prometheus_rule_evaluation_failures_total{job=~".*global-relay.*"}) or vector(0),
            "fleet", "{{ $fleet }}", "", ""
          )
      - record: global_fleet_relay_collection_duration_seconds
        expr: |
          label_replace(
            max(prometheus_rule_group_last_duration_seconds{job=~".*global-relay.*"}) or vector(0),
            "fleet", "{{ $fleet }}", "", ""
          )
      - record: global_fleet_relay_exported_series_total
        expr: |
          label_replace(
            max(thanos_rule_loaded_rules{job=~".*global-relay.*"}) or vector(0),
            "fleet", "{{ $fleet }}", "", ""
          )
{{- end }}

{{/*
Renders the Global Relay command-line arguments.
*/}}
{{- define "global-relay.args" -}}
- rule
- --query={{ .Values.config.queryEndpoint }}
- --eval-interval={{ .Values.config.evaluationInterval }}
- --data-dir=/data
- --rule-file=/etc/global-relay/rules/recording-rules.yaml
{{- if .Values.config.compatibilityMetricsRules }}
- --rule-file=/etc/global-relay/rules/compatibility-rules.yaml
{{- end }}
- --remote-write.config-file=/etc/global-relay/remote-write/remote-write.yaml
- --http-address=0.0.0.0:{{ .Values.service.httpPort }}
- --grpc-address=0.0.0.0:{{ .Values.service.grpcPort }}
- --log.level=info
- --log.format=logfmt
{{ include "global-relay.externalLabels" . }}
- --web.external-prefix=
{{- end }}
