package handlers

import (
	"fmt"
	"net/http"
	"sort"

	"github.com/Gentleelephant/global-support/global-apiserver/internal/response"
)

// ──────────────────────────────────────────────
// Namespace item and list response
// ──────────────────────────────────────────────

// NamespaceItem describes a single namespace in the list.
type NamespaceItem struct {
	Namespace string `json:"namespace"`
	Workspace string `json:"workspace"`
	Cluster   string `json:"cluster"`
	Zone      string `json:"zone"`
	Region    string `json:"region"`
	UpdatedAt int64  `json:"updatedAt"`
}

// ListNamespacesResponse is the response for ListNamespaces.
type ListNamespacesResponse struct {
	response.Base
	Items []NamespaceItem `json:"items"`
	Total int             `json:"total"`
}

// ──────────────────────────────────────────────
// Pod item and list response
// ──────────────────────────────────────────────

// PodItem describes a single pod in the list.
type PodItem struct {
	Pod          string  `json:"pod"`
	Namespace    string  `json:"namespace"`
	Node         string  `json:"node"`
	Phase        string  `json:"phase"`
	RestartCount float64 `json:"restartCount"`
	Cluster      string  `json:"cluster"`
	Zone         string  `json:"zone"`
	Region       string  `json:"region"`
	UpdatedAt    int64   `json:"updatedAt"`
}

// ListPodsResponse is the response for ListPods.
type ListPodsResponse struct {
	response.Base
	Items []PodItem `json:"items"`
	Total int       `json:"total"`
}

// ──────────────────────────────────────────────
// Deployment item and list response
// ──────────────────────────────────────────────

// DeploymentItem describes a single deployment.
type DeploymentItem struct {
	Deployment        string  `json:"deployment"`
	Namespace         string  `json:"namespace"`
	ReplicasDesired   float64 `json:"replicasDesired"`
	ReplicasAvailable float64 `json:"replicasAvailable"`
	ReplicasReady     float64 `json:"replicasReady"`
	Cluster           string  `json:"cluster"`
	Zone              string  `json:"zone"`
	Region            string  `json:"region"`
	UpdatedAt         int64   `json:"updatedAt"`
}

// ListDeploymentsResponse is the response for ListDeployments.
type ListDeploymentsResponse struct {
	response.Base
	Items []DeploymentItem `json:"items"`
	Total int              `json:"total"`
}

// ──────────────────────────────────────────────
// StatefulSet item and list response
// ──────────────────────────────────────────────

// StatefulSetItem describes a single statefulset.
type StatefulSetItem struct {
	StatefulSet       string  `json:"statefulset"`
	Namespace         string  `json:"namespace"`
	ReplicasDesired   float64 `json:"replicasDesired"`
	ReplicasReady     float64 `json:"replicasReady"`
	Cluster           string  `json:"cluster"`
	Zone              string  `json:"zone"`
	Region            string  `json:"region"`
	UpdatedAt         int64   `json:"updatedAt"`
}

// ListStatefulSetsResponse is the response for ListStatefulSets.
type ListStatefulSetsResponse struct {
	response.Base
	Items []StatefulSetItem `json:"items"`
	Total int               `json:"total"`
}

// ──────────────────────────────────────────────
// DaemonSet item and list response
// ──────────────────────────────────────────────

// DaemonSetItem describes a single daemonset.
type DaemonSetItem struct {
	DaemonSet         string  `json:"daemonset"`
	Namespace         string  `json:"namespace"`
	ReplicasDesired   float64 `json:"replicasDesired"`
	ReplicasReady     float64 `json:"replicasReady"`
	Cluster           string  `json:"cluster"`
	Zone              string  `json:"zone"`
	Region            string  `json:"region"`
	UpdatedAt         int64   `json:"updatedAt"`
}

// ListDaemonSetsResponse is the response for ListDaemonSets.
type ListDaemonSetsResponse struct {
	response.Base
	Items []DaemonSetItem `json:"items"`
	Total int             `json:"total"`
}

