package apidoc

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

const (
	apiPrefix          = "/kapis/global-monitoring/v1alpha1"
	defaultDocFile     = "docs/openapi.json"
	defaultPostmanFile = "docs/postman/global-apiserver.postman_collection.json"
)

type OpenAPI struct {
	OpenAPI    string                `json:"openapi"`
	Info       Info                  `json:"info"`
	Servers    []Server              `json:"servers,omitempty"`
	Tags       []Tag                 `json:"tags,omitempty"`
	Paths      map[string]PathItem   `json:"paths"`
	Components Components            `json:"components,omitempty"`
}

type Info struct {
	Title          string `json:"title"`
	Description    string `json:"description,omitempty"`
	Version        string `json:"version"`
}

type Server struct {
	URL         string `json:"url"`
	Description string `json:"description,omitempty"`
}

type Tag struct {
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
}

type Components struct {
	Schemas map[string]any `json:"schemas,omitempty"`
}

type PathItem struct {
	Get *Operation `json:"get,omitempty"`
}

type Operation struct {
	Tags        []string              `json:"tags,omitempty"`
	Summary     string                `json:"summary"`
	Description string                `json:"description,omitempty"`
	OperationID string                `json:"operationId,omitempty"`
	Parameters  []Parameter           `json:"parameters,omitempty"`
	Responses   map[string]APIResponse `json:"responses"`
}

type Parameter struct {
	Name        string `json:"name"`
	In          string `json:"in"`
	Required    bool   `json:"required,omitempty"`
	Description string `json:"description,omitempty"`
	Schema      any    `json:"schema,omitempty"`
	Example     any    `json:"example,omitempty"`
}

type APIResponse struct {
	Description string               `json:"description"`
	Content     map[string]MediaType `json:"content,omitempty"`
}

type MediaType struct {
	Schema  any `json:"schema,omitempty"`
	Example any `json:"example,omitempty"`
}

type routeDoc struct {
	Path           string
	Tag            string
	Summary        string
	Description    string
	OperationID    string
	Parameters     []Parameter
	ResponseSchema string
	ResponseDesc   string
	ResponseExample any
	TextResponse   string
}

type postmanCollection struct {
	Info     postmanInfo      `json:"info"`
	Item     []postmanFolder  `json:"item"`
	Variable []postmanVariable `json:"variable"`
}

type postmanInfo struct {
	Name   string `json:"name"`
	Schema string `json:"schema"`
}

type postmanFolder struct {
	Name string        `json:"name"`
	Item []postmanItem `json:"item"`
}

type postmanItem struct {
	Name    string         `json:"name"`
	Request postmanRequest `json:"request"`
	Event   []postmanEvent `json:"event,omitempty"`
}

type postmanRequest struct {
	Method string           `json:"method"`
	Header []postmanHeader  `json:"header,omitempty"`
	URL    postmanURL       `json:"url"`
}

type postmanHeader struct {
	Key   string `json:"key"`
	Value string `json:"value"`
	Type  string `json:"type,omitempty"`
}

type postmanURL struct {
	Raw   string            `json:"raw"`
	Host  []string          `json:"host"`
	Path  []string          `json:"path"`
	Query []postmanQueryArg `json:"query,omitempty"`
}

type postmanQueryArg struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

type postmanEvent struct {
	Listen string       `json:"listen"`
	Script postmanScript `json:"script"`
}

type postmanScript struct {
	Type string   `json:"type"`
	Exec []string `json:"exec"`
}

func BuildOpenAPI() OpenAPI {
	paths := make(map[string]PathItem)
	for _, route := range routeDocs() {
		op := &Operation{
			Tags:        []string{route.Tag},
			Summary:     route.Summary,
			Description: route.Description,
			OperationID: route.OperationID,
			Parameters:  route.Parameters,
			Responses:   defaultResponses(route),
		}
		paths[route.Path] = PathItem{Get: op}
	}

	return OpenAPI{
		OpenAPI: "3.0.3",
		Info: Info{
			Title:       "KubeSphere Global Monitoring API",
			Version:     "0.1.0",
			Description: "Generated API documentation for global-apiserver. Import this OpenAPI document into Postman to create test requests. Regenerate this file after every route, parameter, or response change.",
		},
		Servers: []Server{
			{URL: "{{baseUrl}}", Description: "Replace with your NodePort, port-forward, or in-cluster service address."},
		},
		Tags: []Tag{
			{Name: "Health", Description: "Basic liveness and readiness checks."},
			{Name: "Overview", Description: "Cross-Region or Region-level summary views."},
			{Name: "Regions", Description: "Region discovery and Region-scoped summary resources."},
			{Name: "Nodes", Description: "Node list and node summary APIs."},
			{Name: "ControlPlane", Description: "etcd, apiserver, and scheduler summaries."},
			{Name: "Rankings", Description: "Top-N ranking queries for CPU and memory."},
			{Name: "Workspaces", Description: "Workspace-level summary and cluster breakdown APIs."},
			{Name: "Namespaces", Description: "Namespace usage and Region namespace listing APIs."},
			{Name: "Resources", Description: "Namespace-scoped pod and workload listing APIs."},
			{Name: "Status", Description: "Global dependency health and Region freshness status."},
		},
		Paths:      paths,
		Components: Components{Schemas: schemaComponents()},
	}
}

func BuildPostmanCollection() postmanCollection {
	grouped := make(map[string][]postmanItem)
	for _, route := range routeDocs() {
		grouped[route.Tag] = append(grouped[route.Tag], postmanItem{
			Name:    route.Summary,
			Request: postmanRequestForRoute(route),
			Event: []postmanEvent{
				{
					Listen: "test",
					Script: postmanScript{
						Type: "text/javascript",
						Exec: postmanTests(route),
					},
				},
			},
		})
	}

	tags := make([]string, 0, len(grouped))
	for tag := range grouped {
		tags = append(tags, tag)
	}
	sort.Strings(tags)

	folders := make([]postmanFolder, 0, len(tags))
	for _, tag := range tags {
		items := grouped[tag]
		sort.Slice(items, func(i, j int) bool {
			return items[i].Name < items[j].Name
		})
		folders = append(folders, postmanFolder{Name: tag, Item: items})
	}

	return postmanCollection{
		Info: postmanInfo{
			Name:   "global-apiserver",
			Schema: "https://schema.getpostman.com/json/collection/v2.1.0/collection.json",
		},
		Item: folders,
		Variable: []postmanVariable{
			{Key: "baseUrl", Value: "http://127.0.0.1:18080", Type: "string"},
			{Key: "region", Value: "region-28", Type: "string"},
			{Key: "cluster", Value: "host", Type: "string"},
			{Key: "node", Value: "i-bthds8e2", Type: "string"},
			{Key: "workspace", Value: "system-workspace", Type: "string"},
			{Key: "namespace", Value: "kube-system", Type: "string"},
			{Key: "zone", Value: "host", Type: "string"},
			{Key: "limit", Value: "5", Type: "string"},
			{Key: "timeRange", Value: "1h", Type: "string"},
			{Key: "step", Value: "5m", Type: "string"},
			{Key: "globalUser", Value: "postman", Type: "string"},
			{Key: "visibleRegions", Value: "region-28,region-31", Type: "string"},
			{Key: "visibleWorkspaces", Value: "system-workspace", Type: "string"},
			{Key: "visibleNamespaces", Value: "system-workspace:default,extension-whizard-telemetry,kube-node-lease,kube-public,kube-system,kubekey-system,kubesphere-controls-system,kubesphere-logging-system,kubesphere-monitoring-system,kubesphere-system", Type: "string"},
		},
	}
}

