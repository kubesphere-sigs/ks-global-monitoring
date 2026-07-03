// Package transformer normalizes Prometheus samples into the Global metric contract.
//
// Responsibilities from region-adapter-spec.md §7.4:
//   - keep metric names stable
//   - ensure required labels are present
//   - inject static fleet metadata if missing
//   - apply label normalization (node←instance, component injection)
//   - filter unexpected or high-cardinality labels
//   - reject malformed records rather than exposing ambiguous data
package transformer

import (
	"fmt"
	"strings"

	"github.com/Gentleelephant/global-support/region-adapter/internal/model"
)

// Transformer holds the fleet identity and controlled label set.
type Transformer struct {
	fleet string
}

// New creates a Transformer that injects fleet into every sample.
func New(fleet string) *Transformer {
	return &Transformer{fleet: fleet}
}

func isAlertMetric(name string) bool {
	return name == "global_alerts"
}

// allowedLabels is the controlled label set per region-adapter-spec.md §14.
var allowedLabels = map[string]bool{
	"fleet":                 true,
	"cluster":               true,
	"workspace":             true,
	"namespace":             true,
	"component":             true,
	"node_role":             true,
	"resource":              true,
	"resource_type":         true,
	"rank_type":             true,
	"node":                  true,
	"pod":                   true,
	"phase":                 true,
	"qos_class":             true,
	"deployment":            true,
	"statefulset":           true,
	"daemonset":             true,
	"job":                   true,
	"cronjob":               true,
	"persistentvolumeclaim": true,
	"service":               true,
	"ingress":               true,
	"severity":              true,
	"alertstate":            true,
}

// high-cardinality labels that must never be exposed.
var droppedLabels = map[string]bool{
	"__name__":                      true,
	"instance":                      true,
	"container":                     true,
	"uid":                           true,
	"endpoint":                      true,
	"prometheus":                    true,
	"metrics_path":                  true,
	"cluster_id":                    true, // cluster_id duplicates cluster
	"label_kubesphere_io_workspace": true, // renamed to workspace by collector
}

var metricIdentityLabels = []struct {
	prefix string
	labels map[string]bool
}{
	{prefix: "global_pod_", labels: map[string]bool{"pod": true, "phase": true, "qos_class": true}},
	{prefix: "global_deployment_", labels: map[string]bool{"deployment": true}},
	{prefix: "global_statefulset_", labels: map[string]bool{"statefulset": true}},
	{prefix: "global_daemonset_", labels: map[string]bool{"daemonset": true}},
	{prefix: "global_job_", labels: map[string]bool{"job": true}},
	{prefix: "global_cronjob_", labels: map[string]bool{"cronjob": true}},
	{prefix: "global_pvc_", labels: map[string]bool{"persistentvolumeclaim": true}},
	{prefix: "global_service_", labels: map[string]bool{"service": true}},
	{prefix: "global_ingress_", labels: map[string]bool{"ingress": true}},
}

// controlPlaneMetrics maps metric name prefixes to their component label values.
var controlPlaneComponents = []struct {
	prefix    string
	component string
}{
	{"global_etcd_", "etcd"},
	{"global_apiserver_", "apiserver"},
	{"global_scheduler_", "scheduler"},
}

// isNodeMetric returns true for node-level metric names.
func isNodeMetric(name string) bool {
	return strings.HasPrefix(name, "global_node_")
}

// isControlPlaneMetric returns true for control-plane metric names.
func isControlPlaneMetric(name string) bool {
	return strings.HasPrefix(name, "global_etcd_") ||
		strings.HasPrefix(name, "global_apiserver_") ||
		strings.HasPrefix(name, "global_scheduler_")
}

// detectComponent returns the component label value for a control-plane metric,
// or empty string if the metric is not a known control-plane metric.
func detectComponent(name string) string {
	for _, cp := range controlPlaneComponents {
		if strings.HasPrefix(name, cp.prefix) {
			return cp.component
		}
	}
	return ""
}

func isIdentityLabelAllowed(metricName, label string) bool {
	switch label {
	case "pod", "phase", "deployment", "statefulset", "daemonset", "job", "cronjob", "persistentvolumeclaim", "service", "ingress":
		for _, identity := range metricIdentityLabels {
			if strings.HasPrefix(metricName, identity.prefix) {
				return identity.labels[label]
			}
		}
		return false
	default:
		return true
	}
}

// Transform converts raw Prometheus samples into Global contract samples.
// It applies the following normalization in order:
//
//  1. Sets metric name
//  2. Injects fleet from config if missing
//  3. Node mapping: node defaults to instance when node is empty
//  4. Component injection: injects component label for control-plane metrics
//  5. Namespace cleanup: removes namespace from node and control-plane metrics
//  6. Validates required labels — rejects records with missing required labels
//  7. Drops high-cardinality labels
//  8. Filters to allowed labels only
//
// Node mapping and component injection are applied before
// required-label validation so that these computed labels satisfy the contract.
func (t *Transformer) Transform(name string, samples []model.MetricSample, required []string) ([]model.MetricSample, error) {
	out := make([]model.MetricSample, 0, len(samples))
	for _, s := range samples {
		s.Name = name

		if s.Labels == nil {
			s.Labels = map[string]string{}
		}

		// 1. Inject fleet from config if not present.
		if s.Labels["fleet"] == "" {
			s.Labels["fleet"] = t.fleet
		}

		// 2. Node mapping: node defaults to instance for node metrics.
		if isNodeMetric(s.Name) && s.Labels["node"] == "" && s.Labels["instance"] != "" {
			s.Labels["node"] = s.Labels["instance"]
		}

		// 3. Component injection for control-plane metrics.
		if component := detectComponent(s.Name); component != "" {
			s.Labels["component"] = component
		}

		// 4. Namespace cleanup: node and control-plane metrics should never
		// carry a namespace label (namespace is irrelevant at those scopes).
		if isNodeMetric(s.Name) || isControlPlaneMetric(s.Name) {
			delete(s.Labels, "namespace")
		}

		// 5. Validate required labels after normalization.
		missing := []string{}
		for _, label := range required {
			if s.Labels[label] == "" {
				missing = append(missing, label)
			}
		}
		if len(missing) > 0 {
			// Reject malformed records rather than exposing ambiguous data.
			continue
		}

		// global_alerts intentionally preserves the source ALERTS label set so
		// Global API can classify current alerts by any alert label.
		if isAlertMetric(s.Name) {
			delete(s.Labels, "__name__")
			s.Labels = copyNonEmptyLabels(s.Labels)
			out = append(out, s)
			continue
		}

		// 6. Drop high-cardinality and unsupported labels.
		filtered := make(map[string]string, len(s.Labels))
		for k, v := range s.Labels {
			if droppedLabels[k] {
				continue
			}
			if !allowedLabels[k] {
				continue
			}
			if !isIdentityLabelAllowed(s.Name, k) {
				continue
			}
			filtered[k] = v
		}
		s.Labels = filtered

		out = append(out, s)
	}
	if len(out) == 0 && len(samples) > 0 {
		return nil, fmt.Errorf("transform: all %d samples for %q dropped (missing required labels or high-cardinality)", len(samples), name)
	}
	return out, nil
}

func copyNonEmptyLabels(labels map[string]string) map[string]string {
	out := make(map[string]string, len(labels))
	for k, v := range labels {
		if v == "" {
			continue
		}
		out[k] = v
	}
	return out
}

// SanitizeName replaces characters that are unsafe in metric names with underscores.
func SanitizeName(s string) string {
	return strings.Map(func(r rune) rune {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '_' || r == ':' {
			return r
		}
		return '_'
	}, s)
}
