package handlers

import (
	"fmt"
	"net/http"

	"github.com/Gentleelephant/global-support/global-api-server/internal/response"
)

// EtcdSummary describes the etcd control plane summary.
type EtcdSummary struct {
	Up                   float64 `json:"up"`
	HasLeader            float64 `json:"hasLeader"`
	CommitLatencyP99     float64 `json:"commitLatencyP99"`
	RequestFailuresTotal float64 `json:"requestFailuresTotal"`
}

// APIServerSummary describes the API server control plane summary.
type APIServerSummary struct {
	RequestQPS         float64 `json:"requestQPS"`
	RequestLatencyP99  float64 `json:"requestLatencyP99"`
	RequestErrorsTotal float64 `json:"requestErrorsTotal"`
}

// SchedulerSummary describes the scheduler control plane summary.
type SchedulerSummary struct {
	ScheduleAttemptsTotal float64 `json:"scheduleAttemptsTotal"`
	ScheduleLatencyP99    float64 `json:"scheduleLatencyP99"`
	ScheduleFailuresTotal float64 `json:"scheduleFailuresTotal"`
}

// ControlPlaneResponse is the response for ControlPlaneOverview.
type ControlPlaneResponse struct {
	response.Base
	Etcd      EtcdSummary      `json:"etcd"`
	APIServer APIServerSummary `json:"apiserver"`
	Scheduler SchedulerSummary `json:"scheduler"`
	UpdatedAt int64            `json:"updatedAt"`
}

// ControlPlaneOverview returns etcd, API server, and scheduler summaries.
func (h *Handlers) ControlPlaneOverview(w http.ResponseWriter, r *http.Request) {
	region := h.regionFromRequest(r)
	if !requireRegionAccess(w, r, region) {
		return
	}
	ctx := r.Context()
	base := response.OKBase()

	m := map[string]string{"region": region}
	params := parseParams(r)
	if params.zone != "" {
		m["zone"] = params.zone
	}
	if params.cluster != "" {
		m["cluster"] = params.cluster
	}
	cp := ControlPlaneResponse{}

	queries := []struct {
		expr   string
		target *float64
	}{
		{fmt.Sprintf("sum(global_etcd_up%s)", matchers(m)), &cp.Etcd.Up},
		{fmt.Sprintf("sum(global_etcd_has_leader%s)", matchers(m)), &cp.Etcd.HasLeader},
		{fmt.Sprintf("avg(global_etcd_backend_commit_duration_seconds_p99%s)", matchers(m)), &cp.Etcd.CommitLatencyP99},
		{fmt.Sprintf("sum(global_etcd_request_failures_total%s)", matchers(m)), &cp.Etcd.RequestFailuresTotal},
		{fmt.Sprintf("sum(global_apiserver_request_qps%s)", matchers(m)), &cp.APIServer.RequestQPS},
		{fmt.Sprintf("avg(global_apiserver_request_duration_seconds_p99%s)", matchers(m)), &cp.APIServer.RequestLatencyP99},
		{fmt.Sprintf("sum(global_apiserver_request_errors_total%s)", matchers(m)), &cp.APIServer.RequestErrorsTotal},
		{fmt.Sprintf("sum(global_scheduler_schedule_attempts_total%s)", matchers(m)), &cp.Scheduler.ScheduleAttemptsTotal},
		{fmt.Sprintf("avg(global_scheduler_e2e_scheduling_duration_seconds_p99%s)", matchers(m)), &cp.Scheduler.ScheduleLatencyP99},
		{fmt.Sprintf("sum(global_scheduler_schedule_failures_total%s)", matchers(m)), &cp.Scheduler.ScheduleFailuresTotal},
	}

	var lastErr error
	for _, q := range queries {
		samples, err := h.instant(ctx, q.expr)
		if err != nil {
			lastErr = err
			continue
		}
		*q.target = firstValue(samples)
	}
	if lastErr != nil {
		base.Status = response.StatusAdapterFailure
		base.Message = lastErr.Error()
	}
	cp.Base = base
	cp.UpdatedAt = base.UpdatedAt

	response.JSON(w, http.StatusOK, cp)
}