type postmanVariable struct {
	Key   string `json:"key"`
	Value string `json:"value"`
	Type  string `json:"type,omitempty"`
}

func RenderOpenAPIJSON() ([]byte, error) {
	return json.MarshalIndent(BuildOpenAPI(), "", "  ")
}

func RenderPostmanCollectionJSON() ([]byte, error) {
	return json.MarshalIndent(BuildPostmanCollection(), "", "  ")
}

func WriteArtifacts(root string) error {
	openapiBytes, err := RenderOpenAPIJSON()
	if err != nil {
		return err
	}
	postmanBytes, err := RenderPostmanCollectionJSON()
	if err != nil {
		return err
	}

	openapiPath := filepath.Join(root, defaultDocFile)
	postmanPath := filepath.Join(root, defaultPostmanFile)

	if err := os.MkdirAll(filepath.Dir(openapiPath), 0o755); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(postmanPath), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(openapiPath, append(openapiBytes, '\n'), 0o644); err != nil {
		return err
	}
	if err := os.WriteFile(postmanPath, append(postmanBytes, '\n'), 0o644); err != nil {
		return err
	}
	return nil
}

func routeDocs() []routeDoc {
	authHeaders := commonAuthHeaders()
	return []routeDoc{
		{
			Path: apiPrefix + "/healthz", Tag: "Health", Summary: "Healthz", OperationID: "healthz",
			Description: "Liveness probe. Returns plain text `ok` when the process is running.",
			TextResponse: "ok",
		},
		{
			Path: apiPrefix + "/readyz", Tag: "Health", Summary: "Readyz", OperationID: "readyz",
			Description: "Readiness probe. Verifies that Global Prometheus is reachable by querying `prometheus_build_info`.",
			TextResponse: "ok",
		},
		{
			Path: apiPrefix + "/overview", Tag: "Overview", Summary: "Global Overview", OperationID: "globalOverview",
			Description: "Aggregated overview across all visible Regions. Requires at least one visible Region in the forwarded auth headers.",
			Parameters: authHeaders,
			ResponseSchema: "RegionOverviewResponse",
			ResponseDesc: "Cross-Region overview payload.",
			ResponseExample: regionOverviewExample("all-regions"),
		},
		{
			Path: apiPrefix + "/regions", Tag: "Regions", Summary: "List Regions", OperationID: "listRegions",
			Description: "Lists Regions visible to the current caller. Region discovery comes from metrics already stored in Global Prometheus.",
			Parameters: authHeaders,
			ResponseSchema: "ListRegionsResponse",
			ResponseDesc: "Visible Region list with freshness information.",
			ResponseExample: listRegionsExample(),
		},
		{
			Path: apiPrefix + "/regions/{region}/overview", Tag: "Overview", Summary: "Region Overview", OperationID: "regionOverview",
			Description: "Returns one Region overview. The `region` path value must also be included in the caller's `X-Global-Regions` visibility scope.",
			Parameters: append(authHeaders, pathParam("region", "Region name, for example `region-28`.", "region-28")),
			ResponseSchema: "RegionOverviewResponse",
			ResponseDesc: "Region overview payload.",
			ResponseExample: regionOverviewExample("region-28"),
		},
		{
			Path: apiPrefix + "/regions/{region}/zones", Tag: "Regions", Summary: "List Zones", OperationID: "listZones",
			Description: "Lists per-zone resource summaries inside one Region.",
			Parameters: append(authHeaders, pathParam("region", "Region name.", "region-28")),
			ResponseSchema: "ListZonesResponse",
			ResponseDesc: "Zone summary list.",
			ResponseExample: listZonesExample(),
		},
		{
			Path: apiPrefix + "/regions/{region}/clusters", Tag: "Regions", Summary: "List Clusters", OperationID: "listClusters",
			Description: "Lists per-cluster resource summaries inside one Region.",
			Parameters: append(authHeaders, pathParam("region", "Region name.", "region-28")),
			ResponseSchema: "ListClustersResponse",
			ResponseDesc: "Cluster summary list.",
			ResponseExample: listClustersExample(),
		},
		{
			Path: apiPrefix + "/regions/{region}/clusters/{cluster}/nodes", Tag: "Nodes", Summary: "List Cluster Nodes", OperationID: "listClusterNodes",
			Description: "Lists node summaries for a specific cluster inside a Region.",
			Parameters: append(authHeaders,
				pathParam("region", "Region name.", "region-28"),
				pathParam("cluster", "Cluster name. In the current test environment this is usually `host`.", "host"),
			),
			ResponseSchema: "ListClusterNodesResponse",
			ResponseDesc: "Cluster node summary list.",
			ResponseExample: listClusterNodesExample(),
		},
		{
			Path: apiPrefix + "/regions/{region}/nodes/{node}", Tag: "Nodes", Summary: "Node Summary", OperationID: "nodeSummary",
			Description: "Returns one node summary. Provide the optional `cluster` query parameter when the same node name could exist in multiple clusters.",
			Parameters: append(authHeaders,
				pathParam("region", "Region name.", "region-28"),
				pathParam("node", "Node name, for example `i-bthds8e2`.", "i-bthds8e2"),
				queryParam("cluster", false, "Optional cluster filter. Strongly recommended in multi-cluster Regions.", "string", "host"),
			),
			ResponseSchema: "NodeSummaryResponse",
			ResponseDesc: "Single node summary.",
			ResponseExample: nodeSummaryExample(),
		},
		{
			Path: apiPrefix + "/regions/{region}/control-plane", Tag: "ControlPlane", Summary: "Control Plane Overview", OperationID: "controlPlaneOverview",
			Description: "Returns etcd, kube-apiserver, and scheduler summary metrics. Optional `zone` and `cluster` query parameters further narrow the selection.",
			Parameters: append(authHeaders,
				pathParam("region", "Region name.", "region-28"),
				queryParam("zone", false, "Optional zone filter.", "string", "host"),
				queryParam("cluster", false, "Optional cluster filter.", "string", "host"),
			),
			ResponseSchema: "ControlPlaneResponse",
			ResponseDesc: "Control plane summary payload.",
			ResponseExample: controlPlaneExample(),
		},
		{
			Path: apiPrefix + "/rankings", Tag: "Rankings", Summary: "Rankings", OperationID: "rankings",
			Description: "Top-N ranking query. Supported `scope` values are `cluster`, `workspace`, and `namespace`. Supported `metric` values are `cpu` and `memory`.",
			Parameters: append(authHeaders,
				queryParam("scope", true, "Ranking scope: `cluster`, `workspace`, or `namespace`.", "string", "cluster"),
				queryParam("metric", true, "Ranking metric: `cpu` or `memory`.", "string", "cpu"),
				queryParam("region", false, "Optional Region filter. Required for namespace-only views when you want a single Region.", "string", "region-28"),
				queryParam("limit", false, "Maximum number of items to return. Defaults to 10.", "integer", 5),
			),
			ResponseSchema: "RankingsResponse",
			ResponseDesc: "Top-N ranking results.",
			ResponseExample: rankingsExample(),
		},
		{
			Path: apiPrefix + "/workspaces/{workspace}/usage", Tag: "Workspaces", Summary: "Workspace Usage", OperationID: "workspaceUsage",
			Description: "Workspace aggregated usage summary. Optional `region` narrows the workspace view to a single Region.",
			Parameters: append(authHeaders,
				pathParam("workspace", "Workspace name.", "system-workspace"),
				queryParam("region", false, "Optional Region filter.", "string", "region-28"),
			),
			ResponseSchema: "WorkspaceUsageResponse",
			ResponseDesc: "Workspace usage summary.",
			ResponseExample: workspaceUsageExample(),
		},
		{
			Path: apiPrefix + "/workspaces/{workspace}/clusters", Tag: "Workspaces", Summary: "Workspace Cluster Usage", OperationID: "workspaceClusterUsage",
			Description: "Workspace usage broken down by Region and cluster. This is the recommended API for workspace-level cluster comparison pages.",
			Parameters: append(authHeaders,
				pathParam("workspace", "Workspace name.", "system-workspace"),
				queryParam("region", false, "Optional Region filter.", "string", "region-28"),
			),
			ResponseSchema: "WorkspaceClusterUsageResponse",
			ResponseDesc: "Per-cluster workspace usage breakdown.",
			ResponseExample: workspaceClusterUsageExample(),
		},
		{
			Path: apiPrefix + "/namespaces/{namespace}/usage", Tag: "Namespaces", Summary: "Namespace Usage", OperationID: "namespaceUsage",
			Description: "Namespace aggregated usage summary. Both `workspace` and `region` query parameters are required because the same namespace name may appear in multiple workspaces or Regions.",
			Parameters: append(authHeaders,
				pathParam("namespace", "Namespace name.", "kube-system"),
				queryParam("workspace", true, "Workspace that owns the namespace.", "string", "system-workspace"),
				queryParam("region", true, "Region that contains the namespace.", "string", "region-28"),
			),
			ResponseSchema: "NamespaceUsageResponse",
			ResponseDesc: "Namespace usage summary.",
			ResponseExample: namespaceUsageExample(),
		},
		{
			Path: apiPrefix + "/regions/{region}/namespaces", Tag: "Namespaces", Summary: "List Namespaces", OperationID: "listNamespaces",
			Description: "Lists namespaces discovered from `global_namespace_info`. Optional `workspace` filters the result. Optional `limit` trims the response for UI previews.",
			Parameters: append(authHeaders,
				pathParam("region", "Region name.", "region-28"),
				queryParam("workspace", false, "Optional workspace filter.", "string", "system-workspace"),
				queryParam("limit", false, "Maximum items to return. Defaults to 10.", "integer", 20),
			),
			ResponseSchema: "ListNamespacesResponse",
			ResponseDesc: "Namespace list.",
			ResponseExample: listNamespacesExample(),
		},
		{
			Path: apiPrefix + "/regions/{region}/namespaces/{namespace}/pods", Tag: "Resources", Summary: "List Pods", OperationID: "listPods",
			Description: "Lists pods for one namespace inside one Region. The current implementation derives phase from `global_pod_phase` and restart count from `global_pod_restart_count`.",
			Parameters: append(authHeaders,
				pathParam("region", "Region name.", "region-28"),
				pathParam("namespace", "Namespace name.", "kube-system"),
			),
			ResponseSchema: "ListPodsResponse",
			ResponseDesc: "Pod list.",
			ResponseExample: listPodsExample(),
		},
		{
			Path: apiPrefix + "/regions/{region}/namespaces/{namespace}/deployments", Tag: "Resources", Summary: "List Deployments", OperationID: "listDeployments",
			Description: "Lists deployments and their replica counts for a namespace.",
			Parameters: append(authHeaders,
				pathParam("region", "Region name.", "region-28"),
				pathParam("namespace", "Namespace name.", "kube-system"),
			),
			ResponseSchema: "ListDeploymentsResponse",
			ResponseDesc: "Deployment list.",
			ResponseExample: listDeploymentsExample(),
		},
		{
			Path: apiPrefix + "/regions/{region}/namespaces/{namespace}/statefulsets", Tag: "Resources", Summary: "List StatefulSets", OperationID: "listStatefulSets",
			Description: "Lists StatefulSets and their desired/ready replica counts for a namespace.",
			Parameters: append(authHeaders,
				pathParam("region", "Region name.", "region-28"),
				pathParam("namespace", "Namespace name.", "kubesphere-monitoring-system"),
			),
			ResponseSchema: "ListStatefulSetsResponse",
			ResponseDesc: "StatefulSet list.",
			ResponseExample: listStatefulSetsExample(),
		},
		{
			Path: apiPrefix + "/regions/{region}/namespaces/{namespace}/daemonsets", Tag: "Resources", Summary: "List DaemonSets", OperationID: "listDaemonSets",
			Description: "Lists DaemonSets and their desired/ready replica counts for a namespace.",
			Parameters: append(authHeaders,
				pathParam("region", "Region name.", "region-28"),
				pathParam("namespace", "Namespace name.", "kube-system"),
			),
			ResponseSchema: "ListDaemonSetsResponse",
			ResponseDesc: "DaemonSet list.",
			ResponseExample: listDaemonSetsExample(),
		},
		{
			Path: apiPrefix + "/regions/{region}/namespaces/{namespace}/workloads", Tag: "Resources", Summary: "List Workloads", OperationID: "listWorkloads",
			Description: "Lists deployments, StatefulSets, and DaemonSets as a combined workload view.",
			Parameters: append(authHeaders,
				pathParam("region", "Region name.", "region-28"),
				pathParam("namespace", "Namespace name.", "kube-system"),
			),
			ResponseSchema: "ListWorkloadsResponse",
			ResponseDesc: "Combined workload list.",
			ResponseExample: listWorkloadsExample(),
		},
		{
			Path: apiPrefix + "/status", Tag: "Status", Summary: "Monitoring Status", OperationID: "monitoringStatus",
			Description: "Global dependency status. Returns whether Global Prometheus is reachable and a Region-by-Region freshness summary for all visible Regions.",
			Parameters: authHeaders,
			ResponseSchema: "MonitoringStatusResponse",
			ResponseDesc: "Global monitoring dependency status.",
			ResponseExample: monitoringStatusExample(),
		},
	}
}

