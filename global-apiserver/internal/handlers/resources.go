package handlers

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sort"

	"github.com/Gentleelephant/global-support/global-apiserver/internal/response"
)

type namespaceMeta struct {
	Fleet     string
	Workspace string
	Namespace string
	Cluster   string
}

func (h *Handlers) loadNamespaceMeta(ctx context.Context, selector map[string][]string) (map[string]namespaceMeta, error) {
	expr := fmt.Sprintf("global_namespace_info%s", matchers(selector))
	samples, err := h.instant(ctx, expr)
	if err != nil {
		return nil, err
	}
	items := make(map[string]namespaceMeta, len(samples))
	for _, s := range samples {
		fleet := fallbackLabel(s.Metric["fleet"])
		namespace := fallbackLabel(s.Metric["namespace"])
		cluster := fallbackLabel(s.Metric["cluster"])
		key := fleet + "/" + cluster + "/" + namespace
		items[key] = namespaceMeta{
			Fleet:     fleet,
			Workspace: fallbackLabel(s.Metric["workspace"]),
			Namespace: namespace,
			Cluster:   cluster,
		}
	}
	return items, nil
}

// Namespace item and list response
type PodItem struct {
	Pod          string  `json:"pod"`
	Namespace    string  `json:"namespace"`
	Workspace    string  `json:"workspace"`
	Node         string  `json:"node"`
	Phase        string  `json:"phase"`
	RestartCount float64 `json:"restartCount"`
	Cluster      string  `json:"cluster"`
	Fleet        string  `json:"fleet"`
	UpdatedAt    int64   `json:"updatedAt"`
}

type ListPodsResponse struct {
	response.Base
	Items []PodItem `json:"items"`
	Total int       `json:"total"`
}

type DeploymentItem struct {
	Deployment        string  `json:"deployment"`
	Namespace         string  `json:"namespace"`
	Workspace         string  `json:"workspace"`
	ReplicasDesired   float64 `json:"replicasDesired"`
	ReplicasAvailable float64 `json:"replicasAvailable"`
	ReplicasReady     float64 `json:"replicasReady"`
	Cluster           string  `json:"cluster"`
	Fleet             string  `json:"fleet"`
	UpdatedAt         int64   `json:"updatedAt"`
}

type ListDeploymentsResponse struct {
	response.Base
	Items []DeploymentItem `json:"items"`
	Total int              `json:"total"`
}

type StatefulSetItem struct {
	StatefulSet     string  `json:"statefulset"`
	Namespace       string  `json:"namespace"`
	Workspace       string  `json:"workspace"`
	ReplicasDesired float64 `json:"replicasDesired"`
	ReplicasReady   float64 `json:"replicasReady"`
	Cluster         string  `json:"cluster"`
	Fleet           string  `json:"fleet"`
	UpdatedAt       int64   `json:"updatedAt"`
}

type ListStatefulSetsResponse struct {
	response.Base
	Items []StatefulSetItem `json:"items"`
	Total int               `json:"total"`
}

type DaemonSetItem struct {
	DaemonSet       string  `json:"daemonset"`
	Namespace       string  `json:"namespace"`
	Workspace       string  `json:"workspace"`
	ReplicasDesired float64 `json:"replicasDesired"`
	ReplicasReady   float64 `json:"replicasReady"`
	Cluster         string  `json:"cluster"`
	Fleet           string  `json:"fleet"`
	UpdatedAt       int64   `json:"updatedAt"`
}

type ListDaemonSetsResponse struct {
	response.Base
	Items []DaemonSetItem `json:"items"`
	Total int             `json:"total"`
}

type WorkloadItem struct {
	Name      string `json:"name"`
	Kind      string `json:"kind"`
	Namespace string `json:"namespace"`
	Workspace string `json:"workspace"`
	Cluster   string `json:"cluster"`
	Fleet     string `json:"fleet"`
	UpdatedAt int64  `json:"updatedAt"`
}

type ListWorkloadsResponse struct {
	response.Base
	Items []WorkloadItem `json:"items"`
	Total int            `json:"total"`
}

