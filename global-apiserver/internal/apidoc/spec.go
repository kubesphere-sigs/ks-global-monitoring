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
	apiPrefix          = "/kapis/global-monitoring.kubesphere.io/v1alpha1"
	defaultDocFile     = "docs/openapi.json"
	defaultPostmanFile = "docs/postman/global-apiserver.postman_collection.json"
)

type OpenAPI struct {
	OpenAPI    string              `json:"openapi"`
	Info       Info                `json:"info"`
	Servers    []Server            `json:"servers,omitempty"`
	Tags       []Tag               `json:"tags,omitempty"`
	Paths      map[string]PathItem `json:"paths"`
	Components Components          `json:"components,omitempty"`
}

type Info struct {
	Title       string `json:"title"`
	Description string `json:"description,omitempty"`
	Version     string `json:"version"`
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
	Tags        []string               `json:"tags,omitempty"`
	Summary     string                 `json:"summary"`
	Description string                 `json:"description,omitempty"`
	OperationID string                 `json:"operationId,omitempty"`
	Parameters  []Parameter            `json:"parameters,omitempty"`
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
	Path              string
	Tag               string
	Summary           string
	Description       string
	OperationID       string
	Parameters        []Parameter
	ResponseSchema    string
	ResponseDesc      string
	ResponseExample   any
	TextResponse      string
	BadRequestDesc    string
	BadRequestExample any
}

type postmanCollection struct {
	Info     postmanInfo       `json:"info"`
	Item     []postmanFolder   `json:"item"`
	Variable []postmanVariable `json:"variable"`
}