func commonAuthHeaders() []Parameter {
	return []Parameter{
		headerParam("X-Global-User", false, "Resolved caller identity. Required in `authMode=header`. For local testing through Postman, set this to any non-empty username.", "postman"),
		headerParam("X-Global-Regions", false, "Comma-separated list of visible Regions. If empty, most data endpoints return `403 no visible regions`.", "region-28,region-31"),
		headerParam("X-Global-Workspaces", false, "Comma-separated list of visible workspaces.", "system-workspace"),
		headerParam("X-Global-Namespaces", false, "Namespace visibility map in the format `workspace:ns1,ns2;workspace2:ns3`. If a workspace key exists with no namespace list, all namespaces in that workspace are visible.", "system-workspace:kube-system,kubesphere-system"),
	}
}

func defaultResponses(route routeDoc) map[string]APIResponse {
	if route.TextResponse != "" {
		return map[string]APIResponse{
			"200": {
				Description: "Plain text success response.",
				Content: map[string]MediaType{
					"text/plain": {Example: route.TextResponse},
				},
			},
			"503": {
				Description: "Readiness failure when Prometheus is unreachable.",
				Content: map[string]MediaType{
					"text/plain": {Example: "not ready: prometheus unreachable"},
				},
			},
		}
	}

	responses := map[string]APIResponse{
		"200": jsonResponse(route.ResponseSchema, route.ResponseDesc, route.ResponseExample),
		"400": jsonResponse("Base", "Bad request. Returned when required query parameters are missing or unsupported values are used.", map[string]any{
			"status":    "healthy",
			"message":   "workspace query parameter is required",
			"updatedAt": 1782098089,
		}),
		"401": {
			Description: "Unauthorized. Returned when required auth headers are missing in `authMode=header`.",
			Content: map[string]MediaType{
				"text/plain": {Example: "unauthorized: missing required header \"X-Global-User\"\n"},
			},
		},
		"403": jsonResponse("Base", "Forbidden. Returned when the caller has no visibility into the requested Region, workspace, or namespace.", map[string]any{
			"status":    "no_permission",
			"message":   "no permission to access region region-28",
			"updatedAt": 1782098089,
		}),
	}
	return responses
}