func (h *Handlers) ListPods(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	base := response.OKBase()
	params := parseParams(r)
	selector := selectorFromParams(params)
	resourceSelector := dropSelector(selector, "workspace")

	nsMeta, err := h.loadNamespaceMeta(ctx, selector)
	if err != nil {
		response.JSON(w, http.StatusOK, ListPodsResponse{Base: response.ErrorBase(response.StatusAdapterFailure, err.Error()), Items: []PodItem{}})
		return
	}

	infoExpr := fmt.Sprintf("global_pod_info%s", matchers(resourceSelector))
	phaseExpr := fmt.Sprintf("global_pod_phase%s", matchers(resourceSelector))
	restartExpr := fmt.Sprintf("global_pod_restart_count%s", matchers(resourceSelector))

	infoSamples, err := h.instant(ctx, infoExpr)
	if err != nil {
		response.JSON(w, http.StatusOK, ListPodsResponse{Base: response.ErrorBase(response.StatusAdapterFailure, err.Error()), Items: []PodItem{}})
		return
	}
	phaseSamples, err := h.instant(ctx, phaseExpr)
	if err != nil {
		response.JSON(w, http.StatusOK, ListPodsResponse{Base: response.ErrorBase(response.StatusAdapterFailure, err.Error()), Items: []PodItem{}})
		return
	}
	restartSamples, err := h.instant(ctx, restartExpr)
	if err != nil {
		response.JSON(w, http.StatusOK, ListPodsResponse{Base: response.ErrorBase(response.StatusAdapterFailure, err.Error()), Items: []PodItem{}})
		return
	}

	phaseMap := make(map[string]string)
	for _, s := range phaseSamples {
		if s.Value != 1 {
			continue
		}
		key := resourceKey(s.Metric, s.Metric["pod"])
		if phase := s.Metric["phase"]; phase != "" {
			phaseMap[key] = phase
		}
	}

	restartMap := make(map[string]float64)
	for _, s := range restartSamples {
		restartMap[resourceKey(s.Metric, s.Metric["pod"])] = s.Value
	}

	items := make([]PodItem, 0)
	seen := make(map[string]struct{})
	for _, s := range infoSamples {
		key := resourceKey(s.Metric, s.Metric["pod"])
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		meta := nsMeta[namespaceClusterKey(s.Metric)]
		if !matchesWorkspaceNamespace(meta, params) {
			continue
		}
		items = append(items, PodItem{
			Pod:          fallbackLabel(s.Metric["pod"]),
			Namespace:    meta.Namespace,
			Workspace:    meta.Workspace,
			Node:         fallbackLabel(s.Metric["node"]),
			Phase:        defaultString(phaseMap[key], "Unknown"),
			RestartCount: restartMap[key],
			Cluster:      meta.Cluster,
			Fleet:        meta.Fleet,
			UpdatedAt:    base.UpdatedAt,
		})
	}
	sort.Slice(items, func(i, j int) bool {
		if items[i].Fleet != items[j].Fleet {
			return items[i].Fleet < items[j].Fleet
		}
		if items[i].Namespace != items[j].Namespace {
			return items[i].Namespace < items[j].Namespace
		}
		return items[i].Pod < items[j].Pod
	})
	if params.limit > 0 && len(items) > params.limit {
		items = items[:params.limit]
	}
	response.JSON(w, http.StatusOK, ListPodsResponse{Base: base, Items: items, Total: len(items)})
}