// ──────────────────────────────────────────────
// ListNamespaces returns all namespaces across a
// Region, filtered by optional workspace param.
// GET /regions/{region}/namespaces
// Param: ?workspace=xxx  (optional filter)
// ──────────────────────────────────────────────
func (h *Handlers) ListNamespaces(w http.ResponseWriter, r *http.Request) {
	region := h.regionFromRequest(r)
	if !requireRegionAccess(w, r, region) {
		return
	}
	ctx := r.Context()
	base := response.OKBase()

	p := parseParams(r)
	m := map[string]string{"region": region}

	// Build the PromQL: get all namespace_info series with workspace mapping.
	// global_namespace_info has labels: region, zone, cluster, workspace, namespace
	expr := fmt.Sprintf("global_namespace_info%s", matchers(m))

	samples, err := h.instant(ctx, expr)
	if err != nil {
		response.JSON(w, http.StatusOK, ListNamespacesResponse{
			Base:  response.ErrorBase(response.StatusAdapterFailure, err.Error()),
			Items: []NamespaceItem{},
		})
		return
	}

	// Group into items. A namespace can have records from multiple clusters
	// (member clusters in a multi-cluster Region), so we de-duplicate by
	// (cluster, namespace) key.
	seen := make(map[string]bool)
	items := make([]NamespaceItem, 0)

	for _, s := range samples {
		ns := s.Metric["namespace"]
		cluster := s.Metric["cluster"]
		workspace := s.Metric["workspace"]

		// Apply optional workspace filter
		if p.workspace != "" && workspace != p.workspace {
			continue
		}

		key := cluster + "/" + ns
		if seen[key] {
			continue
		}
		seen[key] = true

		items = append(items, NamespaceItem{
			Namespace: ns,
			Workspace: workspace,
			Cluster:   cluster,
			Zone:      s.Metric["zone"],
			Region:    region,
			UpdatedAt: base.UpdatedAt,
		})
	}

	sort.Slice(items, func(i, j int) bool {
		if items[i].Workspace != items[j].Workspace {
			return items[i].Workspace < items[j].Workspace
		}
		return items[i].Namespace < items[j].Namespace
	})

	total := len(items)
	if p.limit > 0 && p.limit < total {
		items = items[:p.limit]
	}

	response.JSON(w, http.StatusOK, ListNamespacesResponse{
		Base:  base,
		Items: items,
		Total: total,
	})
}

// ──────────────────────────────────────────────
// ListPods returns all pods in a Region/namespace.
// GET /regions/{region}/namespaces/{namespace}/pods
// ──────────────────────────────────────────────
func (h *Handlers) ListPods(w http.ResponseWriter, r *http.Request) {
	region := h.regionFromRequest(r)
	if !requireRegionAccess(w, r, region) {
		return
	}
	namespace := r.PathValue("namespace")
	if namespace == "" {
		errorResponse(w, http.StatusBadRequest, response.StatusHealthy, "namespace path parameter is required")
		return
	}
	ctx := r.Context()
	base := response.OKBase()

	m := map[string]string{"region": region, "namespace": namespace}

	// Fetch pod info, phase, and restart count in parallel-ish manner
	infoExpr := fmt.Sprintf("global_pod_info%s", matchers(m))
	phaseExpr := fmt.Sprintf("global_pod_phase%s", matchers(m))
	restartExpr := fmt.Sprintf("global_pod_restart_count%s", matchers(m))

	infoSamples, _ := h.instant(ctx, infoExpr)
	phaseSamples, _ := h.instant(ctx, phaseExpr)
	restartSamples, _ := h.instant(ctx, restartExpr)

	// Build pod phase map: (cluster,namespace,pod) -> phase.
	// global_pod_phase follows kube_pod_status_phase semantics: one series per
	// possible phase with value 1 for the current phase and 0 for the others.
	// Only the active phase (value == 1) is reported; stale phases are ignored.
	phaseMap := make(map[string]string)
	for _, s := range phaseSamples {
		if s.Value != 1 {
			continue
		}
		key := s.Metric["cluster"] + "/" + s.Metric["namespace"] + "/" + s.Metric["pod"]
		if phase := s.Metric["phase"]; phase != "" {
			phaseMap[key] = phase
		}
	}

	// Build restart count map: (cluster,namespace,pod) -> count
	restartMap := make(map[string]float64)
	for _, s := range restartSamples {
		key := s.Metric["cluster"] + "/" + s.Metric["namespace"] + "/" + s.Metric["pod"]
		restartMap[key] = s.Value
	}

	// Merge
	seen := make(map[string]bool)
	items := make([]PodItem, 0)

	for _, s := range infoSamples {
		podName := s.Metric["pod"]
		cluster := s.Metric["cluster"]
		node := s.Metric["node"]

		key := cluster + "/" + namespace + "/" + podName
		if seen[key] {
			continue
		}
		seen[key] = true

		pkey := cluster + "/" + namespace + "/" + podName
		phase := phaseMap[pkey]
		if phase == "" {
			phase = "Unknown"
		}

		items = append(items, PodItem{
			Pod:          podName,
			Namespace:    namespace,
			Node:         node,
			Phase:        phase,
			RestartCount: restartMap[pkey],
			Cluster:      cluster,
			Zone:         s.Metric["zone"],
			Region:       region,
			UpdatedAt:    base.UpdatedAt,
		})
	}

	sort.Slice(items, func(i, j int) bool {
		return items[i].Pod < items[j].Pod
	})

	response.JSON(w, http.StatusOK, ListPodsResponse{
		Base:  base,
		Items: items,
		Total: len(items),
	})
}

