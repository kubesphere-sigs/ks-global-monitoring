package handlers

import (
	"context"
	"fmt"

	"github.com/Gentleelephant/global-support/global-apiserver/internal/prometheus"
)

// QuotaValue is one workspace quota entry keyed by Kubernetes/KubeSphere
// resource name, such as requests.cpu or limits.memory.
type QuotaValue struct {
	Used         float64  `json:"used"`
	Hard         float64  `json:"hard"`
	UsagePercent *float64 `json:"usagePercent"`
}

func newQuotaValue(used, hard float64) QuotaValue {
	q := QuotaValue{Used: used, Hard: hard}
	if hard > 0 {
		v := used / hard
		q.UsagePercent = &v
	}
	return q
}

func workspaceQuotaKey(fleet, workspace string) string {
	return fallbackLabel(fleet) + "/" + fallbackLabel(workspace)
}

func (h *Handlers) workspaceQuotaByWorkspace(ctx context.Context, selector map[string][]string) (map[string]map[string]QuotaValue, error) {
	selector = selectorWithoutLabels(selector, "storage_type")
	hardExpr := fmt.Sprintf("sum by (fleet, workspace, resource) (global_workspace_resourcequota_hard%s)", matchers(selector))
	usedExpr := fmt.Sprintf("sum by (fleet, workspace, resource) (global_workspace_resourcequota_used%s)", matchers(selector))

	hardSamples, hardErr := h.instant(ctx, hardExpr)
	usedSamples, usedErr := h.instant(ctx, usedExpr)
	out := buildWorkspaceQuota(hardSamples, usedSamples)
	if hardErr != nil {
		return out, hardErr
	}
	return out, usedErr
}

func (h *Handlers) workspaceQuotaTotal(ctx context.Context, selector map[string][]string) (map[string]QuotaValue, error) {
	selector = selectorWithoutLabels(selector, "storage_type")
	hardExpr := fmt.Sprintf("sum by (resource) (global_workspace_resourcequota_hard%s)", matchers(selector))
	usedExpr := fmt.Sprintf("sum by (resource) (global_workspace_resourcequota_used%s)", matchers(selector))

	hardSamples, hardErr := h.instant(ctx, hardExpr)
	usedSamples, usedErr := h.instant(ctx, usedExpr)
	out := buildQuotaByResource(hardSamples, usedSamples)
	if hardErr != nil {
		return out, hardErr
	}
	return out, usedErr
}

func buildWorkspaceQuota(hardSamples, usedSamples []prometheus.Sample) map[string]map[string]QuotaValue {
	type values struct {
		used float64
		hard float64
	}
	acc := map[string]map[string]*values{}
	ensure := func(key, resource string) *values {
		if key == "" || resource == "" {
			return nil
		}
		if acc[key] == nil {
			acc[key] = map[string]*values{}
		}
		if acc[key][resource] == nil {
			acc[key][resource] = &values{}
		}
		return acc[key][resource]
	}
	for _, s := range hardSamples {
		key := workspaceQuotaKey(s.Metric["fleet"], s.Metric["workspace"])
		if v := ensure(key, s.Metric["resource"]); v != nil {
			v.hard += s.Value
		}
	}
	for _, s := range usedSamples {
		key := workspaceQuotaKey(s.Metric["fleet"], s.Metric["workspace"])
		if v := ensure(key, s.Metric["resource"]); v != nil {
			v.used += s.Value
		}
	}

	out := make(map[string]map[string]QuotaValue, len(acc))
	for key, resources := range acc {
		out[key] = make(map[string]QuotaValue, len(resources))
		for resource, v := range resources {
			out[key][resource] = newQuotaValue(v.used, v.hard)
		}
	}
	return out
}

func buildQuotaByResource(hardSamples, usedSamples []prometheus.Sample) map[string]QuotaValue {
	type values struct {
		used float64
		hard float64
	}
	acc := map[string]*values{}
	ensure := func(resource string) *values {
		if resource == "" {
			return nil
		}
		if acc[resource] == nil {
			acc[resource] = &values{}
		}
		return acc[resource]
	}
	for _, s := range hardSamples {
		if v := ensure(s.Metric["resource"]); v != nil {
			v.hard += s.Value
		}
	}
	for _, s := range usedSamples {
		if v := ensure(s.Metric["resource"]); v != nil {
			v.used += s.Value
		}
	}
	out := make(map[string]QuotaValue, len(acc))
	for resource, v := range acc {
		out[resource] = newQuotaValue(v.used, v.hard)
	}
	return out
}