func (h *Handlers) ListDeployments(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	base := response.OKBase()
	params := parseParams(r)
	selector := selectorFromParams(params)
	resourceSelector := dropSelector(selector, "workspace")

	nsMeta, err := h.loadNamespaceMeta(ctx, selector)
	if err != nil {
		response.JSON(w, http.StatusOK, ListDeploymentsResponse{Base: response.ErrorBase(response.StatusAdapterFailure, err.Error()), Items: []DeploymentItem{}})
		return
	}

	infoSamples, err := h.instant(ctx, fmt.Sprintf("global_deployment_info%s", matchers(resourceSelector)))
	if err != nil {
		response.JSON(w, http.StatusOK, ListDeploymentsResponse{Base: response.ErrorBase(response.StatusAdapterFailure, err.Error()), Items: []DeploymentItem{}})
		return
	}
	desiredSamples, err := h.instant(ctx, fmt.Sprintf("global_deployment_replicas_desired%s", matchers(resourceSelector)))
	if err != nil {
		response.JSON(w, http.StatusOK, ListDeploymentsResponse{Base: response.ErrorBase(response.StatusAdapterFailure, err.Error()), Items: []DeploymentItem{}})
		return
	}
	availSamples, err := h.instant(ctx, fmt.Sprintf("global_deployment_replicas_available%s", matchers(resourceSelector)))
	if err != nil {
		response.JSON(w, http.StatusOK, ListDeploymentsResponse{Base: response.ErrorBase(response.StatusAdapterFailure, err.Error()), Items: []DeploymentItem{}})
		return
	}
	readySamples, err := h.instant(ctx, fmt.Sprintf("global_deployment_replicas_ready%s", matchers(resourceSelector)))
	if err != nil {
		response.JSON(w, http.StatusOK, ListDeploymentsResponse{Base: response.ErrorBase(response.StatusAdapterFailure, err.Error()), Items: []DeploymentItem{}})
		return
	}

	items := make(map[string]*DeploymentItem)
	for _, s := range infoSamples {
		key := resourceKey(s.Metric, s.Metric["deployment"])
		meta := nsMeta[namespaceClusterKey(s.Metric)]
		if !matchesWorkspaceNamespace(meta, params) {
			continue
		}
		items[key] = &DeploymentItem{
			Deployment: fallbackLabel(s.Metric["deployment"]),
			Namespace:  meta.Namespace,
			Workspace:  meta.Workspace,
			Cluster:    meta.Cluster,
			Fleet:      meta.Fleet,
			UpdatedAt:  base.UpdatedAt,
		}
	}
	for _, s := range desiredSamples {
		if item := items[resourceKey(s.Metric, s.Metric["deployment"])]; item != nil {
			item.ReplicasDesired = s.Value
		}
	}
	for _, s := range availSamples {
		if item := items[resourceKey(s.Metric, s.Metric["deployment"])]; item != nil {
			item.ReplicasAvailable = s.Value
		}
	}
	for _, s := range readySamples {
		if item := items[resourceKey(s.Metric, s.Metric["deployment"])]; item != nil {
			item.ReplicasReady = s.Value
		}
	}
	result := deploymentItems(items)
	response.JSON(w, http.StatusOK, ListDeploymentsResponse{Base: base, Items: result, Total: len(result)})
}

func (h *Handlers) ListStatefulSets(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	base := response.OKBase()
	params := parseParams(r)
	selector := selectorFromParams(params)
	resourceSelector := dropSelector(selector, "workspace")

	nsMeta, err := h.loadNamespaceMeta(ctx, selector)
	if err != nil {
		response.JSON(w, http.StatusOK, ListStatefulSetsResponse{Base: response.ErrorBase(response.StatusAdapterFailure, err.Error()), Items: []StatefulSetItem{}})
		return
	}

	infoSamples, err := h.instant(ctx, fmt.Sprintf("global_statefulset_info%s", matchers(resourceSelector)))
	if err != nil {
		response.JSON(w, http.StatusOK, ListStatefulSetsResponse{Base: response.ErrorBase(response.StatusAdapterFailure, err.Error()), Items: []StatefulSetItem{}})
		return
	}
	desiredSamples, err := h.instant(ctx, fmt.Sprintf("global_statefulset_replicas_desired%s", matchers(resourceSelector)))
	if err != nil {
		response.JSON(w, http.StatusOK, ListStatefulSetsResponse{Base: response.ErrorBase(response.StatusAdapterFailure, err.Error()), Items: []StatefulSetItem{}})
		return
	}
	readySamples, err := h.instant(ctx, fmt.Sprintf("global_statefulset_replicas_ready%s", matchers(resourceSelector)))
	if err != nil {
		response.JSON(w, http.StatusOK, ListStatefulSetsResponse{Base: response.ErrorBase(response.StatusAdapterFailure, err.Error()), Items: []StatefulSetItem{}})
		return
	}

	items := make(map[string]*StatefulSetItem)
	for _, s := range infoSamples {
		key := resourceKey(s.Metric, s.Metric["statefulset"])
		meta := nsMeta[namespaceClusterKey(s.Metric)]
		if !matchesWorkspaceNamespace(meta, params) {
			continue
		}
		items[key] = &StatefulSetItem{
			StatefulSet: fallbackLabel(s.Metric["statefulset"]),
			Namespace:   meta.Namespace,
			Workspace:   meta.Workspace,
			Cluster:     meta.Cluster,
			Fleet:       meta.Fleet,
			UpdatedAt:   base.UpdatedAt,
		}
	}
	for _, s := range desiredSamples {
		if item := items[resourceKey(s.Metric, s.Metric["statefulset"])]; item != nil {
			item.ReplicasDesired = s.Value
		}
	}
	for _, s := range readySamples {
		if item := items[resourceKey(s.Metric, s.Metric["statefulset"])]; item != nil {
			item.ReplicasReady = s.Value
		}
	}
	result := statefulSetItems(items)
	response.JSON(w, http.StatusOK, ListStatefulSetsResponse{Base: base, Items: result, Total: len(result)})
}