func schemaComponents() map[string]any {
	return map[string]any{
		"Base": obj(map[string]any{
			"status":    enumString([]string{"healthy", "disconnected", "monitoring_not_enabled", "adapter_failure", "data_delayed", "no_permission"}, "healthy"),
			"message":   strSchema("Optional detail message.", "no visible regions"),
			"updatedAt": intSchema("Unix timestamp for the response payload.", 1782098089),
		}, "status"),
		"RegionItem": obj(map[string]any{
			"name":              strSchema("Region name.", "region-28"),
			"displayName":       strSchema("Display name.", "region-28"),
			"connected":         boolSchema("Whether the Region is connected.", true),
			"monitoringEnabled": boolSchema("Whether monitoring is enabled.", true),
			"adapterUp":         boolSchema("Whether the Region adapter is currently healthy.", true),
			"lastDataTimestamp": intSchema("Last successful collect timestamp.", 1782098089),
			"freshnessSeconds":  intSchema("Age of the latest successful collect result in seconds.", 45),
			"status":            strSchema("Logical Region monitoring status.", "healthy"),
		}, "name", "displayName", "connected", "monitoringEnabled", "adapterUp", "status"),
		"ListRegionsResponse": obj(map[string]any{
			"status":    strSchema("Logical response status.", "healthy"),
			"updatedAt": intSchema("Response timestamp.", 1782098089),
			"items":     arraySchema(ref("#/components/schemas/RegionItem")),
		}, "status", "items"),
		"RegionOverviewResponse": obj(map[string]any{
			"status":               strSchema("Logical response status.", "healthy"),
			"message":              strSchema("Optional detail message.", ""),
			"updatedAt":            intSchema("Response timestamp.", 1782098089),
			"cpuUsageCores":        numSchema("CPU usage in cores.", 0.4323),
			"cpuCapacityCores":     numSchema("CPU capacity in cores.", 7.6),
			"memoryUsageBytes":     numSchema("Memory usage in bytes.", 4252766208),
			"memoryCapacityBytes":  numSchema("Memory capacity in bytes.", 15400210625),
			"storageUsageBytes":    numSchema("Storage usage in bytes.", 0),
			"storageCapacityBytes": numSchema("Storage capacity in bytes.", 0),
			"nodeTotal":            numSchema("Node count.", 1),
			"nodeReadyTotal":       numSchema("Ready node count.", 1),
			"clusterTotal":         numSchema("Cluster count.", 1),
			"namespaceTotal":       numSchema("Namespace count.", 10),
			"podTotal":             numSchema("Pod count.", 52),
			"runningPodTotal":      numSchema("Running pod count.", 51),
			"deploymentTotal":      numSchema("Deployment count.", 18),
			"statefulSetTotal":     numSchema("StatefulSet count.", 4),
			"daemonSetTotal":       numSchema("DaemonSet count.", 3),
			"jobTotal":             numSchema("Job count.", 192),
			"cronJobTotal":         numSchema("CronJob count.", 3),
			"pvcTotal":             numSchema("PersistentVolumeClaim count.", 73),
			"serviceTotal":         numSchema("Service count.", 423),
			"routeTotal":           numSchema("Application route count, backed by ingress info in phase 1.", 17),
			"podPhases": map[string]any{
				"type":                 "object",
				"description":          "Current pod phase distribution.",
				"additionalProperties": map[string]any{"type": "number"},
				"example":              map[string]any{"Running": 51, "Pending": 1},
			},
		}, "status", "cpuUsageCores", "cpuCapacityCores", "memoryUsageBytes", "memoryCapacityBytes", "nodeTotal", "nodeReadyTotal", "clusterTotal", "podTotal", "runningPodTotal", "podPhases"),
		"ZoneItem": obj(map[string]any{
			"zone":                 strSchema("Zone name.", "host"),
			"cpuUsageCores":        numSchema("CPU usage.", 0.4323),
			"cpuCapacityCores":     numSchema("CPU capacity.", 7.6),
			"memoryUsageBytes":     numSchema("Memory usage.", 4252766208),
			"memoryCapacityBytes":  numSchema("Memory capacity.", 15400210625),
			"storageUsageBytes":    numSchema("Storage usage.", 0),
			"storageCapacityBytes": numSchema("Storage capacity.", 0),
			"nodeTotal":            numSchema("Node count.", 1),
			"nodeReadyTotal":       numSchema("Ready node count.", 1),
			"clusterTotal":         numSchema("Cluster count.", 1),
			"updatedAt":            intSchema("Response timestamp.", 1782098089),
		}, "zone"),
		"ListZonesResponse": listResponse("ZoneItem"),
		"ClusterItem": obj(map[string]any{
			"cluster":             strSchema("Cluster name.", "host"),
			"zone":                strSchema("Zone name.", "host"),
			"status":              strSchema("Logical cluster status.", "healthy"),
			"cpuUsageCores":       numSchema("CPU usage.", 0.4323),
			"cpuCapacityCores":    numSchema("CPU capacity.", 7.6),
			"memoryUsageBytes":    numSchema("Memory usage.", 4252766208),
			"memoryCapacityBytes": numSchema("Memory capacity.", 15400210625),
			"nodeTotal":           numSchema("Node count.", 1),
			"nodeReadyTotal":      numSchema("Ready node count.", 1),
			"podTotal":            numSchema("Pod count.", 52),
			"runningPodTotal":     numSchema("Running pod count.", 51),
			"podPhases": map[string]any{
				"type":                 "object",
				"additionalProperties": map[string]any{"type": "number"},
				"example":              map[string]any{"Running": 51, "Pending": 1},
			},
			"workloadTotal": numSchema("Workload count.", 28),
			"updatedAt":     intSchema("Response timestamp.", 1782098089),
		}, "cluster", "zone", "status"),
		"ListClustersResponse": listResponse("ClusterItem"),
		"ClusterNodeItem": obj(map[string]any{
			"node":                   strSchema("Node name.", "i-bthds8e2"),
			"zone":                   strSchema("Zone name.", "host"),
			"nodeRole":               strSchema("Node role.", "worker"),
			"ready":                  boolSchema("Node readiness.", true),
			"cpuUsageCores":          numSchema("CPU usage.", 0.4323),
			"cpuAllocatableCores":    numSchema("Allocatable CPU.", 7.6),
			"memoryUsageBytes":       numSchema("Memory usage.", 4252766208),
			"memoryAllocatableBytes": numSchema("Allocatable memory.", 15400210625),
			"podTotal":               numSchema("Pod count.", 52),
			"podCapacity":            numSchema("Pod capacity.", 110),
			"updatedAt":              intSchema("Response timestamp.", 1782098089),
		}, "node"),
		"ListClusterNodesResponse": listResponse("ClusterNodeItem"),
		"NodeSummaryResponse": obj(map[string]any{
			"status":                 strSchema("Logical response status.", "healthy"),
			"message":                strSchema("Optional detail message.", ""),
			"updatedAt":              intSchema("Response timestamp.", 1782098089),
			"node":                   strSchema("Node name.", "i-bthds8e2"),
			"cluster":                strSchema("Cluster name.", "host"),
			"zone":                   strSchema("Zone name.", "host"),
			"nodeRole":               strSchema("Node role.", "worker"),
			"ready":                  boolSchema("Node readiness.", true),
			"cpuUsageCores":          numSchema("CPU usage.", 0.4323),
			"cpuAllocatableCores":    numSchema("Allocatable CPU.", 7.6),
			"memoryUsageBytes":       numSchema("Memory usage.", 4252766208),
			"memoryAllocatableBytes": numSchema("Allocatable memory.", 15400210625),
			"podTotal":               numSchema("Pod count.", 52),
			"podCapacity":            numSchema("Pod capacity.", 110),
		}, "status", "node"),
		"ControlPlaneResponse": obj(map[string]any{
			"status": strSchema("Logical response status.", "healthy"),
			"message": strSchema("Optional detail message.", ""),
			"updatedAt": intSchema("Response timestamp.", 1782098089),
			"etcd": obj(map[string]any{
				"up":                   numSchema("Count of etcd targets up.", 1),
				"hasLeader":            numSchema("Count of etcd members that report leader presence.", 1),
				"commitLatencyP99":     numSchema("p99 etcd backend commit latency in seconds.", 0.02),
				"requestFailuresTotal": numSchema("etcd request failures.", 0),
			}, "up"),
			"apiserver": obj(map[string]any{
				"requestQPS":         numSchema("API server request QPS.", 20),
				"requestLatencyP99":  numSchema("API server request p99 latency in seconds.", 0.03),
				"requestErrorsTotal": numSchema("API server 5xx request count.", 0),
			}, "requestQPS"),
			"scheduler": obj(map[string]any{
				"scheduleAttemptsTotal": numSchema("Scheduler attempts.", 10),
				"scheduleLatencyP99":    numSchema("Scheduler p99 latency in seconds.", 0.04),
				"scheduleFailuresTotal": numSchema("Scheduler failures.", 0),
			}, "scheduleAttemptsTotal"),
		}, "status", "etcd", "apiserver", "scheduler"),
		"RankingItem": obj(map[string]any{
			"name":   strSchema("Ranked object name.", "host"),
			"region": strSchema("Region name.", "region-28"),
			"zone":   strSchema("Zone name when available.", "host"),
			"value":  numSchema("Metric value.", 0.4323),
			"unit":   strSchema("Metric unit.", "cores"),
		}, "name", "value", "unit"),
		"RankingsResponse": obj(map[string]any{
			"status":    strSchema("Logical response status.", "healthy"),
			"updatedAt": intSchema("Response timestamp.", 1782098089),
			"scope":     strSchema("Ranking scope.", "cluster"),
			"metric":    strSchema("Ranking metric.", "cpu"),
			"items":     arraySchema(ref("#/components/schemas/RankingItem")),
		}, "status", "scope", "metric", "items"),
		"WorkspaceUsageResponse": obj(map[string]any{
			"status":           strSchema("Logical response status.", "healthy"),
			"message":          strSchema("Optional detail message.", ""),
			"updatedAt":        intSchema("Response timestamp.", 1782098089),
			"workspace":        strSchema("Workspace name.", "system-workspace"),
			"cpuUsedCores":     numSchema("Used CPU in cores.", 0.4323),
			"memoryUsedBytes":  numSchema("Used memory in bytes.", 4252766208),
			"storageUsedBytes": numSchema("Used storage in bytes.", 0),
			"podTotal":         numSchema("Pod count.", 52),
			"runningPodTotal":  numSchema("Running pod count.", 51),
			"podPhases": map[string]any{
				"type":                 "object",
				"additionalProperties": map[string]any{"type": "number"},
				"example":              map[string]any{"Running": 51, "Pending": 1},
			},
			"workloadTotal":  numSchema("Workload count.", 28),
			"namespaceTotal": numSchema("Namespace count.", 10),
		}, "status", "workspace"),
		"WorkspaceClusterItem": obj(map[string]any{
			"region":           strSchema("Region name.", "region-28"),
			"zone":             strSchema("Zone name.", "host"),
			"cluster":          strSchema("Cluster name.", "host"),
			"cpuUsedCores":     numSchema("Used CPU in cores.", 0.4323),
			"memoryUsedBytes":  numSchema("Used memory in bytes.", 4252766208),
			"storageUsedBytes": numSchema("Used storage in bytes.", 0),
			"podTotal":         numSchema("Pod count.", 52),
			"runningPodTotal":  numSchema("Running pod count.", 51),
			"podPhases": map[string]any{
				"type":                 "object",
				"additionalProperties": map[string]any{"type": "number"},
				"example":              map[string]any{"Running": 51, "Pending": 1},
			},
			"workloadTotal":  numSchema("Workload count.", 28),
			"namespaceTotal": numSchema("Namespace count.", 10),
			"updatedAt":      intSchema("Response timestamp.", 1782098089),
		}, "region", "cluster"),
		"WorkspaceClusterUsageResponse": obj(map[string]any{
			"status":    strSchema("Logical response status.", "healthy"),
			"updatedAt": intSchema("Response timestamp.", 1782098089),
			"workspace": strSchema("Workspace name.", "system-workspace"),
			"items":     arraySchema(ref("#/components/schemas/WorkspaceClusterItem")),
		}, "status", "workspace", "items"),
		"NamespaceUsageResponse": obj(map[string]any{
			"status":           strSchema("Logical response status.", "healthy"),
			"updatedAt":        intSchema("Response timestamp.", 1782098089),
			"namespace":        strSchema("Namespace name.", "kube-system"),
			"workspace":        strSchema("Workspace name.", "system-workspace"),
			"region":           strSchema("Region name.", "region-28"),
			"cpuUsedCores":     numSchema("Used CPU.", 0.1),
			"memoryUsedBytes":  numSchema("Used memory.", 123456789),
			"storageUsedBytes": numSchema("Used storage.", 0),
			"podTotal":         numSchema("Pod count.", 10),
			"runningPodTotal":  numSchema("Running pod count.", 9),
			"podPhases": map[string]any{
				"type":                 "object",
				"additionalProperties": map[string]any{"type": "number"},
				"example":              map[string]any{"Running": 9, "Pending": 1},
			},
			"workloadTotal": numSchema("Workload count.", 5),
		}, "status", "namespace", "workspace", "region"),
		"NamespaceItem": obj(map[string]any{
			"namespace": strSchema("Namespace name.", "kube-system"),
			"workspace": strSchema("Workspace name.", "system-workspace"),
			"cluster":   strSchema("Cluster name.", "host"),
			"zone":      strSchema("Zone name.", "host"),
			"region":    strSchema("Region name.", "region-28"),
			"updatedAt": intSchema("Response timestamp.", 1782098089),
		}, "namespace", "workspace", "cluster", "region"),
		"ListNamespacesResponse": obj(map[string]any{
			"status":    strSchema("Logical response status.", "healthy"),
			"updatedAt": intSchema("Response timestamp.", 1782098089),
			"items":     arraySchema(ref("#/components/schemas/NamespaceItem")),
			"total":     intSchema("Total matches before limit is applied.", 10),
		}, "status", "items", "total"),
		"PodItem": obj(map[string]any{
			"pod":          strSchema("Pod name.", "kube-apiserver-i-bthds8e2"),
			"namespace":    strSchema("Namespace name.", "kube-system"),
			"node":         strSchema("Node name.", "i-bthds8e2"),
			"phase":        strSchema("Current pod phase.", "Running"),
			"restartCount": numSchema("Restart count.", 0),
			"cluster":      strSchema("Cluster name.", "host"),
			"zone":         strSchema("Zone name.", "host"),
			"region":       strSchema("Region name.", "region-28"),
			"updatedAt":    intSchema("Response timestamp.", 1782098089),
		}, "pod", "namespace", "phase"),
		"ListPodsResponse": listResponseWithTotal("PodItem"),
		"DeploymentItem": obj(map[string]any{
			"deployment":        strSchema("Deployment name.", "coredns"),
			"namespace":         strSchema("Namespace name.", "kube-system"),
			"replicasDesired":   numSchema("Desired replicas.", 2),
			"replicasAvailable": numSchema("Available replicas.", 2),
			"replicasReady":     numSchema("Ready replicas.", 2),
			"cluster":           strSchema("Cluster name.", "host"),
			"zone":              strSchema("Zone name.", "host"),
			"region":            strSchema("Region name.", "region-28"),
			"updatedAt":         intSchema("Response timestamp.", 1782098089),
		}, "deployment", "namespace"),
		"ListDeploymentsResponse": listResponseWithTotal("DeploymentItem"),
		"StatefulSetItem": obj(map[string]any{
			"statefulset":     strSchema("StatefulSet name.", "vector-aggregator"),
			"namespace":       strSchema("Namespace name.", "kubesphere-logging-system"),
			"replicasDesired": numSchema("Desired replicas.", 1),
			"replicasReady":   numSchema("Ready replicas.", 1),
			"cluster":         strSchema("Cluster name.", "host"),
			"zone":            strSchema("Zone name.", "host"),
			"region":          strSchema("Region name.", "region-28"),
			"updatedAt":       intSchema("Response timestamp.", 1782098089),
		}, "statefulset", "namespace"),
		"ListStatefulSetsResponse": listResponseWithTotal("StatefulSetItem"),
		"DaemonSetItem": obj(map[string]any{
			"daemonset":       strSchema("DaemonSet name.", "kube-proxy"),
			"namespace":       strSchema("Namespace name.", "kube-system"),
			"replicasDesired": numSchema("Desired replicas.", 1),
			"replicasReady":   numSchema("Ready replicas.", 1),
			"cluster":         strSchema("Cluster name.", "host"),
			"zone":            strSchema("Zone name.", "host"),
			"region":          strSchema("Region name.", "region-28"),
			"updatedAt":       intSchema("Response timestamp.", 1782098089),
		}, "daemonset", "namespace"),
		"ListDaemonSetsResponse": listResponseWithTotal("DaemonSetItem"),
		"WorkloadItem": obj(map[string]any{
			"name":      strSchema("Workload name.", "coredns"),
			"kind":      strSchema("Workload kind.", "Deployment"),
			"namespace": strSchema("Namespace name.", "kube-system"),
			"cluster":   strSchema("Cluster name.", "host"),
			"zone":      strSchema("Zone name.", "host"),
			"region":    strSchema("Region name.", "region-28"),
			"updatedAt": intSchema("Response timestamp.", 1782098089),
		}, "name", "kind", "namespace"),
		"ListWorkloadsResponse": listResponseWithTotal("WorkloadItem"),
		"MonitoringStatusResponse": obj(map[string]any{
			"status":                strSchema("Logical response status.", "healthy"),
			"updatedAt":             intSchema("Response timestamp.", 1782098089),
			"globalPrometheusReady": boolSchema("Whether Global Prometheus is reachable.", true),
			"regions":               arraySchema(ref("#/components/schemas/RegionItem")),
			"staleRegions":          intSchema("Number of stale Regions.", 0),
			"failingRegions":        intSchema("Number of failing Regions.", 0),
			"timestamp":             intSchema("Current timestamp.", 1782098089),
		}, "status", "globalPrometheusReady", "regions", "staleRegions", "failingRegions", "timestamp"),
	}
}