type postmanInfo struct {
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	Schema      string `json:"schema"`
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
	Method string          `json:"method"`
	Header []postmanHeader `json:"header,omitempty"`
	URL    postmanURL      `json:"url"`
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
	Listen string        `json:"listen"`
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
			Description: "Generated API documentation for global-apiserver. Documented paths use the canonical API group prefix `/kapis/global-monitoring.kubesphere.io/v1alpha1`. The server also accepts the same routes without that prefix, such as `/overview` and `/workspaces`, for upstream KubeSphere API Server forwarding that strips the prefix. The stripped paths are compatibility aliases, not a separate API version. Regenerate this file after every route, parameter, or response change.",
		},
		Servers: []Server{
			{URL: "{{baseUrl}}", Description: "Replace with your NodePort, port-forward, or in-cluster service address. Requests below include the canonical API group prefix."},
		},
		Tags: []Tag{
			{Name: "Health", Description: "Basic liveness and readiness checks."},
			{Name: "Overview", Description: "Cross-Fleet or Fleet-level summary views."},
			{Name: "Fleets", Description: "Fleet discovery and Fleet-scoped summary resources."},
			{Name: "Nodes", Description: "Node list and node summary APIs."},
			{Name: "ControlPlane", Description: "etcd, apiserver, and scheduler summaries."},
			{Name: "Rankings", Description: "Top-N ranking queries for CPU and memory."},
			{Name: "Workspaces", Description: "Workspace-level summary and cluster breakdown APIs."},
			{Name: "Namespaces", Description: "Namespace usage and Fleet namespace listing APIs."},
			{Name: "Resources", Description: "Namespace-scoped pod and workload listing APIs."},
			{Name: "Status", Description: "Global dependency health and Fleet freshness status."},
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
			Name:        "global-apiserver",
			Description: "Requests use the canonical API group prefix /kapis/global-monitoring.kubesphere.io/v1alpha1. The server also accepts stripped compatibility paths such as /overview and /workspaces when an upstream KubeSphere API Server removes the prefix before forwarding; those aliases are not documented as a separate API version.",
			Schema:      "https://schema.getpostman.com/json/collection/v2.1.0/collection.json",
		},
		Item: folders,
		Variable: []postmanVariable{
			{Key: "baseUrl", Value: "http://127.0.0.1:18080", Type: "string"},
			{Key: "fleet", Value: "fleet-28", Type: "string"},
			{Key: "cluster", Value: "host", Type: "string"},
			{Key: "node", Value: "i-bthds8e2", Type: "string"},
			{Key: "workspace", Value: "system-workspace", Type: "string"},
			{Key: "namespace", Value: "kube-system", Type: "string"},
			{Key: "limit", Value: "5", Type: "string"},
			{Key: "timeRange", Value: "1h", Type: "string"},
			{Key: "step", Value: "5m", Type: "string"},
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
	return []routeDoc{
		{
			Path: apiPrefix + "/healthz", Tag: "Health", Summary: "Healthz", OperationID: "healthz",
			Description:  "Liveness probe. Returns plain text `ok` when the process is running.",
			TextResponse: "ok",
		},
		{
			Path: apiPrefix + "/readyz", Tag: "Health", Summary: "Readyz", OperationID: "readyz",
			Description:  "Readiness probe. Verifies that Global Prometheus is reachable by querying `prometheus_build_info`.",
			TextResponse: "ok",
		},
		{
			Path: apiPrefix + "/overview", Tag: "Overview", Summary: "Global Overview", OperationID: "globalOverview",
			Description:     "Aggregated overview across the selected fleets/workspaces/namespaces represented in Global Prometheus.",
			ResponseSchema:  "FleetOverviewResponse",
			ResponseDesc:    "Cross-Fleet overview payload.",
			ResponseExample: fleetOverviewExample("all-fleets"),
		},
		{
			Path: apiPrefix + "/platform-overview", Tag: "Overview", Summary: "Platform Overview", OperationID: "platformOverview",
			Description: "Returns the all-platform page payload for the platform overview screen. This endpoint does not accept scope selectors; `time_range`, `step`, and `limit` only affect chart and Top-list presentation.",
			Parameters: []Parameter{
				queryParam("time_range", false, "CPU trend time window duration (e.g. `1h`, `24h`). Defaults to `1h`.", "string", "1h"),
				queryParam("step", false, "CPU trend sample interval (e.g. `1m`, `5m`). Defaults to `5m`.", "string", "5m"),
				queryParam("limit", false, "Maximum number of Top Regions and Top Clusters to return. Defaults to 5.", "integer", 5),
			},
			ResponseSchema:  "PlatformOverviewResponse",
			ResponseDesc:    "All-platform overview page payload.",
			ResponseExample: platformOverviewExample(),
			BadRequestDesc:  "Bad request. Returned when non-scope presentation query parameters are invalid.",
			BadRequestExample: map[string]any{
				"status":    "healthy",
				"message":   "invalid query parameter",
				"updatedAt": 1782098089,
			},
		},
		metricsRoute("/platform_metrics", "platformMetrics", "Platform Metrics", "ResourceMetrics", "Queries aggregate platform-level metrics across selected fleets, clusters, workspaces, namespaces, storage types, or other supported selectors. Selectors filter the source series first; platform metrics then return the selected scope as an overall aggregate instead of grouping by selector labels. ResourceQuota platform metrics are the exception: `platform_workspace_resourcequota_*` and `platform_namespace_resourcequota_*` return one series per `resource` so quota hard/used values remain interpretable. Percentage metrics are calculated from aggregated numerators and denominators. Object storage and independent file-storage metrics are not exposed without workspace-attributable Region source metrics."),
		metricsRoute("/region_metrics", "regionMetrics", "Fleet Metrics", "ResourceMetrics", "Queries Fleet-level summary metrics from Global Prometheus. Use `fleets` as the Fleet selector."),
		metricsRoute("/cluster_metrics", "clusterMetrics", "Cluster Metrics", "ResourceMetrics", "Queries cluster-level summary metrics grouped by Fleet and cluster."),
		metricsRoute("/node_metrics", "nodeMetrics", "Node Metrics", "ResourceMetrics", "Queries node-level summary metrics grouped by Fleet, cluster, and node."),
		metricsRoute("/workspace_metrics", "workspaceMetrics", "Workspace Metrics", "ResourceMetrics", "Queries workspace-level summary metrics grouped by Fleet and workspace."),
		metricsRoute("/namespace_metrics", "namespaceMetrics", "Namespace Metrics", "ResourceMetrics", "Queries namespace-level summary metrics grouped by Fleet, cluster, workspace, and namespace."),
		metricsRoute("/workload_metrics", "workloadMetrics", "Workload Metrics", "ResourceMetrics", "Queries phase-1 workload identity and status metrics without exposing full raw pod/container metrics."),
		{
			Path: apiPrefix + "/component_metrics", Tag: "ResourceMetrics", Summary: "Component Metrics", OperationID: "componentMetrics",
			Description:    "Queries built-in control-plane component metrics. Supported components are `etcd`, `apiserver`, and `scheduler`.",
			Parameters:     append(metricsParams(), queryParam("component", true, "Component name: `etcd`, `apiserver`, or `scheduler`.", "string", "etcd")),
			ResponseSchema: "MetricsResponse", ResponseDesc: "Named metrics query response.", ResponseExample: metricsResponseExample(),
		},
		{
			Path: apiPrefix + "/alert_metrics", Tag: "ResourceMetrics", Summary: "Alert Metrics", OperationID: "alertMetrics",
			Description:    "Queries current active alert counts and optional raw current `global_alerts` samples from Global Prometheus. This is a lightweight monitoring summary API; it does not expose Alertmanager state, alert rules, silences, acknowledgements, notifications, or alert history.",
			Parameters:     alertMetricsParams(),
			ResponseSchema: "MetricsResponse", ResponseDesc: "Named alert metrics query response.", ResponseExample: alertMetricsResponseExample(),
		},
		{
			Path: apiPrefix + "/targets/metadata", Tag: "ResourceMetrics", Summary: "Target Metadata", OperationID: "targetMetadata",
			Description:    "Lists metric names visible in Global Prometheus for optional selectors.",
			Parameters:     metadataParams(false),
			ResponseSchema: "MetadataResponse", ResponseDesc: "Metric metadata response.", ResponseExample: metadataResponseExample(),
		},
		{
			Path: apiPrefix + "/targets/labelvalues", Tag: "ResourceMetrics", Summary: "Target Label Values", OperationID: "targetLabelValues",
			Description:    "Lists all values for one Prometheus label within a time window.",
			Parameters:     append(metadataParams(false), queryParam("label", true, "Label name.", "string", "cluster")),
			ResponseSchema: "LabelValuesResponse", ResponseDesc: "Label values response.", ResponseExample: labelValuesResponseExample(),
		},
		{
			Path: apiPrefix + "/targets/labelsets", Tag: "ResourceMetrics", Summary: "Target Label Sets", OperationID: "targetLabelSets",
			Description:    "Lists label sets for a metric within a time window.",
			Parameters:     metadataParams(true),
			ResponseSchema: "LabelSetsResponse", ResponseDesc: "Label sets response.", ResponseExample: labelSetsResponseExample(),
		},
		{
			Path: apiPrefix + "/overview/timeseries", Tag: "Overview", Summary: "Overview Timeseries", OperationID: "overviewTimeseries",
			Description: "Returns a single aggregate time-series for the requested overview metric. Currently only `cpu_usage_rate` is supported and represents overall CPU usage ratio across the selected fleets.",
			Parameters: []Parameter{
				queryParam("metric", false, "Timeseries metric. Currently only `cpu_usage_rate` is supported. Defaults to `cpu_usage_rate`.", "string", "cpu_usage_rate"),
				queryParam("fleets", false, "Optional comma-separated fleet selector.", "string", "fleet-28,fleet-31"),
				queryParam("time_range", false, "Time window duration (e.g. `1h`, `24h`). Defaults to `1h`.", "string", "1h"),
				queryParam("step", false, "Sample interval (e.g. `1m`, `5m`). Defaults to `5m`.", "string", "5m"),
			},
			ResponseSchema:  "OverviewTimeseriesResponse",
			ResponseDesc:    "Single aggregate timeseries payload.",
			ResponseExample: overviewTimeseriesExample(),
		},
		{
			Path: apiPrefix + "/fleets", Tag: "Fleets", Summary: "List Fleets", OperationID: "listFleets",
			Description:     "Lists Fleets discovered from metrics already stored in Global Prometheus, including per-Fleet cluster, namespace, and workspace counts.",
			Parameters:      selectorParams("fleets", "clusters", "page", "limit"),
			ResponseSchema:  "ListFleetsResponse",
			ResponseDesc:    "Fleet list with resource counts and freshness information.",
			ResponseExample: listFleetsExample(),
		},
		{
			Path: apiPrefix + "/clusters", Tag: "Fleets", Summary: "List Clusters", OperationID: "listClusters",
			Description:     "Lists per-cluster resource summaries grouped by fleet and cluster.",
			Parameters:      selectorParams("fleets", "clusters"),
			ResponseSchema:  "ListClustersResponse",
			ResponseDesc:    "Cluster summary list.",
			ResponseExample: listClustersExample(),
		},
		{
			Path: apiPrefix + "/nodes", Tag: "Nodes", Summary: "List Nodes", OperationID: "listNodes",
			Description:     "Lists node summaries filtered by fleet, cluster, and node selectors.",
			Parameters:      selectorParams("fleets", "clusters", "nodes"),
			ResponseSchema:  "ListNodesResponse",
			ResponseDesc:    "Node summary list.",
			ResponseExample: listNodesExample(),
		},
		{
			Path: apiPrefix + "/control-plane", Tag: "ControlPlane", Summary: "Control Plane Overview", OperationID: "controlPlaneOverview",
			Description:     "Returns etcd, kube-apiserver, and scheduler summary metrics filtered by fleet and cluster selectors.",
			Parameters:      selectorParams("fleets", "clusters"),
			ResponseSchema:  "ControlPlaneResponse",
			ResponseDesc:    "Control plane summary payload.",
			ResponseExample: controlPlaneExample(),
		},
		{
			Path: apiPrefix + "/rankings", Tag: "Rankings", Summary: "Rankings", OperationID: "rankings",
			Description: "Top-N ranking query. Supported `scope` values are `cluster`, `workspace`, and `namespace`. Supported `metric` values include absolute usage (`cpu`, `memory`) and usage ratios such as `cpu_usage_percent` and `memory_usage_percent`.",
			Parameters: []Parameter{
				queryParam("scope", true, "Ranking scope: `cluster`, `workspace`, or `namespace`.", "string", "cluster"),
				queryParam("metric", true, "Ranking metric: `cpu`, `memory`, `cpu_usage_percent`, `memory_usage_percent`, or explicit request/limit percent variants where supported.", "string", "cpu_usage_percent"),
				queryParam("fleets", false, "Optional Fleet selector list.", "string", "fleet-28,fleet-31"),
				queryParam("limit", false, "Maximum number of items to return. Defaults to 10.", "integer", 5),
			},
			ResponseSchema:  "RankingsResponse",
			ResponseDesc:    "Top-N ranking results.",
			ResponseExample: rankingsExample(),
		},
		{
			Path: apiPrefix + "/workspace-overview", Tag: "Workspaces", Summary: "Workspace Overview", OperationID: "workspaceOverview",
			Description: "Returns the complete payload for one workspace overview page. `workspace` is required; fleets and clusters are optional filters, and omitted filters aggregate across all fleets and clusters.",
			Parameters: []Parameter{
				queryParam("workspace", true, "Workspace name.", "string", "system-workspace"),
				queryParam("fleets", false, "Optional Fleet selector list.", "string", "fleet-28,fleet-31"),
				queryParam("clusters", false, "Optional cluster selector list.", "string", "host,c1"),
			},
			ResponseSchema:  "WorkspaceOverviewResponse",
			ResponseDesc:    "Workspace overview page payload.",
			ResponseExample: workspaceOverviewExample(),
		},
		{
			Path: apiPrefix + "/workspaces", Tag: "Workspaces", Summary: "List Workspaces", OperationID: "listWorkspaces",
			Description:     "Lists workspace usage summaries grouped by fleet and workspace.",
			Parameters:      selectorParams("fleets", "workspaces", "limit"),
			ResponseSchema:  "ListWorkspacesResponse",
			ResponseDesc:    "Workspace summary list.",
			ResponseExample: listWorkspacesExample(),
		},
		{
			Path: apiPrefix + "/namespaces", Tag: "Namespaces", Summary: "List Namespaces", OperationID: "listNamespaces",
			Description:     "Lists namespace usage summaries grouped by fleet, workspace, cluster, and namespace. This compatibility endpoint supports the same sort metric names as `/namespace_metrics` for project table fallback.",
			Parameters:      selectorParams("fleets", "workspaces", "namespaces", "page", "limit", "sort_metric", "sort_type"),
			ResponseSchema:  "ListNamespacesResponse",
			ResponseDesc:    "Namespace list.",
			ResponseExample: listNamespacesExample(),
		},
		{
			Path: apiPrefix + "/pods", Tag: "Resources", Summary: "List Pods", OperationID: "listPods",
			Description:     "Lists pods filtered by fleet, workspace, namespace, cluster, and node selectors.",
			Parameters:      selectorParams("fleets", "workspaces", "namespaces", "clusters", "nodes", "limit"),
			ResponseSchema:  "ListPodsResponse",
			ResponseDesc:    "Pod list.",
			ResponseExample: listPodsExample(),
		},
		{
			Path: apiPrefix + "/deployments", Tag: "Resources", Summary: "List Deployments", OperationID: "listDeployments",
			Description:     "Lists deployments filtered by fleet, workspace, namespace, and cluster selectors.",
			Parameters:      selectorParams("fleets", "workspaces", "namespaces", "clusters", "limit"),
			ResponseSchema:  "ListDeploymentsResponse",
			ResponseDesc:    "Deployment list.",
			ResponseExample: listDeploymentsExample(),
		},
		{
			Path: apiPrefix + "/statefulsets", Tag: "Resources", Summary: "List StatefulSets", OperationID: "listStatefulSets",
			Description:     "Lists StatefulSets filtered by fleet, workspace, namespace, and cluster selectors.",
			Parameters:      selectorParams("fleets", "workspaces", "namespaces", "clusters", "limit"),
			ResponseSchema:  "ListStatefulSetsResponse",
			ResponseDesc:    "StatefulSet list.",
			ResponseExample: listStatefulSetsExample(),
		},
		{
			Path: apiPrefix + "/daemonsets", Tag: "Resources", Summary: "List DaemonSets", OperationID: "listDaemonSets",
			Description:     "Lists DaemonSets filtered by fleet, workspace, namespace, and cluster selectors.",
			Parameters:      selectorParams("fleets", "workspaces", "namespaces", "clusters", "limit"),
			ResponseSchema:  "ListDaemonSetsResponse",
			ResponseDesc:    "DaemonSet list.",
			ResponseExample: listDaemonSetsExample(),
		},
		{
			Path: apiPrefix + "/workloads", Tag: "Resources", Summary: "List Workloads", OperationID: "listWorkloads",
			Description:     "Lists deployments, StatefulSets, and DaemonSets as a combined workload view filtered by query selectors.",
			Parameters:      selectorParams("fleets", "workspaces", "namespaces", "clusters", "limit"),
			ResponseSchema:  "ListWorkloadsResponse",
			ResponseDesc:    "Combined workload list.",
			ResponseExample: listWorkloadsExample(),
		},
		{
			Path: apiPrefix + "/status", Tag: "Status", Summary: "Monitoring Status", OperationID: "monitoringStatus",
			Description:     "Global dependency status. Returns whether Global Prometheus is reachable and a Fleet-by-Fleet freshness summary for all discovered Fleets.",
			ResponseSchema:  "MonitoringStatusResponse",
			ResponseDesc:    "Global monitoring dependency status.",
			ResponseExample: monitoringStatusExample(),
		},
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
	}
	badRequestDesc := route.BadRequestDesc
	if badRequestDesc == "" {
		badRequestDesc = "Bad request. Returned when required query parameters are missing or unsupported values are used."
	}
	badRequestExample := route.BadRequestExample
	if badRequestExample == nil {
		badRequestExample = map[string]any{
			"status":    "healthy",
			"message":   "workspace query parameter is required",
			"updatedAt": 1782098089,
		}
	}
	responses["400"] = jsonResponse("Base", badRequestDesc, badRequestExample)
	return responses
}