func (h *Handlers) ListDaemonSets(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	base := response.OKBase()
	params := parseParams(r)
	selector := selectorFromParams(params)
	resourceSelector := dropSelector(selector, "workspace")

	nsMeta, err := h.loadNamespaceMeta(ctx, selector)
	if err != nil {
		response.JSON(w, http.StatusOK, ListDaemonSetsResponse{Base: response.ErrorBase(response.StatusAdapterFailure, err.Error()), Items: []DaemonSetItem{}})
		return
	}

	infoSamples, err := h.instant(ctx, fmt.Sprintf("global_daemonset_info%s", matchers(resourceSelector)))
	if err != nil {
		response.JSON(w, http.StatusOK, ListDaemonSetsResponse{Base: response.ErrorBase(response.StatusAdapterFailure, err.Error()), Items: []DaemonSetItem{}})
		return
	}
	desiredSamples, err := h.instant(ctx, fmt.Sprintf("global_daemonset_replicas_desired%s", matchers(resourceSelector)))
	if err != nil {
		response.JSON(w, http.StatusOK, ListDaemonSetsResponse{Base: response.ErrorBase(response.StatusAdapterFailure, err.Error()), Items: []DaemonSetItem{}})
		return
	}
	readySamples, err := h.instant(ctx, fmt.Sprintf("global_daemonset_replicas_ready%s", matchers(resourceSelector)))
	if err != nil {
		response.JSON(w, http.StatusOK, ListDaemonSetsResponse{Base: response.ErrorBase(response.StatusAdapterFailure, err.Error()), Items: []DaemonSetItem{}})
		return
	}

	items := make(map[string]*DaemonSetItem)
	for _, s := range infoSamples {
		key := resourceKey(s.Metric, s.Metric["daemonset"])
		meta := nsMeta[namespaceClusterKey(s.Metric)]
		if !matchesWorkspaceNamespace(meta, params) {
			continue
		}
		items[key] = &DaemonSetItem{
			DaemonSet: fallbackLabel(s.Metric["daemonset"]),
			Namespace: meta.Namespace,
			Workspace: meta.Workspace,
			Cluster:   meta.Cluster,
			Fleet:     meta.Fleet,
			UpdatedAt: base.UpdatedAt,
		}
	}
	for _, s := range desiredSamples {
		if item := items[resourceKey(s.Metric, s.Metric["daemonset"])]; item != nil {
			item.ReplicasDesired = s.Value
		}
	}
	for _, s := range readySamples {
		if item := items[resourceKey(s.Metric, s.Metric["daemonset"])]; item != nil {
			item.ReplicasReady = s.Value
		}
	}
	result := daemonSetItems(items)
	response.JSON(w, http.StatusOK, ListDaemonSetsResponse{Base: base, Items: result, Total: len(result)})
}

func (h *Handlers) ListWorkloads(w http.ResponseWriter, r *http.Request) {
	rec := response.OKBase()
	items := make([]WorkloadItem, 0)

	addDeployments := httptest.NewRecorder()
	h.ListDeployments(addDeployments, r)
	var deployments ListDeploymentsResponse
	_ = json.Unmarshal(addDeployments.Body.Bytes(), &deployments)
	if deployments.Status != response.StatusHealthy {
		response.JSON(w, http.StatusOK, ListWorkloadsResponse{Base: deployments.Base, Items: []WorkloadItem{}})
		return
	}
	for _, item := range deployments.Items {
		items = append(items, WorkloadItem{Name: item.Deployment, Kind: "Deployment", Namespace: item.Namespace, Workspace: item.Workspace, Cluster: item.Cluster, Fleet: item.Fleet, UpdatedAt: item.UpdatedAt})
	}

	addStatefulsets := httptest.NewRecorder()
	h.ListStatefulSets(addStatefulsets, r)
	var statefulsets ListStatefulSetsResponse
	_ = json.Unmarshal(addStatefulsets.Body.Bytes(), &statefulsets)
	if statefulsets.Status != response.StatusHealthy {
		response.JSON(w, http.StatusOK, ListWorkloadsResponse{Base: statefulsets.Base, Items: []WorkloadItem{}})
		return
	}
	for _, item := range statefulsets.Items {
		items = append(items, WorkloadItem{Name: item.StatefulSet, Kind: "StatefulSet", Namespace: item.Namespace, Workspace: item.Workspace, Cluster: item.Cluster, Fleet: item.Fleet, UpdatedAt: item.UpdatedAt})
	}

	addDaemonsets := httptest.NewRecorder()
	h.ListDaemonSets(addDaemonsets, r)
	var daemonsets ListDaemonSetsResponse
	_ = json.Unmarshal(addDaemonsets.Body.Bytes(), &daemonsets)
	if daemonsets.Status != response.StatusHealthy {
		response.JSON(w, http.StatusOK, ListWorkloadsResponse{Base: daemonsets.Base, Items: []WorkloadItem{}})
		return
	}
	for _, item := range daemonsets.Items {
		items = append(items, WorkloadItem{Name: item.DaemonSet, Kind: "DaemonSet", Namespace: item.Namespace, Workspace: item.Workspace, Cluster: item.Cluster, Fleet: item.Fleet, UpdatedAt: item.UpdatedAt})
	}

	sort.Slice(items, func(i, j int) bool {
		if items[i].Fleet != items[j].Fleet {
			return items[i].Fleet < items[j].Fleet
		}
		if items[i].Namespace != items[j].Namespace {
			return items[i].Namespace < items[j].Namespace
		}
		if items[i].Kind != items[j].Kind {
			return items[i].Kind < items[j].Kind
		}
		return items[i].Name < items[j].Name
	})
	response.JSON(w, http.StatusOK, ListWorkloadsResponse{Base: rec, Items: items, Total: len(items)})
}