func listResponse(itemSchema string) map[string]any {
	return obj(map[string]any{
		"status":    strSchema("Logical response status.", "healthy"),
		"updatedAt": intSchema("Response timestamp.", 1782098089),
		"items":     arraySchema(ref("#/components/schemas/" + itemSchema)),
	}, "status", "items")
}

func listResponseWithTotal(itemSchema string) map[string]any {
	return obj(map[string]any{
		"status":    strSchema("Logical response status.", "healthy"),
		"updatedAt": intSchema("Response timestamp.", 1782098089),
		"items":     arraySchema(ref("#/components/schemas/" + itemSchema)),
		"total":     intSchema("Total item count.", 3),
	}, "status", "items", "total")
}

func jsonResponse(schemaRef, description string, example any) APIResponse {
	return APIResponse{
		Description: description,
		Content: map[string]MediaType{
			"application/json": {
				Schema:  ref("#/components/schemas/" + schemaRef),
				Example: example,
			},
		},
	}
}

func ref(value string) map[string]any {
	return map[string]any{"$ref": value}
}

func obj(props map[string]any, required ...string) map[string]any {
	m := map[string]any{
		"type":       "object",
		"properties": props,
	}
	if len(required) > 0 {
		m["required"] = required
	}
	return m
}

func arraySchema(item any) map[string]any {
	return map[string]any{"type": "array", "items": item}
}