func schemaComponents() map[string]any {
	return map[string]any{
		"Base": obj(map[string]any{
			"status":    enumString([]string{"healthy", "disconnected", "monitoring_not_enabled", "adapter_failure", "data_delayed"}, "healthy"),
			"message":   strSchema("Optional detail message.", ""),
			"updatedAt": intSchema("Unix timestamp for the response payload.", 1782098089),
		}, "status"),
		"MetricPoint": arraySchema(map[string]any{"oneOf": []any{map[string]any{"type": "number"}, map[string]any{"type": "string"}}}),
		"MetricValue": obj(map[string]any{
			"metric": obj(map[string]any{
				"type":                 "object",
				"description":          "Prometheus labels for this series or sample.",
				"additionalProperties": map[string]any{"type": "string"},
				"example":              map[string]any{"fleet": "fleet-28", "cluster": "host"},
			}),
			"value":  ref("#/components/schemas/MetricPoint"),
			"values": arraySchema(ref("#/components/schemas/MetricPoint")),
		}),
		"MetricData": obj(map[string]any{
			"resultType": enumString([]string{"vector", "matrix"}, "vector"),
			"result":     arraySchema(ref("#/components/schemas/MetricValue")),
		}, "resultType", "result"),
		"MetricResult": obj(map[string]any{
			"metric_name": strSchema("Named metric selected from the resource template set.", "cluster_cpu_usage_cores"),
			"data":        ref("#/components/schemas/MetricData"),
			"error":       strSchema("Per-metric query error, when one metric fails but the response can still include other metrics.", ""),
		}, "metric_name"),
		"MetricsResponse": obj(map[string]any{
			"status":     strSchema("Logical response status.", "healthy"),
			"updatedAt":  intSchema("Response timestamp.", 1782098089),
			"results":    arraySchema(ref("#/components/schemas/MetricResult")),
			"page":       intSchema("Current page when sort_metric pagination is used.", 1),
			"total_page": intSchema("Total pages when sort_metric pagination is used.", 1),
			"total_item": intSchema("Total resource identities in the selected result.", 2),
		}, "status", "results", "total_item"),
		"MetadataResponse": obj(map[string]any{
			"status":    strSchema("Logical response status.", "healthy"),
			"updatedAt": intSchema("Response timestamp.", 1782098089),
			"data": arraySchema(obj(map[string]any{
				"metric": strSchema("Metric name.", "global_cluster_cpu_usage_cores"),
				"type":   strSchema("Metric type, when available.", ""),
				"help":   strSchema("Metric help text, when available.", ""),
			})),
		}, "status", "data"),
		"LabelValuesResponse": obj(map[string]any{
			"status":    strSchema("Logical response status.", "healthy"),
			"updatedAt": intSchema("Response timestamp.", 1782098089),
			"data":      arraySchema(map[string]any{"type": "string", "example": "host"}),
		}, "status", "data"),
		"LabelSetsResponse": obj(map[string]any{
			"status":    strSchema("Logical response status.", "healthy"),
			"updatedAt": intSchema("Response timestamp.", 1782098089),
			"data": arraySchema(obj(map[string]any{
				"type":                 "object",
				"additionalProperties": map[string]any{"type": "string"},
				"example":              map[string]any{"fleet": "fleet-28", "cluster": "host"},
			})),
		}, "status", "data"),
		"FleetItem": obj(map[string]any{
			"name":              strSchema("Fleet name.", "fleet-28"),
			"displayName":       strSchema("Display name.", "fleet-28"),
			"clusterTotal":      numSchema("Member cluster count in this Fleet.", 3),
			"namespaceTotal":    numSchema("Namespace count in this Fleet.", 136),
			"workspaceTotal":    numSchema("Workspace count in this Fleet, deduplicated from workspace summary metrics.", 24),
			"connected":         boolSchema("Whether the Fleet is connected.", true),
			"monitoringEnabled": boolSchema("Whether monitoring is enabled.", true),
			"adapterUp":         boolSchema("Whether the Fleet relay is currently healthy (legacy field name retained for compatibility).", true),
			"lastDataTimestamp": intSchema("Last successful collect timestamp.", 1782098089),
			"freshnessSeconds":  intSchema("Age of the latest successful collect result in seconds.", 45),
			"status":            strSchema("Logical Fleet monitoring status.", "healthy"),
		}, "name", "displayName", "clusterTotal", "namespaceTotal", "workspaceTotal", "connected", "monitoringEnabled", "adapterUp", "status"),
		"FleetStatus": obj(map[string]any{
			"name":              strSchema("Fleet name.", "fleet-28"),
			"connected":         boolSchema("Whether the Fleet is connected.", true),
			"monitoringEnabled": boolSchema("Whether monitoring is enabled.", true),
			"adapterUp":         boolSchema("Whether the Fleet relay is currently healthy (legacy field name retained for compatibility).", true),
			"lastDataTimestamp": intSchema("Last successful collect timestamp.", 1782098089),
			"freshnessSeconds":  numSchema("Age of the latest successful collect result in seconds.", 45),
			"status":            strSchema("Logical Fleet monitoring status.", "healthy"),
		}, "name", "connected", "monitoringEnabled", "adapterUp", "status"),
		"ListFleetsResponse": obj(map[string]any{
			"status":     strSchema("Logical response status.", "healthy"),
			"updatedAt":  intSchema("Response timestamp.", 1782098089),
			"items":      arraySchema(ref("#/components/schemas/FleetItem")),
			"total":      intSchema("Total Fleet count across all pages.", 2),
			"page":       intSchema("Current page.", 1),
			"total_page": intSchema("Total pages.", 1),
		}, "status", "items"),
		"FleetStats": obj(map[string]any{
			"name":                 strSchema("Fleet name.", "fleet-28"),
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
		}, "name", "cpuUsageCores", "cpuCapacityCores", "memoryUsageBytes", "memoryCapacityBytes", "nodeTotal", "nodeReadyTotal", "clusterTotal", "podTotal", "runningPodTotal"),
		"FleetOverviewResponse": obj(map[string]any{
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
			"routeTotal":           numSchema("Application route count from Global ingress summary metrics in phase 1.", 17),
			"podPhases": map[string]any{
				"type":                 "object",
				"description":          "Current pod phase distribution.",
				"additionalProperties": map[string]any{"type": "number"},
				"example":              map[string]any{"Running": 51, "Pending": 1},
			},
			"fleets": arraySchema(ref("#/components/schemas/FleetStats")),
		}, "status", "cpuUsageCores", "cpuCapacityCores", "memoryUsageBytes", "memoryCapacityBytes", "nodeTotal", "nodeReadyTotal", "clusterTotal", "podTotal", "runningPodTotal", "podPhases", "fleets"),
		"TimeseriesPoint": obj(map[string]any{
			"timestamp": intSchema("Unix timestamp for the sample.", 1782098089),
			"value":     numSchema("Sample value.", 0.455),
		}, "timestamp", "value"),
		"Timeseries": obj(map[string]any{
			"metric": obj(map[string]any{
				"type":                 "object",
				"description":          "Prometheus metric labels for the series.",
				"additionalProperties": map[string]any{"type": "string"},
				"example":              map[string]any{},
			}),
			"points": arraySchema(ref("#/components/schemas/TimeseriesPoint")),
		}, "points"),
		"OverviewTimeseriesResponse": obj(map[string]any{
			"status":    strSchema("Logical response status.", "healthy"),
			"message":   strSchema("Optional detail message.", ""),
			"updatedAt": intSchema("Response timestamp.", 1782098089),
			"metric":    strSchema("Requested metric name.", "cpu_usage_rate"),
			"unit":      strSchema("Unit for the series values; ratio means 0 to 1 maps to 0% to 100%.", "ratio"),
			"series":    ref("#/components/schemas/Timeseries"),
		}, "status", "metric", "unit", "series"),
		"PlatformResourceStats": obj(map[string]any{
			"regionTotal":    numSchema("Region count.", 30),
			"clusterTotal":   numSchema("Member cluster count.", 138),
			"nodeTotal":      numSchema("Node count.", 2436),
			"workspaceTotal": numSchema("Workspace count.", 116),
			"namespaceTotal": numSchema("Namespace count.", 116),
			"workloadTotal":  numSchema("Workload count.", 146),
			"podTotal":       numSchema("Pod count.", 76),
			"userTotal":      map[string]any{"type": "number", "nullable": true, "description": "User count; null until a stable IAM source is added.", "example": nil},
		}, "regionTotal", "clusterTotal", "nodeTotal", "workspaceTotal", "namespaceTotal", "workloadTotal", "podTotal", "userTotal"),
		"PlatformRealtimeUsage": obj(map[string]any{
			"cpuUsageCores":         numSchema("CPU usage in cores.", 3.8),
			"cpuCapacityCores":      numSchema("CPU capacity in cores.", 24),
			"cpuUsagePercent":       numSchema("CPU usage ratio using the existing monitoring API convention: 0 to 1 means 0% to 100%.", 0.1583),
			"memoryUsageBytes":      numSchema("Memory usage in bytes.", 38356860928),
			"memoryCapacityBytes":   numSchema("Memory capacity in bytes.", 65735213056),
			"memoryUsagePercent":    numSchema("Memory usage ratio using the existing monitoring API convention: 0 to 1 means 0% to 100%.", 0.5835),
			"storageUsageBytes":     numSchema("Storage usage in bytes.", 114396233728),
			"storageCapacityBytes":  numSchema("Storage capacity in bytes.", 339999211520),
			"storageUsagePercent":   numSchema("Storage usage ratio using the existing monitoring API convention: 0 to 1 means 0% to 100%.", 0.3365),
			"cpuUsagePercentSeries": arraySchema(ref("#/components/schemas/TimeseriesPoint")),
		}, "cpuUsageCores", "cpuCapacityCores", "cpuUsagePercent", "memoryUsageBytes", "memoryCapacityBytes", "memoryUsagePercent", "storageUsageBytes", "storageCapacityBytes", "storageUsagePercent", "cpuUsagePercentSeries"),
		"RegionStatusSummary": obj(map[string]any{
			"total":    numSchema("Region count.", 30),
			"normal":   numSchema("Healthy Region count.", 24),
			"abnormal": numSchema("Adapter failure Region count.", 2),
			"delayed":  numSchema("Data-delayed Region count.", 4),
		}, "total", "normal", "abnormal", "delayed"),
		"MemberClusterStatusSummary": obj(map[string]any{
			"total":    numSchema("Member cluster count.", 138),
			"running":  numSchema("Running member cluster count from available monitoring signals.", 107),
			"updating": map[string]any{"type": "number", "nullable": true, "description": "Unsupported until a stable lifecycle source is added.", "example": nil},
			"unready":  map[string]any{"type": "number", "nullable": true, "description": "Unsupported until a stable lifecycle source is added.", "example": nil},
			"failed":   map[string]any{"type": "number", "nullable": true, "description": "Unsupported until a stable lifecycle source is added.", "example": nil},
		}, "total", "running", "updating", "unready", "failed"),
		"PlatformTopRegion": obj(map[string]any{
			"region":             strSchema("Region name.", "cn-east-prod"),
			"cpuUsagePercent":    numSchema("CPU usage ratio using the existing monitoring API convention: 0 to 1 means 0% to 100%.", 0.4832),
			"memoryUsagePercent": numSchema("Memory usage ratio using the existing monitoring API convention: 0 to 1 means 0% to 100%.", 0.4832),
		}, "region", "cpuUsagePercent", "memoryUsagePercent"),
		"PlatformTopCluster": obj(map[string]any{
			"cluster":            strSchema("Cluster name.", "cloud-foundation"),
			"region":             strSchema("Region name.", "cn-south-prod"),
			"cpuUsagePercent":    numSchema("CPU usage ratio using the existing monitoring API convention: 0 to 1 means 0% to 100%.", 0.4832),
			"memoryUsagePercent": numSchema("Memory usage ratio using the existing monitoring API convention: 0 to 1 means 0% to 100%.", 0.4832),
		}, "cluster", "region", "cpuUsagePercent", "memoryUsagePercent"),
		"PlatformOverviewResponse": obj(map[string]any{
			"status":              strSchema("Logical response status.", "healthy"),
			"message":             strSchema("Optional detail message.", ""),
			"updatedAt":           intSchema("Response timestamp.", 1782098089),
			"resourceStats":       ref("#/components/schemas/PlatformResourceStats"),
			"realtimeUsage":       ref("#/components/schemas/PlatformRealtimeUsage"),
			"regionStatus":        ref("#/components/schemas/RegionStatusSummary"),
			"memberClusterStatus": ref("#/components/schemas/MemberClusterStatusSummary"),
			"topRegions":          arraySchema(ref("#/components/schemas/PlatformTopRegion")),
			"topClusters":         arraySchema(ref("#/components/schemas/PlatformTopCluster")),
		}, "status", "resourceStats", "realtimeUsage", "regionStatus", "memberClusterStatus", "topRegions", "topClusters"),
		"ClusterItem": obj(map[string]any{
			"fleet":                strSchema("Fleet name.", "fleet-28"),
			"cluster":              strSchema("Cluster name.", "host"),
			"status":               strSchema("Logical cluster status.", "healthy"),
			"cpuUsageCores":        numSchema("CPU usage.", 0.4323),
			"cpuRequestsCores":     numSchema("CPU requests.", 3.9),
			"cpuLimitsCores":       numSchema("CPU limits.", 8.1),
			"cpuCapacityCores":     numSchema("CPU capacity.", 7.6),
			"cpuRequestPercent":    numSchema("CPU requests ratio against capacity using the existing monitoring API convention.", 0.5131),
			"cpuLimitPercent":      numSchema("CPU limits ratio against capacity using the existing monitoring API convention.", 1.0657),
			"memoryUsageBytes":     numSchema("Memory usage.", 4252766208),
			"memoryRequestsBytes":  numSchema("Memory requests.", 8589934592),
			"memoryLimitsBytes":    numSchema("Memory limits.", 17179869184),
			"memoryCapacityBytes":  numSchema("Memory capacity.", 15400210625),
			"memoryRequestPercent": numSchema("Memory requests ratio against capacity using the existing monitoring API convention.", 0.5578),
			"memoryLimitPercent":   numSchema("Memory limits ratio against capacity using the existing monitoring API convention.", 1.1156),
			"diskUsedBytes":        numSchema("Node filesystem used bytes aggregated by cluster.", 22972657664),
			"diskCapacityBytes":    numSchema("Node filesystem capacity bytes aggregated by cluster.", 158342787072),
			"diskUsagePercent":     numSchema("Disk used ratio against capacity using the existing monitoring API convention.", 0.1451),
			"nodeTotal":            numSchema("Node count.", 1),
			"nodeReadyTotal":       numSchema("Ready node count.", 1),
			"podTotal":             numSchema("Pod count.", 52),
			"podCapacity":          numSchema("Pod capacity.", 110),
			"podUsagePercent":      numSchema("Pod usage ratio against capacity using the existing monitoring API convention.", 0.4727),
			"runningPodTotal":      numSchema("Running pod count.", 51),
			"podPhases": map[string]any{
				"type":                 "object",
				"additionalProperties": map[string]any{"type": "number"},
				"example":              map[string]any{"Running": 51, "Pending": 1},
			},
			"workloadTotal": numSchema("Workload count.", 28),
			"updatedAt":     intSchema("Response timestamp.", 1782098089),
		}, "fleet", "cluster", "status"),
		"ListClustersResponse": listResponse("ClusterItem"),
		"NodeItem": obj(map[string]any{
			"fleet":                  strSchema("Fleet name.", "fleet-28"),
			"node":                   strSchema("Node name.", "i-bthds8e2"),
			"cluster":                strSchema("Cluster name.", "host"),
			"nodeRoles":              arraySchema(strSchema("Node role.", "worker")),
			"ready":                  boolSchema("Node readiness.", true),
			"cpuUsageCores":          numSchema("CPU usage.", 0.4323),
			"cpuAllocatableCores":    numSchema("Allocatable CPU.", 7.6),
			"memoryUsageBytes":       numSchema("Memory usage.", 4252766208),
			"memoryAllocatableBytes": numSchema("Allocatable memory.", 15400210625),
			"podTotal":               numSchema("Pod count.", 52),
			"podCapacity":            numSchema("Pod capacity.", 110),
			"updatedAt":              intSchema("Response timestamp.", 1782098089),
		}, "fleet", "node", "cluster"),
		"ListNodesResponse": listResponseWithTotal("NodeItem"),
		"ControlPlaneResponse": obj(map[string]any{
			"status":    strSchema("Logical response status.", "healthy"),
			"message":   strSchema("Optional detail message.", ""),
			"updatedAt": intSchema("Response timestamp.", 1782098089),
			"etcd": obj(map[string]any{
				"up":                  numSchema("Count of etcd targets up.", 1),
				"hasLeader":           numSchema("Count of etcd members that report leader presence.", 1),
				"commitLatencyP99":    numSchema("p99 etcd backend commit latency in seconds.", 0.02),
				"requestFailuresRate": numSchema("etcd request failure rate.", 0),
			}, "up"),
			"apiserver": obj(map[string]any{
				"requestQPS":        numSchema("API server request QPS.", 20),
				"requestLatencyP99": numSchema("API server request p99 latency in seconds.", 0.03),
				"requestErrorsRate": numSchema("API server 5xx request error rate.", 0),
			}, "requestQPS"),
			"scheduler": obj(map[string]any{
				"scheduleAttemptsRate": numSchema("Scheduler attempt rate.", 10),
				"scheduleLatencyP99":   numSchema("Scheduler p99 latency in seconds.", 0.04),
				"scheduleFailuresRate": numSchema("Scheduler failure rate.", 0),
			}, "scheduleAttemptsRate"),
		}, "status", "etcd", "apiserver", "scheduler"),
		"RankingItem": obj(map[string]any{
			"name":  strSchema("Ranked object name.", "host"),
			"fleet": strSchema("Fleet name.", "fleet-28"),
			"value": numSchema("Metric value.", 0.4323),
			"unit":  strSchema("Metric unit.", "cores"),
		}, "name", "value", "unit"),
		"RankingsResponse": obj(map[string]any{
			"status":    strSchema("Logical response status.", "healthy"),
			"updatedAt": intSchema("Response timestamp.", 1782098089),
			"scope":     strSchema("Ranking scope.", "cluster"),
			"metric":    strSchema("Ranking metric.", "cpu"),
			"items":     arraySchema(ref("#/components/schemas/RankingItem")),
		}, "status", "scope", "metric", "items"),
		"WorkspaceTopologyCluster": obj(map[string]any{
			"fleet":          strSchema("Fleet name.", "fleet-28"),
			"cluster":        strSchema("Cluster name.", "host"),
			"namespaceTotal": numSchema("Namespace count in this fleet/cluster.", 10),
		}, "fleet", "cluster", "namespaceTotal"),
		"WorkspaceTopology": obj(map[string]any{
			"fleetTotal":     intSchema("Number of fleets containing this workspace.", 1),
			"clusterTotal":   intSchema("Number of clusters containing this workspace.", 1),
			"namespaceTotal": numSchema("Namespace count.", 10),
			"clusters":       arraySchema(ref("#/components/schemas/WorkspaceTopologyCluster")),
		}, "fleetTotal", "clusterTotal", "namespaceTotal", "clusters"),
		"WorkspaceResourceStats": obj(map[string]any{
			"clusterTotal":     intSchema("Cluster count.", 1),
			"namespaceTotal":   numSchema("Namespace count.", 10),
			"deploymentTotal":  numSchema("Deployment count.", 18),
			"statefulSetTotal": numSchema("StatefulSet count.", 4),
			"daemonSetTotal":   numSchema("DaemonSet count.", 3),
			"jobTotal":         numSchema("Job count.", 192),
			"cronJobTotal":     numSchema("CronJob count.", 3),
			"serviceTotal":     numSchema("Service count.", 423),
			"routeTotal":       numSchema("Application route count from Global ingress summary metrics in phase 1.", 17),
			"pvcTotal":         numSchema("PVC count.", 6),
			"podTotal":         numSchema("Pod count.", 52),
			"workloadTotal":    numSchema("Workload count.", 28),
		}, "clusterTotal", "namespaceTotal", "podTotal"),
		"WorkspaceCPUUsage": obj(map[string]any{
			"usedCores":     numSchema("Used CPU in cores.", 0.4323),
			"requestsCores": numSchema("Requested CPU in cores.", 3.9),
			"limitsCores":   numSchema("CPU limits in cores.", 8.1),
		}, "usedCores", "requestsCores", "limitsCores"),
		"WorkspaceMemoryUsage": obj(map[string]any{
			"usedBytes":     numSchema("Used memory in bytes.", 4252766208),
			"requestsBytes": numSchema("Requested memory in bytes.", 8589934592),
			"limitsBytes":   numSchema("Memory limits in bytes.", 17179869184),
		}, "usedBytes", "requestsBytes", "limitsBytes"),
		"WorkspaceStorageUsage": obj(map[string]any{
			"usedBytes":      numSchema("PVC used bytes.", 74616664064),
			"requestedBytes": numSchema("PVC capacity/pre-reserved bytes. The field name is retained for API compatibility.", 107374182400),
		}, "usedBytes", "requestedBytes"),
		"WorkspaceResourceUsage": obj(map[string]any{
			"cpu":     ref("#/components/schemas/WorkspaceCPUUsage"),
			"memory":  ref("#/components/schemas/WorkspaceMemoryUsage"),
			"storage": ref("#/components/schemas/WorkspaceStorageUsage"),
		}, "cpu", "memory", "storage"),
		"WorkspacePodStatus": obj(map[string]any{
			"total": numSchema("Pod count.", 52),
			"phases": map[string]any{
				"type":                 "object",
				"additionalProperties": map[string]any{"type": "number"},
				"example":              map[string]any{"Running": 51, "Pending": 1},
			},
		}, "total", "phases"),
		"WorkspaceQuotaValue": obj(map[string]any{
			"used": numSchema("Current quota usage. CPU is cores, memory/storage are bytes, count resources are counts.", 4),
			"hard": numSchema("Hard quota. CPU is cores, memory/storage are bytes, count resources are counts.", 10),
			"usagePercent": map[string]any{
				"type":        "number",
				"nullable":    true,
				"description": "used / hard. Null when hard is zero.",
				"example":     0.4,
			},
		}, "used", "hard", "usagePercent"),
		"WorkspaceQuotaMap": map[string]any{
			"type":                 "object",
			"description":          "Workspace ResourceQuota values keyed by resource, such as requests.cpu, limits.memory, or requests.storage.",
			"additionalProperties": ref("#/components/schemas/WorkspaceQuotaValue"),
			"example": map[string]any{
				"requests.cpu":     map[string]any{"used": 4, "hard": 10, "usagePercent": 0.4},
				"requests.storage": map[string]any{"used": 139586437120, "hard": 0, "usagePercent": nil},
			},
		},
		"WorkspaceClusterOverview": obj(map[string]any{
			"fleet":           strSchema("Fleet name.", "fleet-28"),
			"cluster":         strSchema("Cluster name.", "host"),
			"namespaceTotal":  numSchema("Namespace count in this cluster.", 10),
			"cpuUsedCores":    numSchema("Used CPU in cores.", 0.4323),
			"memoryUsedBytes": numSchema("Used memory in bytes.", 4252766208),
			"pvcUsedBytes":    numSchema("PVC used bytes.", 74616664064),
			"podTotal":        numSchema("Pod count.", 52),
			"podQOS": map[string]any{
				"type":                 "object",
				"additionalProperties": map[string]any{"type": "number"},
				"example":              map[string]any{"Burstable": 43, "BestEffort": 6},
			},
		}, "fleet", "cluster"),
		"WorkspaceOverviewResponse": obj(map[string]any{
			"status":        strSchema("Logical response status.", "healthy"),
			"updatedAt":     intSchema("Response timestamp.", 1782098089),
			"workspace":     strSchema("Workspace name.", "system-workspace"),
			"topology":      ref("#/components/schemas/WorkspaceTopology"),
			"resourceStats": ref("#/components/schemas/WorkspaceResourceStats"),
			"resourceUsage": ref("#/components/schemas/WorkspaceResourceUsage"),
			"podStatus":     ref("#/components/schemas/WorkspacePodStatus"),
			"podQOS": map[string]any{
				"type":                 "object",
				"additionalProperties": map[string]any{"type": "number"},
				"example":              map[string]any{"Burstable": 43, "BestEffort": 6},
			},
			"clusters": arraySchema(ref("#/components/schemas/WorkspaceClusterOverview")),
			"quota":    ref("#/components/schemas/WorkspaceQuotaMap"),
		}, "status", "workspace", "topology", "resourceStats", "resourceUsage", "podStatus", "podQOS", "clusters", "quota"),
		"WorkspaceItem": obj(map[string]any{
			"fleet":               strSchema("Fleet name.", "fleet-28"),
			"workspace":           strSchema("Workspace name.", "system-workspace"),
			"cpuUsedCores":        numSchema("Used CPU in cores.", 0.4323),
			"cpuRequestsCores":    numSchema("Requested CPU in cores.", 3.9),
			"cpuLimitsCores":      numSchema("CPU limits in cores.", 8.1),
			"memoryUsedBytes":     numSchema("Used memory in bytes.", 4252766208),
			"memoryRequestsBytes": numSchema("Requested memory in bytes.", 8589934592),
			"memoryLimitsBytes":   numSchema("Memory limits in bytes.", 17179869184),
			"storageUsedBytes":    numSchema("PVC used bytes aggregated by workspace.", 74616664064),
			"pvcRequestedBytes":   numSchema("PVC capacity/pre-reserved bytes aggregated by workspace. The field name is retained for API compatibility.", 107374182400),
			"pvcUsedBytes":        numSchema("PVC used bytes aggregated by workspace.", 74616664064),
			"podTotal":            numSchema("Pod count.", 52),
			"runningPodTotal":     numSchema("Running pod count.", 51),
			"podPhases": map[string]any{
				"type":                 "object",
				"additionalProperties": map[string]any{"type": "number"},
				"example":              map[string]any{"Running": 51, "Pending": 1},
			},
			"workloadTotal":    numSchema("Deployment + StatefulSet + DaemonSet count.", 28),
			"namespaceTotal":   numSchema("Namespace count.", 10),
			"deploymentTotal":  numSchema("Deployment count.", 18),
			"statefulSetTotal": numSchema("StatefulSet count.", 4),
			"daemonSetTotal":   numSchema("DaemonSet count.", 3),
			"jobTotal":         numSchema("Job count.", 192),
			"cronJobTotal":     numSchema("CronJob count.", 3),
			"serviceTotal":     numSchema("Service count.", 423),
			"routeTotal":       numSchema("Application route count from Global ingress summary metrics in phase 1.", 17),
			"quota":            ref("#/components/schemas/WorkspaceQuotaMap"),
			"updatedAt":        intSchema("Response timestamp.", 1782098089),
		}, "fleet", "workspace", "quota"),
		"ListWorkspacesResponse": listResponseWithTotal("WorkspaceItem"),
		"NamespaceItem": obj(map[string]any{
			"fleet":               strSchema("Fleet name.", "fleet-28"),
			"workspace":           strSchema("Workspace name.", "system-workspace"),
			"namespace":           strSchema("Namespace name.", "kube-system"),
			"cluster":             strSchema("Cluster name.", "host"),
			"cpuUsedCores":        numSchema("Used CPU.", 0.1),
			"cpuRequestsCores":    numSchema("Requested CPU.", 0.5),
			"cpuLimitsCores":      numSchema("CPU limits.", 1),
			"memoryUsedBytes":     numSchema("Used memory.", 123456789),
			"memoryRequestsBytes": numSchema("Requested memory.", 536870912),
			"memoryLimitsBytes":   numSchema("Memory limits.", 1073741824),
			"storageUsedBytes":    numSchema("PVC used bytes.", 2147483648),
			"pvcRequestedBytes":   numSchema("PVC capacity/pre-reserved bytes. The field name is retained for API compatibility.", 4294967296),
			"pvcUsedBytes":        numSchema("PVC used bytes.", 2147483648),
			"podTotal":            numSchema("Pod count.", 10),
			"runningPodTotal":     numSchema("Running pod count.", 9),
			"podPhases": map[string]any{
				"type":                 "object",
				"additionalProperties": map[string]any{"type": "number"},
				"example":              map[string]any{"Running": 9, "Pending": 1},
			},
			"workloadTotal": numSchema("Workload count.", 5),
			"updatedAt":     intSchema("Response timestamp.", 1782098089),
		}, "fleet", "workspace", "namespace"),
		"ListNamespacesResponse": listResponseWithTotalAndPaging("NamespaceItem"),
		"PodItem": obj(map[string]any{
			"pod":          strSchema("Pod name.", "kube-apiserver-i-bthds8e2"),
			"namespace":    strSchema("Namespace name.", "kube-system"),
			"workspace":    strSchema("Workspace name.", "system-workspace"),
			"node":         strSchema("Node name.", "i-bthds8e2"),
			"phase":        strSchema("Current pod phase.", "Running"),
			"restartCount": numSchema("Restart count.", 0),
			"cluster":      strSchema("Cluster name.", "host"),
			"fleet":        strSchema("Fleet name.", "fleet-28"),
			"updatedAt":    intSchema("Response timestamp.", 1782098089),
		}, "pod", "namespace", "phase"),
		"ListPodsResponse": listResponseWithTotal("PodItem"),
		"DeploymentItem": obj(map[string]any{
			"deployment":        strSchema("Deployment name.", "coredns"),
			"namespace":         strSchema("Namespace name.", "kube-system"),
			"workspace":         strSchema("Workspace name.", "system-workspace"),
			"replicasDesired":   numSchema("Desired replicas.", 2),
			"replicasAvailable": numSchema("Available replicas.", 2),
			"replicasReady":     numSchema("Ready replicas.", 2),
			"cluster":           strSchema("Cluster name.", "host"),
			"fleet":             strSchema("Fleet name.", "fleet-28"),
			"updatedAt":         intSchema("Response timestamp.", 1782098089),
		}, "deployment", "namespace"),
		"ListDeploymentsResponse": listResponseWithTotal("DeploymentItem"),
		"StatefulSetItem": obj(map[string]any{
			"statefulset":     strSchema("StatefulSet name.", "vector-aggregator"),
			"namespace":       strSchema("Namespace name.", "kubesphere-logging-system"),
			"workspace":       strSchema("Workspace name.", "system-workspace"),
			"replicasDesired": numSchema("Desired replicas.", 1),
			"replicasReady":   numSchema("Ready replicas.", 1),
			"cluster":         strSchema("Cluster name.", "host"),
			"fleet":           strSchema("Fleet name.", "fleet-28"),
			"updatedAt":       intSchema("Response timestamp.", 1782098089),
		}, "statefulset", "namespace"),
		"ListStatefulSetsResponse": listResponseWithTotal("StatefulSetItem"),
		"DaemonSetItem": obj(map[string]any{
			"daemonset":       strSchema("DaemonSet name.", "kube-proxy"),
			"namespace":       strSchema("Namespace name.", "kube-system"),
			"workspace":       strSchema("Workspace name.", "system-workspace"),
			"replicasDesired": numSchema("Desired replicas.", 1),
			"replicasReady":   numSchema("Ready replicas.", 1),
			"cluster":         strSchema("Cluster name.", "host"),
			"fleet":           strSchema("Fleet name.", "fleet-28"),
			"updatedAt":       intSchema("Response timestamp.", 1782098089),
		}, "daemonset", "namespace"),
		"ListDaemonSetsResponse": listResponseWithTotal("DaemonSetItem"),
		"WorkloadItem": obj(map[string]any{
			"name":      strSchema("Workload name.", "coredns"),
			"kind":      strSchema("Workload kind.", "Deployment"),
			"namespace": strSchema("Namespace name.", "kube-system"),
			"workspace": strSchema("Workspace name.", "system-workspace"),
			"cluster":   strSchema("Cluster name.", "host"),
			"fleet":     strSchema("Fleet name.", "fleet-28"),
			"updatedAt": intSchema("Response timestamp.", 1782098089),
		}, "name", "kind", "namespace"),
		"ListWorkloadsResponse": listResponseWithTotal("WorkloadItem"),
		"MonitoringStatusResponse": obj(map[string]any{
			"status":                strSchema("Logical response status.", "healthy"),
			"updatedAt":             intSchema("Response timestamp.", 1782098089),
			"globalPrometheusReady": boolSchema("Whether Global Prometheus is reachable.", true),
			"fleets":                arraySchema(ref("#/components/schemas/FleetStatus")),
			"staleFleets":           intSchema("Number of stale Fleets.", 0),
			"failingFleets":         intSchema("Number of failing Fleets.", 0),
			"timestamp":             intSchema("Current timestamp.", 1782098089),
		}, "status", "globalPrometheusReady", "fleets", "staleFleets", "failingFleets", "timestamp"),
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

func listResponseWithTotalAndPaging(itemSchema string) map[string]any {
	return obj(map[string]any{
		"status":     strSchema("Logical response status.", "healthy"),
		"updatedAt":  intSchema("Response timestamp.", 1782098089),
		"items":      arraySchema(ref("#/components/schemas/" + itemSchema)),
		"total":      intSchema("Total item count.", 3),
		"page":       intSchema("Current page.", 1),
		"total_page": intSchema("Total pages.", 1),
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

func metricsRoute(path, operationID, summary, tag, description string) routeDoc {
	return routeDoc{
		Path: apiPrefix + path, Tag: tag, Summary: summary, OperationID: operationID,
		Description:     description,
		Parameters:      metricsParams(),
		ResponseSchema:  "MetricsResponse",
		ResponseDesc:    "Named metrics query response.",
		ResponseExample: metricsResponseExample(),
	}
}

func metricsParams() []Parameter {
	return []Parameter{
		queryParam("fleets", false, "Comma-separated Fleet selector. Internally mapped to the existing `fleet` label.", "string", "fleet-28,fleet-31"),
		queryParam("clusters", false, "Comma-separated cluster selector.", "string", "host,c1"),
		queryParam("nodes", false, "Comma-separated node selector.", "string", "node-1,node-2"),
		queryParam("workspaces", false, "Comma-separated workspace selector.", "string", "system-workspace,ws-a"),
		queryParam("namespaces", false, "Comma-separated namespace selector.", "string", "kube-system,ns-a"),
		queryParam("storage_types", false, "Comma-separated PVC storage type selector. Applies only to PVC metrics; CPU, memory, pod, workload, quota, and topology metrics ignore it.", "string", "BlockStorage,ObjectStorage,FileStorage,Unclassified"),
		queryParam("workloads", false, "Comma-separated workload selector.", "string", "deploy-a,deploy-b"),
		queryParam("workload_kind", false, "Template selector for workload metrics. It narrows default workload metrics to one kind and is not injected as a Prometheus label matcher.", "string", "deployment"),
		queryParam("metrics_filter", false, "Regular expression over named metric names in this resource template set.", "string", "cluster_cpu_usage_cores|cluster_memory_usage_bytes"),
		queryParam("time", false, "Instant query timestamp in Unix seconds. Mutually exclusive with start/end.", "integer", 1782098089),
		queryParam("start", false, "Range query start in Unix seconds.", "integer", 1782094489),
		queryParam("end", false, "Range query end in Unix seconds.", "integer", 1782098089),
		queryParam("step", false, "Range query step duration such as `5m`. Defaults to `10m`.", "string", "5m"),
		queryParam("sort_metric", false, "Metric name used to sort instant vector results.", "string", "cluster_cpu_usage_cores"),
		queryParam("sort_type", false, "Sort order: `asc` or `desc`. Defaults to `desc`.", "string", "desc"),
		queryParam("page", false, "Page number used with sort_metric pagination. Defaults to 1.", "integer", 1),
		queryParam("limit", false, "Page size used with sort_metric pagination. Defaults to 5.", "integer", 5),
	}
}

func alertMetricsParams() []Parameter {
	return []Parameter{
		queryParam("fleets", false, "Comma-separated Fleet selector. `regions` remains accepted as a hidden backward-compatible alias.", "string", "fleet-28,fleet-31"),
		queryParam("clusters", false, "Comma-separated cluster selector for cluster or namespace alert counts.", "string", "host,c1"),
		queryParam("workspaces", false, "Comma-separated workspace selector for workspace or namespace alert counts.", "string", "system-workspace,ws-a"),
		queryParam("namespaces", false, "Comma-separated namespace selector for namespace alert counts.", "string", "kube-system,ns-a"),
		queryParam("severities", false, "Comma-separated alert severity label values. Values are preserved from source alerts and not mapped by the API server.", "string", "critical,warning"),
		queryParam("alertstates", false, "Comma-separated Prometheus alert states, usually `pending` and `firing`.", "string", "firing,pending"),
		queryParam("alertnames", false, "Comma-separated source alertname label values.", "string", "Watchdog,KubePodNotReady"),
		queryParam("rule_groups", false, "Comma-separated source rule_group label values.", "string", "general-rules,thanos-rule"),
		queryParam("rule_ids", false, "Comma-separated source rule_id label values.", "string", "rule-a,rule-b"),
		queryParam("rule_levels", false, "Comma-separated source rule_level label values.", "string", "global"),
		queryParam("rule_types", false, "Comma-separated source rule_type label values.", "string", "custom"),
		queryParam("alerttypes", false, "Comma-separated source alerttype label values.", "string", "metric"),
		queryParam("metrics_filter", false, "Regular expression over alert metric names: `alert_total`, `cluster_alert_total`, `namespace_alert_total`, `rule_alert_total`, `alertname_total`, or raw `alerts`.", "string", "alert_total|cluster_alert_total"),
		queryParam("time", false, "Instant query timestamp in Unix seconds. If omitted, the server queries the current time.", "integer", 1782098089),
	}
}

func metadataParams(requireMetric bool) []Parameter {
	return []Parameter{
		queryParam("metric", requireMetric, "Metric name used as Prometheus match expression.", "string", "global_cluster_cpu_usage_cores"),
		queryParam("fleets", false, "Comma-separated Fleet selector. Internally mapped to the existing `fleet` label.", "string", "fleet-28,fleet-31"),
		queryParam("clusters", false, "Comma-separated cluster selector.", "string", "host,c1"),
		queryParam("workspaces", false, "Comma-separated workspace selector.", "string", "system-workspace,ws-a"),
		queryParam("namespaces", false, "Comma-separated namespace selector.", "string", "kube-system,ns-a"),
		queryParam("start", false, "Query window start in Unix seconds. Defaults to one hour ago.", "integer", 1782094489),
		queryParam("end", false, "Query window end in Unix seconds. Defaults to now.", "integer", 1782098089),
	}
}

func selectorParams(names ...string) []Parameter {
	params := make([]Parameter, 0, len(names))
	for _, name := range names {
		switch name {
		case "fleets":
			params = append(params, queryParam("fleets", false, "Comma-separated fleet selector.", "string", "fleet-28,fleet-31"))
		case "workspaces":
			params = append(params, queryParam("workspaces", false, "Comma-separated workspace selector.", "string", "system-workspace,ws-a"))
		case "namespaces":
			params = append(params, queryParam("namespaces", false, "Comma-separated namespace selector.", "string", "kube-system,ns-a"))
		case "clusters":
			params = append(params, queryParam("clusters", false, "Comma-separated cluster selector.", "string", "host,c1"))
		case "nodes":
			params = append(params, queryParam("nodes", false, "Comma-separated node selector.", "string", "i-bthds8e2,node-1"))
		case "limit":
			params = append(params, queryParam("limit", false, "Maximum number of items to return. Defaults to 10.", "integer", 10))
		case "page":
			params = append(params, queryParam("page", false, "Page number. Defaults to 1.", "integer", 1))
		case "sort_metric":
			params = append(params, queryParam("sort_metric", false, "Metric name used for sorting. Namespace fallback supports `/namespace_metrics` names such as `namespace_cpu_used_cores` and `namespace_cpu_requests_usage_percent`.", "string", "namespace_cpu_used_cores"))
		case "sort_type":
			params = append(params, queryParam("sort_type", false, "Sort order: `asc` or `desc`. Defaults to `desc`.", "string", "desc"))
		}
	}
	return params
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
	case "fleet":
		return "{{fleet}}"
	case "cluster":
		return "{{cluster}}"
	case "node":
		return "{{node}}"
	case "workspace":
		return "{{workspace}}"
	case "namespace":
		return "{{namespace}}"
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
		"{fleet}", "{{fleet}}",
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

func fleetOverviewExample(fleet string) map[string]any {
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
		"fleets": []map[string]any{
			{
				"name":                 fleet,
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
			},
		},
	}
}

func platformOverviewExample() map[string]any {
	return map[string]any{
		"status":    "healthy",
		"message":   "",
		"updatedAt": 1782098089,
		"resourceStats": map[string]any{
			"regionTotal":    30,
			"clusterTotal":   138,
			"nodeTotal":      2436,
			"workspaceTotal": 116,
			"namespaceTotal": 116,
			"workloadTotal":  146,
			"podTotal":       76,
			"userTotal":      nil,
		},
		"realtimeUsage": map[string]any{
			"cpuUsageCores":        3.8,
			"cpuCapacityCores":     24,
			"cpuUsagePercent":      0.1583,
			"memoryUsageBytes":     38356860928,
			"memoryCapacityBytes":  65735213056,
			"memoryUsagePercent":   0.5835,
			"storageUsageBytes":    114396233728,
			"storageCapacityBytes": 339999211520,
			"storageUsagePercent":  0.3365,
			"cpuUsagePercentSeries": []map[string]any{
				{"timestamp": 1782097789, "value": 0.455},
				{"timestamp": 1782098089, "value": 0.462},
			},
		},
		"regionStatus": map[string]any{
			"total":    30,
			"normal":   24,
			"abnormal": 2,
			"delayed":  4,
		},
		"memberClusterStatus": map[string]any{
			"total":    138,
			"running":  107,
			"updating": nil,
			"unready":  nil,
			"failed":   nil,
		},
		"topRegions": []map[string]any{
			{"region": "cn-east-prod", "cpuUsagePercent": 0.4832, "memoryUsagePercent": 0.4832},
		},
		"topClusters": []map[string]any{
			{"cluster": "cloud-foundation", "region": "cn-south-prod", "cpuUsagePercent": 0.4832, "memoryUsagePercent": 0.4832},
		},
	}
}

func metricsResponseExample() map[string]any {
	return map[string]any{
		"status":    "healthy",
		"updatedAt": 1782098089,
		"results": []map[string]any{
			{
				"metric_name": "cluster_cpu_usage_cores",
				"data": map[string]any{
					"resultType": "vector",
					"result": []map[string]any{
						{
							"metric": map[string]any{"fleet": "fleet-28", "cluster": "host"},
							"value":  []any{1782098089, "4.7"},
						},
					},
				},
			},
		},
		"total_item": 1,
	}
}

func alertMetricsResponseExample() map[string]any {
	return map[string]any{
		"status":    "healthy",
		"updatedAt": 1782098089,
		"results": []map[string]any{
			{
				"metric_name": "alert_total",
				"data": map[string]any{
					"resultType": "vector",
					"result": []map[string]any{
						{
							"metric": map[string]any{"fleet": "fleet-28", "severity": "critical", "alertstate": "firing"},
							"value":  []any{1782098089, "2"},
						},
					},
				},
			},
		},
		"total_item": 1,
	}
}

func metadataResponseExample() map[string]any {
	return map[string]any{
		"status":    "healthy",
		"updatedAt": 1782098089,
		"data": []map[string]any{
			{"metric": "global_cluster_cpu_usage_cores"},
			{"metric": "global_cluster_memory_usage_bytes"},
		},
	}
}

func labelValuesResponseExample() map[string]any {
	return map[string]any{
		"status":    "healthy",
		"updatedAt": 1782098089,
		"data":      []string{"host", "member-a"},
	}
}

func labelSetsResponseExample() map[string]any {
	return map[string]any{
		"status":    "healthy",
		"updatedAt": 1782098089,
		"data": []map[string]any{
			{"fleet": "fleet-28", "cluster": "host"},
		},
	}
}

func listFleetsExample() map[string]any {
	return map[string]any{
		"status":     "healthy",
		"total":      2,
		"page":       1,
		"total_page": 1,
		"items": []map[string]any{
			{
				"name":              "fleet-28",
				"displayName":       "fleet-28",
				"clusterTotal":      3,
				"namespaceTotal":    136,
				"workspaceTotal":    24,
				"connected":         true,
				"monitoringEnabled": true,
				"adapterUp":         true,
				"lastDataTimestamp": 1782098089,
				"freshnessSeconds":  45,
				"status":            "healthy",
			},
			{
				"name":              "fleet-31",
				"displayName":       "fleet-31",
				"clusterTotal":      2,
				"namespaceTotal":    118,
				"workspaceTotal":    11,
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

func listClustersExample() map[string]any {
	return map[string]any{"status": "healthy", "items": []map[string]any{{"fleet": "fleet-28", "cluster": "host", "status": "healthy", "cpuUsageCores": 4.7, "cpuRequestsCores": 8.2, "cpuLimitsCores": 16, "cpuRequestPercent": 0.5221, "memoryUsageBytes": 33715493273, "memoryRequestsBytes": 25769803776, "memoryLimitsBytes": 171798691840, "memoryRequestPercent": 0.5476, "diskUsedBytes": 22972657664, "diskCapacityBytes": 158342787072, "diskUsagePercent": 0.1451, "podTotal": 50, "podCapacity": 110, "podUsagePercent": 0.4545}}}
}

func listNodesExample() map[string]any {
	return map[string]any{"status": "healthy", "total": 1, "items": []map[string]any{{"fleet": "fleet-28", "node": "i-bthds8e2", "cluster": "host", "nodeRoles": []string{"worker"}, "ready": true}}}
}

func nodeSummaryExample() map[string]any {
	return map[string]any{
		"status":                 "healthy",
		"node":                   "i-bthds8e2",
		"cluster":                "host",
		"nodeRoles":              []string{"worker"},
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
		"metric": "cpu_usage_percent",
		"items": []map[string]any{
			{"name": "host", "fleet": "fleet-28", "value": 0.4832, "unit": "%"},
			{"name": "host", "fleet": "fleet-31", "value": 0.415, "unit": "%"},
		},
	}
}

func listWorkspacesExample() map[string]any {
	return map[string]any{
		"status": "healthy",
		"total":  1,
		"items": []map[string]any{{
			"fleet":               "fleet-28",
			"workspace":           "system-workspace",
			"cpuUsedCores":        0.4323,
			"cpuRequestsCores":    3.9,
			"cpuLimitsCores":      8.1,
			"memoryRequestsBytes": 8589934592,
			"memoryLimitsBytes":   17179869184,
			"pvcRequestedBytes":   107374182400,
			"pvcUsedBytes":        74616664064,
			"namespaceTotal":      10,
			"deploymentTotal":     18,
			"statefulSetTotal":    4,
			"daemonSetTotal":      3,
			"jobTotal":            192,
			"cronJobTotal":        3,
			"serviceTotal":        423,
			"routeTotal":          17,
			"quota": map[string]any{
				"requests.cpu":     map[string]any{"used": 4, "hard": 10, "usagePercent": 0.4},
				"requests.storage": map[string]any{"used": 139586437120, "hard": 0, "usagePercent": nil},
			},
			"podPhases": map[string]any{"Running": 51, "Pending": 1},
		}},
	}
}

func workspaceOverviewExample() map[string]any {
	return map[string]any{
		"status":    "healthy",
		"updatedAt": 1782098089,
		"workspace": "system-workspace",
		"topology": map[string]any{
			"fleetTotal":     1,
			"clusterTotal":   1,
			"namespaceTotal": 10,
			"clusters": []map[string]any{{
				"fleet":          "fleet-28",
				"cluster":        "host",
				"namespaceTotal": 10,
			}},
		},
		"resourceStats": map[string]any{
			"clusterTotal":     1,
			"namespaceTotal":   10,
			"deploymentTotal":  18,
			"statefulSetTotal": 4,
			"daemonSetTotal":   3,
			"jobTotal":         192,
			"cronJobTotal":     3,
			"serviceTotal":     423,
			"routeTotal":       17,
			"pvcTotal":         6,
			"podTotal":         52,
			"workloadTotal":    28,
		},
		"resourceUsage": map[string]any{
			"cpu":     map[string]any{"usedCores": 0.4323, "requestsCores": 3.9, "limitsCores": 8.1},
			"memory":  map[string]any{"usedBytes": 4252766208, "requestsBytes": 8589934592, "limitsBytes": 17179869184},
			"storage": map[string]any{"usedBytes": 74616664064, "requestedBytes": 107374182400},
		},
		"podStatus": map[string]any{
			"total":  52,
			"phases": map[string]any{"Running": 51, "Pending": 1},
		},
		"podQOS": map[string]any{"Burstable": 43, "BestEffort": 6},
		"clusters": []map[string]any{{
			"fleet":           "fleet-28",
			"cluster":         "host",
			"namespaceTotal":  10,
			"cpuUsedCores":    0.4323,
			"memoryUsedBytes": 4252766208,
			"pvcUsedBytes":    74616664064,
			"podTotal":        52,
			"podQOS":          map[string]any{"Burstable": 43, "BestEffort": 6},
		}},
		"quota": map[string]any{
			"requests.cpu":     map[string]any{"used": 4, "hard": 10, "usagePercent": 0.4},
			"requests.storage": map[string]any{"used": 139586437120, "hard": 0, "usagePercent": nil},
		},
	}
}

func listNamespacesExample() map[string]any {
	return map[string]any{
		"status":     "healthy",
		"total":      10,
		"page":       1,
		"total_page": 1,
		"items": []map[string]any{{
			"namespace":           "kube-system",
			"workspace":           "system-workspace",
			"cluster":             "host",
			"fleet":               "fleet-28",
			"cpuUsedCores":        0.4323,
			"cpuRequestsCores":    0.5,
			"cpuLimitsCores":      1,
			"memoryUsedBytes":     123456789,
			"memoryRequestsBytes": 536870912,
			"memoryLimitsBytes":   1073741824,
			"pvcRequestedBytes":   4294967296,
			"pvcUsedBytes":        2147483648,
			"podTotal":            10,
		}},
	}
}

func listPodsExample() map[string]any {
	return map[string]any{"status": "healthy", "total": 10, "items": []map[string]any{{"pod": "kube-apiserver-i-bthds8e2", "namespace": "kube-system", "workspace": "system-workspace", "node": "i-bthds8e2", "phase": "Running", "restartCount": 0, "cluster": "host", "fleet": "fleet-28"}}}
}

func listDeploymentsExample() map[string]any {
	return map[string]any{"status": "healthy", "total": 3, "items": []map[string]any{{"deployment": "coredns", "namespace": "kube-system", "workspace": "system-workspace", "replicasDesired": 2, "replicasAvailable": 2, "replicasReady": 2, "cluster": "host", "fleet": "fleet-28"}}}
}

func listStatefulSetsExample() map[string]any {
	return map[string]any{"status": "healthy", "total": 4, "items": []map[string]any{{"statefulset": "vector-aggregator", "namespace": "kubesphere-logging-system", "workspace": "system-workspace", "replicasDesired": 1, "replicasReady": 1, "cluster": "host", "fleet": "fleet-28"}}}
}

func listDaemonSetsExample() map[string]any {
	return map[string]any{"status": "healthy", "total": 3, "items": []map[string]any{{"daemonset": "kube-proxy", "namespace": "kube-system", "workspace": "system-workspace", "replicasDesired": 1, "replicasReady": 1, "cluster": "host", "fleet": "fleet-28"}}}
}

func listWorkloadsExample() map[string]any {
	return map[string]any{"status": "healthy", "total": 6, "items": []map[string]any{{"name": "coredns", "kind": "Deployment", "namespace": "kube-system", "workspace": "system-workspace", "cluster": "host", "fleet": "fleet-28"}}}
}

func monitoringStatusExample() map[string]any {
	return map[string]any{
		"status":                "healthy",
		"globalPrometheusReady": true,
		"fleets": []map[string]any{
			{"name": "fleet-28", "displayName": "fleet-28", "connected": true, "monitoringEnabled": true, "adapterUp": true, "lastDataTimestamp": 1782098089, "freshnessSeconds": 45, "status": "healthy"},
			{"name": "fleet-31", "displayName": "fleet-31", "connected": true, "monitoringEnabled": true, "adapterUp": true, "lastDataTimestamp": 1782098088, "freshnessSeconds": 46, "status": "healthy"},
		},
		"staleFleets":   0,
		"failingFleets": 0,
		"timestamp":     1782098089,
	}
}

func overviewTimeseriesExample() map[string]any {
	return map[string]any{
		"status":    "healthy",
		"updatedAt": 1782098089,
		"metric":    "cpu_usage_rate",
		"unit":      "%",
		"series": map[string]any{
			"metric": map[string]any{},
			"points": []map[string]any{
				{"timestamp": 1782097789, "value": 0.455},
				{"timestamp": 1782098089, "value": 0.462},
			},
		},
	}
}