func namespaceClusterKey(metric map[string]string) string {
	return fallbackLabel(metric["fleet"]) + "/" + fallbackLabel(metric["cluster"]) + "/" + fallbackLabel(metric["namespace"])
}

func resourceKey(metric map[string]string, name string) string {
	return fallbackLabel(metric["fleet"]) + "/" + fallbackLabel(metric["cluster"]) + "/" + fallbackLabel(metric["namespace"]) + "/" + fallbackLabel(name)
}

func matchesWorkspaceNamespace(meta namespaceMeta, params queryParams) bool {
	if meta.Fleet == "" {
		return false
	}
	if len(params.workspaces) > 0 && !contains(params.workspaces, meta.Workspace) {
		return false
	}
	if len(params.namespaces) > 0 && !contains(params.namespaces, meta.Namespace) {
		return false
	}
	return true
}

func contains(values []string, target string) bool {
	for _, value := range values {
		if value == target {
			return true
		}
	}
	return false
}

func defaultString(value, fallback string) string {
	if value == "" {
		return fallback
	}
	return value
}

func dropSelector(selector map[string][]string, keys ...string) map[string][]string {
	blocked := make(map[string]struct{}, len(keys))
	for _, key := range keys {
		blocked[key] = struct{}{}
	}
	out := make(map[string][]string, len(selector))
	for key, values := range selector {
		if _, ok := blocked[key]; ok {
			continue
		}
		out[key] = values
	}
	return out
}

func deploymentItems(items map[string]*DeploymentItem) []DeploymentItem {
	result := make([]DeploymentItem, 0, len(items))
	for _, item := range items {
		result = append(result, *item)
	}
	sort.Slice(result, func(i, j int) bool {
		if result[i].Fleet != result[j].Fleet {
			return result[i].Fleet < result[j].Fleet
		}
		if result[i].Namespace != result[j].Namespace {
			return result[i].Namespace < result[j].Namespace
		}
		return result[i].Deployment < result[j].Deployment
	})
	return result
}

func statefulSetItems(items map[string]*StatefulSetItem) []StatefulSetItem {
	result := make([]StatefulSetItem, 0, len(items))
	for _, item := range items {
		result = append(result, *item)
	}
	sort.Slice(result, func(i, j int) bool {
		if result[i].Fleet != result[j].Fleet {
			return result[i].Fleet < result[j].Fleet
		}
		if result[i].Namespace != result[j].Namespace {
			return result[i].Namespace < result[j].Namespace
		}
		return result[i].StatefulSet < result[j].StatefulSet
	})
	return result
}

func daemonSetItems(items map[string]*DaemonSetItem) []DaemonSetItem {
	result := make([]DaemonSetItem, 0, len(items))
	for _, item := range items {
		result = append(result, *item)
	}
	sort.Slice(result, func(i, j int) bool {
		if result[i].Fleet != result[j].Fleet {
			return result[i].Fleet < result[j].Fleet
		}
		if result[i].Namespace != result[j].Namespace {
			return result[i].Namespace < result[j].Namespace
		}
		return result[i].DaemonSet < result[j].DaemonSet
	})
	return result
}