func strSchema(description string, example any) map[string]any {
	return map[string]any{"type": "string", "description": description, "example": example}
}

func intSchema(description string, example any) map[string]any {
	return map[string]any{"type": "integer", "description": description, "example": example}
}

func numSchema(description string, example any) map[string]any {
	return map[string]any{"type": "number", "description": description, "example": example}
}

func boolSchema(description string, example any) map[string]any {
	return map[string]any{"type": "boolean", "description": description, "example": example}
}

func enumString(values []string, example string) map[string]any {
	enumVals := make([]any, 0, len(values))
	for _, v := range values {
		enumVals = append(enumVals, v)
	}
	return map[string]any{"type": "string", "enum": enumVals, "example": example}
}

func pathParam(name, description string, example any) Parameter {
	return Parameter{Name: name, In: "path", Required: true, Description: description, Schema: map[string]any{"type": "string"}, Example: example}
}

func queryParam(name string, required bool, description, typ string, example any) Parameter {
	return Parameter{Name: name, In: "query", Required: required, Description: description, Schema: map[string]any{"type": typ}, Example: example}
}

func headerParam(name string, required bool, description string, example any) Parameter {
	return Parameter{Name: name, In: "header", Required: required, Description: description, Schema: map[string]any{"type": "string"}, Example: example}
}