// ──────────────────────────────────────────────
// ListDeployments returns all deployments in a
// Region/namespace.
// GET /regions/{region}/namespaces/{namespace}/deployments
// ──────────────────────────────────────────────
func (h *Handlers) ListDeployments(w http.ResponseWriter, r *http.Request) {
	region := h.regionFromRequest(r)
	if !requireRegionAccess(w, r, region) {
		return
	}
	namespace := r.PathValue("namespace")
	if namespace == "" {
		errorResponse(w, http.StatusBadRequest, response.StatusHealthy, "namespace path parameter is required")
		return
	}
	ctx := r.Context()
	base := response.OKBase()

	m := map[string]string{"region": region, "namespace": namespace}

	infoExpr := fmt.Sprintf("global_deployment_info%s", matchers(m))
	replicasDesiredExpr := fmt.Sprintf("global_deployment_replicas_desired%s", matchers(m))
	replicasAvailExpr := fmt.Sprintf("global_deployment_replicas_available%s", matchers(m))
	replicasReadyExpr := fmt.Sprintf("global_deployment_replicas_ready%s", matchers(m))

	infoSamples, _ := h.instant(ctx, infoExpr)
	desiredSamples, _ := h.instant(ctx, replicasDesiredExpr)
	availSamples, _ := h.instant(ctx, replicasAvailExpr)
	readySamples, _ := h.instant(ctx, replicasReadyExpr)

	desiredMap := make(map[string]float64)
	for _, s := range desiredSamples {
		key := s.Metric["cluster"] + "/" + s.Metric["namespace"] + "/" + s.Metric["deployment"]
		desiredMap[key] = s.Value
	}
	availMap := make(map[string]float64)
	for _, s := range availSamples {
		key := s.Metric["cluster"] + "/" + s.Metric["namespace"] + "/" + s.Metric["deployment"]
		availMap[key] = s.Value
	}
	readyMap := make(map[string]float64)
	for _, s := range readySamples {
		key := s.Metric["cluster"] + "/" + s.Metric["namespace"] + "/" + s.Metric["deployment"]
		readyMap[key] = s.Value
	}

	seen := make(map[string]bool)
	items := make([]DeploymentItem, 0)

	for _, s := range infoSamples {
		depName := s.Metric["deployment"]
		cluster := s.Metric["cluster"]
		key := cluster + "/" + namespace + "/" + depName
		if seen[key] {
			continue
		}
		seen[key] = true

		items = append(items, DeploymentItem{
			Deployment:        depName,
			Namespace:         namespace,
			ReplicasDesired:   desiredMap[key],
			ReplicasAvailable: availMap[key],
			ReplicasReady:     readyMap[key],
			Cluster:           cluster,
			Zone:              s.Metric["zone"],
			Region:            region,
			UpdatedAt:         base.UpdatedAt,
		})
	}

	sort.Slice(items, func(i, j int) bool {
		return items[i].Deployment < items[j].Deployment
	})

	response.JSON(w, http.StatusOK, ListDeploymentsResponse{
		Base:  base,
		Items: items,
		Total: len(items),
	})
}