func postmanRequestForRoute(route routeDoc) postmanRequest {
	rawPath := strings.TrimPrefix(route.Path, apiPrefix)
	rawPath = replacePathVars(rawPath)
	rawURL := "{{baseUrl}}" + apiPrefix + rawPath
	queryArgs := make([]postmanQueryArg, 0)
	for _, p := range route.Parameters {
		if p.In != "query" {
			continue
		}
		queryArgs = append(queryArgs, postmanQueryArg{Key: p.Name, Value: postmanValueForParam(p)})
	}
	if len(queryArgs) > 0 {
		parts := make([]string, 0, len(queryArgs))
		for _, q := range queryArgs {
			parts = append(parts, q.Key+"="+q.Value)
		}
		rawURL += "?" + strings.Join(parts, "&")
	}

	return postmanRequest{
		Method: "GET",
		Header: []postmanHeader{
			{Key: "X-Global-User", Value: "{{globalUser}}", Type: "text"},
			{Key: "X-Global-Regions", Value: "{{visibleRegions}}", Type: "text"},
			{Key: "X-Global-Workspaces", Value: "{{visibleWorkspaces}}", Type: "text"},
			{Key: "X-Global-Namespaces", Value: "{{visibleNamespaces}}", Type: "text"},
			{Key: "Accept", Value: "application/json", Type: "text"},
		},
		URL: postmanURL{
			Raw:   rawURL,
			Host:  []string{"{{baseUrl}}"},
			Path:  splitPath(apiPrefix + rawPath),
			Query: queryArgs,
		},
	}
}

func postmanTests(route routeDoc) []string {
	lines := []string{
		"pm.test(\"Status code is 200\", function () {",
		"  pm.response.to.have.status(200);",
		"});",
	}
	if route.TextResponse == "" {
		lines = append(lines,
			"pm.test(\"Content-Type is JSON\", function () {",
			"  pm.expect(pm.response.headers.get(\"Content-Type\")).to.include(\"application/json\");",
			"});",
			"pm.test(\"Response has status field\", function () {",
			"  var body = pm.response.json();",
			"  pm.expect(body).to.have.property(\"status\");",
			"});",
		)
	}
	return lines
}

func postmanValueForParam(p Parameter) string {
	switch p.Name {
	case "region":
		return "{{region}}"
	case "cluster":
		return "{{cluster}}"
	case "node":
		return "{{node}}"
	case "workspace":
		return "{{workspace}}"
	case "namespace":
		return "{{namespace}}"
	case "zone":
		return "{{zone}}"
	case "limit":
		return "{{limit}}"
	case "time_range":
		return "{{timeRange}}"
	case "step":
		return "{{step}}"
	default:
		if s, ok := p.Example.(string); ok && s != "" {
			return s
		}
		return fmt.Sprint(p.Example)
	}
}

func replacePathVars(path string) string {
	replacer := strings.NewReplacer(
		"{region}", "{{region}}",
		"{cluster}", "{{cluster}}",
		"{node}", "{{node}}",
		"{workspace}", "{{workspace}}",
		"{namespace}", "{{namespace}}",
	)
	return replacer.Replace(path)
}