// ──────────────────────────────────────────────
// ListStatefulSets returns all statefulsets in a
// Region/namespace.
// GET /regions/{region}/namespaces/{namespace}/statefulsets
// ──────────────────────────────────────────────
func (h *Handlers) ListStatefulSets(w http.ResponseWriter, r *http.Request) {
	region := h.regionFromRequest(r)
	if !requireRegionAccess(w, r, region) {
		return
	}
	namespace := r.PathValue("namespace")
	if namespace == "" {
		errorResponse(w, http.StatusBadRequest, response.StatusHealthy, "namespace path parameter is required")
		return
	}
	ctx := r.Context()
	base := response.OKBase()

	m := map[string]string{"region": region, "namespace": namespace}

	infoExpr := fmt.Sprintf("global_statefulset_info%s", matchers(m))
	desiredExpr := fmt.Sprintf("global_statefulset_replicas_desired%s", matchers(m))
	readyExpr := fmt.Sprintf("global_statefulset_replicas_ready%s", matchers(m))

	infoSamples, _ := h.instant(ctx, infoExpr)
	desiredSamples, _ := h.instant(ctx, desiredExpr)
	readySamples, _ := h.instant(ctx, readyExpr)

	desiredMap := make(map[string]float64)
	for _, s := range desiredSamples {
		key := s.Metric["cluster"] + "/" + s.Metric["namespace"] + "/" + s.Metric["statefulset"]
		desiredMap[key] = s.Value
	}
	readyMap := make(map[string]float64)
	for _, s := range readySamples {
		key := s.Metric["cluster"] + "/" + s.Metric["namespace"] + "/" + s.Metric["statefulset"]
		readyMap[key] = s.Value
	}

	seen := make(map[string]bool)
	items := make([]StatefulSetItem, 0)

	for _, s := range infoSamples {
		ssName := s.Metric["statefulset"]
		cluster := s.Metric["cluster"]
		key := cluster + "/" + namespace + "/" + ssName
		if seen[key] {
			continue
		}
		seen[key] = true

		items = append(items, StatefulSetItem{
			StatefulSet:     ssName,
			Namespace:       namespace,
			ReplicasDesired: desiredMap[key],
			ReplicasReady:   readyMap[key],
			Cluster:         cluster,
			Zone:            s.Metric["zone"],
			Region:          region,
			UpdatedAt:       base.UpdatedAt,
		})
	}

	sort.Slice(items, func(i, j int) bool {
		return items[i].StatefulSet < items[j].StatefulSet
	})

	response.JSON(w, http.StatusOK, ListStatefulSetsResponse{
		Base:  base,
		Items: items,
		Total: len(items),
	})
}

// ──────────────────────────────────────────────
// ListDaemonSets returns all daemonsets in a
// Region/namespace.
// GET /regions/{region}/namespaces/{namespace}/daemonsets
// ──────────────────────────────────────────────
func (h *Handlers) ListDaemonSets(w http.ResponseWriter, r *http.Request) {
	region := h.regionFromRequest(r)
	if !requireRegionAccess(w, r, region) {
		return
	}
	namespace := r.PathValue("namespace")
	if namespace == "" {
		errorResponse(w, http.StatusBadRequest, response.StatusHealthy, "namespace path parameter is required")
		return
	}
	ctx := r.Context()
	base := response.OKBase()

	m := map[string]string{"region": region, "namespace": namespace}

	infoExpr := fmt.Sprintf("global_daemonset_info%s", matchers(m))
	desiredExpr := fmt.Sprintf("global_daemonset_replicas_desired%s", matchers(m))
	readyExpr := fmt.Sprintf("global_daemonset_replicas_ready%s", matchers(m))

	infoSamples, _ := h.instant(ctx, infoExpr)
	desiredSamples, _ := h.instant(ctx, desiredExpr)
	readySamples, _ := h.instant(ctx, readyExpr)

	desiredMap := make(map[string]float64)
	for _, s := range desiredSamples {
		key := s.Metric["cluster"] + "/" + s.Metric["namespace"] + "/" + s.Metric["daemonset"]
		desiredMap[key] = s.Value
	}
	readyMap := make(map[string]float64)
	for _, s := range readySamples {
		key := s.Metric["cluster"] + "/" + s.Metric["namespace"] + "/" + s.Metric["daemonset"]
		readyMap[key] = s.Value
	}

	seen := make(map[string]bool)
	items := make([]DaemonSetItem, 0)

	for _, s := range infoSamples {
		dsName := s.Metric["daemonset"]
		cluster := s.Metric["cluster"]
		key := cluster + "/" + namespace + "/" + dsName
		if seen[key] {
			continue
		}
		seen[key] = true

		items = append(items, DaemonSetItem{
			DaemonSet:       dsName,
			Namespace:       namespace,
			ReplicasDesired: desiredMap[key],
			ReplicasReady:   readyMap[key],
			Cluster:         cluster,
			Zone:            s.Metric["zone"],
			Region:          region,
			UpdatedAt:       base.UpdatedAt,
		})
	}

	sort.Slice(items, func(i, j int) bool {
		return items[i].DaemonSet < items[j].DaemonSet
	})

	response.JSON(w, http.StatusOK, ListDaemonSetsResponse{
		Base:  base,
		Items: items,
		Total: len(items),
	})
}

// ──────────────────────────────────────────────
// ListWorkloads returns all workload types in a
// Region/namespace as a combined list.
// GET /regions/{region}/namespaces/{namespace}/workloads
// ──────────────────────────────────────────────

// WorkloadItem is a generic workload entry.
type WorkloadItem struct {
	Name       string `json:"name"`
	Kind       string `json:"kind"`
	Namespace  string `json:"namespace"`
	Cluster    string `json:"cluster"`
	Zone       string `json:"zone"`
	Region     string `json:"region"`
	UpdatedAt  int64  `json:"updatedAt"`
}

// ListWorkloadsResponse is the response for ListWorkloads.
type ListWorkloadsResponse struct {
	response.Base
	Items []WorkloadItem `json:"items"`
	Total int            `json:"total"`
}

func (h *Handlers) ListWorkloads(w http.ResponseWriter, r *http.Request) {
	region := h.regionFromRequest(r)
	if !requireRegionAccess(w, r, region) {
		return
	}
	namespace := r.PathValue("namespace")
	ctx := r.Context()
	base := response.OKBase()

	m := map[string]string{"region": region}
	if namespace != "" {
		m["namespace"] = namespace
	}

	items := make([]WorkloadItem, 0)
	seen := make(map[string]bool)

	addIfNew := func(name, kind, ns, cluster, zone string) {
		if name == "" {
			return
		}
		key := kind + "/" + cluster + "/" + ns + "/" + name
		if seen[key] {
			return
		}
		seen[key] = true
		items = append(items, WorkloadItem{
			Name:      name,
			Kind:      kind,
			Namespace: ns,
			Cluster:   cluster,
			Zone:      zone,
			Region:    region,
			UpdatedAt: base.UpdatedAt,
		})
	}

	// Deployments
	dExpr := fmt.Sprintf("global_deployment_info%s", matchers(m))
	if dSamples, err := h.instant(ctx, dExpr); err == nil {
		for _, s := range dSamples {
			addIfNew(s.Metric["deployment"], "Deployment", s.Metric["namespace"], s.Metric["cluster"], s.Metric["zone"])
		}
	}

	// StatefulSets
	ssExpr := fmt.Sprintf("global_statefulset_info%s", matchers(m))
	if ssSamples, err := h.instant(ctx, ssExpr); err == nil {
		for _, s := range ssSamples {
			addIfNew(s.Metric["statefulset"], "StatefulSet", s.Metric["namespace"], s.Metric["cluster"], s.Metric["zone"])
		}
	}

	// DaemonSets
	dsExpr := fmt.Sprintf("global_daemonset_info%s", matchers(m))
	if dsSamples, err := h.instant(ctx, dsExpr); err == nil {
		for _, s := range dsSamples {
			addIfNew(s.Metric["daemonset"], "DaemonSet", s.Metric["namespace"], s.Metric["cluster"], s.Metric["zone"])
		}
	}

	sort.Slice(items, func(i, j int) bool {
		if items[i].Kind != items[j].Kind {
			return items[i].Kind < items[j].Kind
		}
		return items[i].Name < items[j].Name
	})

	response.JSON(w, http.StatusOK, ListWorkloadsResponse{
		Base:  base,
		Items: items,
		Total: len(items),
	})
}

// WorkloadUsageResponse gives per-workload resource usage.
type WorkloadUsageResponse struct {
	response.Base
	WorkloadName    string `json:"workloadName"`
	WorkloadKind    string `json:"workloadKind"`
	Namespace       string `json:"namespace"`
	Cluster         string `json:"cluster"`
	Region          string `json:"region"`
	CPUUsedCores    float64 `json:"cpuUsedCores"`
	MemoryUsedBytes float64 `json:"memoryUsedBytes"`
	UpdatedAt       int64   `json:"updatedAt"`
}

// WorkloadUsage returns resource usage for a specific workload.
func (h *Handlers) WorkloadUsage(w http.ResponseWriter, r *http.Request) {
	errorResponse(w, http.StatusNotImplemented, response.StatusHealthy, "WorkloadUsage not yet implemented")
}