func splitPath(path string) []string {
	parts := strings.Split(strings.TrimPrefix(path, "/"), "/")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

func regionOverviewExample(region string) map[string]any {
	return map[string]any{
		"status":               "healthy",
		"updatedAt":            1782098089,
		"cpuUsageCores":        0.4323,
		"cpuCapacityCores":     7.6,
		"memoryUsageBytes":     4252766208,
		"memoryCapacityBytes":  15400210625,
		"storageUsageBytes":    0,
		"storageCapacityBytes": 0,
		"nodeTotal":            1,
		"nodeReadyTotal":       1,
		"clusterTotal":         1,
		"namespaceTotal":       10,
		"podTotal":             52,
		"runningPodTotal":      51,
		"deploymentTotal":      18,
		"statefulSetTotal":     4,
		"daemonSetTotal":       3,
		"jobTotal":             192,
		"cronJobTotal":         3,
		"pvcTotal":             73,
		"serviceTotal":         423,
		"routeTotal":           17,
		"podPhases":            map[string]any{"Running": 51, "Pending": 1},
		"region":               region,
	}
}

func listRegionsExample() map[string]any {
	return map[string]any{
		"status": "healthy",
		"items": []map[string]any{
			{
				"name":              "region-28",
				"displayName":       "region-28",
				"connected":         true,
				"monitoringEnabled": true,
				"adapterUp":         true,
				"lastDataTimestamp": 1782098089,
				"freshnessSeconds":  45,
				"status":            "healthy",
			},
			{
				"name":              "region-31",
				"displayName":       "region-31",
				"connected":         true,
				"monitoringEnabled": true,
				"adapterUp":         true,
				"lastDataTimestamp": 1782098088,
				"freshnessSeconds":  46,
				"status":            "healthy",
			},
		},
	}
}

func listZonesExample() map[string]any {
	return map[string]any{"status": "healthy", "items": []map[string]any{{"zone": "host", "cpuUsageCores": 0.4323, "nodeTotal": 1}}}
}

func listClustersExample() map[string]any {
	return map[string]any{"status": "healthy", "items": []map[string]any{{"cluster": "host", "zone": "host", "status": "healthy", "podTotal": 52}}}
}

func listClusterNodesExample() map[string]any {
	return map[string]any{"status": "healthy", "items": []map[string]any{{"node": "i-bthds8e2", "zone": "host", "nodeRole": "worker", "ready": true}}}
}

func nodeSummaryExample() map[string]any {
	return map[string]any{
		"status":                 "healthy",
		"node":                   "i-bthds8e2",
		"cluster":                "host",
		"zone":                   "host",
		"nodeRole":               "worker",
		"ready":                  true,
		"cpuUsageCores":          0.4323,
		"cpuAllocatableCores":    7.6,
		"memoryUsageBytes":       4252766208,
		"memoryAllocatableBytes": 15400210625,
		"podTotal":               52,
		"podCapacity":            110,
		"updatedAt":              1782098089,
	}
}

func controlPlaneExample() map[string]any {
	return map[string]any{
		"status":    "healthy",
		"updatedAt": 1782098089,
		"etcd":      map[string]any{"up": 1, "hasLeader": 1, "commitLatencyP99": 0.02, "requestFailuresTotal": 0},
		"apiserver": map[string]any{"requestQPS": 20, "requestLatencyP99": 0.03, "requestErrorsTotal": 0},
		"scheduler": map[string]any{"scheduleAttemptsTotal": 10, "scheduleLatencyP99": 0.04, "scheduleFailuresTotal": 0},
	}
}

func rankingsExample() map[string]any {
	return map[string]any{
		"status": "healthy",
		"scope":  "cluster",
		"metric": "cpu",
		"items": []map[string]any{
			{"name": "host", "region": "region-28", "zone": "host", "value": 0.4323, "unit": "cores"},
			{"name": "host", "region": "region-31", "zone": "host", "value": 0.4533, "unit": "cores"},
		},
	}
}

func workspaceUsageExample() map[string]any {
	return map[string]any{"status": "healthy", "workspace": "system-workspace", "cpuUsedCores": 0.4323, "namespaceTotal": 10, "podPhases": map[string]any{"Running": 51, "Pending": 1}}
}

func workspaceClusterUsageExample() map[string]any {
	return map[string]any{"status": "healthy", "workspace": "system-workspace", "items": []map[string]any{{"region": "region-28", "zone": "host", "cluster": "host", "cpuUsedCores": 0.4323}}}
}

func namespaceUsageExample() map[string]any {
	return map[string]any{"status": "healthy", "namespace": "kube-system", "workspace": "system-workspace", "region": "region-28", "podTotal": 10, "podPhases": map[string]any{"Running": 9, "Pending": 1}}
}

func listNamespacesExample() map[string]any {
	return map[string]any{"status": "healthy", "total": 10, "items": []map[string]any{{"namespace": "kube-system", "workspace": "system-workspace", "cluster": "host", "zone": "host", "region": "region-28"}}}
}

func listPodsExample() map[string]any {
	return map[string]any{"status": "healthy", "total": 10, "items": []map[string]any{{"pod": "kube-apiserver-i-bthds8e2", "namespace": "kube-system", "node": "i-bthds8e2", "phase": "Running", "restartCount": 0, "cluster": "host", "zone": "host", "region": "region-28"}}}
}

func listDeploymentsExample() map[string]any {
	return map[string]any{"status": "healthy", "total": 3, "items": []map[string]any{{"deployment": "coredns", "namespace": "kube-system", "replicasDesired": 2, "replicasAvailable": 2, "replicasReady": 2, "cluster": "host", "zone": "host", "region": "region-28"}}}
}

func listStatefulSetsExample() map[string]any {
	return map[string]any{"status": "healthy", "total": 4, "items": []map[string]any{{"statefulset": "vector-aggregator", "namespace": "kubesphere-logging-system", "replicasDesired": 1, "replicasReady": 1, "cluster": "host", "zone": "host", "region": "region-28"}}}
}

func listDaemonSetsExample() map[string]any {
	return map[string]any{"status": "healthy", "total": 3, "items": []map[string]any{{"daemonset": "kube-proxy", "namespace": "kube-system", "replicasDesired": 1, "replicasReady": 1, "cluster": "host", "zone": "host", "region": "region-28"}}}
}

func listWorkloadsExample() map[string]any {
	return map[string]any{"status": "healthy", "total": 6, "items": []map[string]any{{"name": "coredns", "kind": "Deployment", "namespace": "kube-system", "cluster": "host", "zone": "host", "region": "region-28"}}}
}

func monitoringStatusExample() map[string]any {
	return map[string]any{
		"status":                "healthy",
		"globalPrometheusReady": true,
		"regions": []map[string]any{
			{"name": "region-28", "displayName": "region-28", "connected": true, "monitoringEnabled": true, "adapterUp": true, "lastDataTimestamp": 1782098089, "freshnessSeconds": 45, "status": "healthy"},
			{"name": "region-31", "displayName": "region-31", "connected": true, "monitoringEnabled": true, "adapterUp": true, "lastDataTimestamp": 1782098088, "freshnessSeconds": 46, "status": "healthy"},
		},
		"staleRegions":   0,
		"failingRegions": 0,
		"timestamp":      1782098089,
	}
}
