package prometheus

import (
	"context"
	"fmt"
	"sync"
	"time"
)

// MockClient is a test double for Client.
type MockClient struct {
	mu sync.Mutex

	InstantResponse []Sample
	InstantErr      error
	InstantResults  map[string][]Sample
	InstantErrors   map[string]error

	RangeResponse []Series
	RangeErr      error
	RangeResults  map[string][]Series

	LabelValuesResponse []string
	LabelValuesErr      error
	SeriesResponse      []map[string]string
	SeriesErr           error

	InstantCalls     []string
	InstantAtCalls   []string
	RangeCalls       []string
	LabelValuesCalls []string
	SeriesCalls      []string
}

var _ Client = (*MockClient)(nil)

// InstantQuery records the call and returns the configured response.
func (m *MockClient) InstantQuery(ctx context.Context, expr string) ([]Sample, error) {
	return m.InstantQueryAt(ctx, expr, time.Now())
}

// InstantQueryAt records the call and returns the configured response.
func (m *MockClient) InstantQueryAt(_ context.Context, expr string, ts time.Time) ([]Sample, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.InstantCalls = append(m.InstantCalls, expr)
	m.InstantAtCalls = append(m.InstantAtCalls, fmt.Sprintf("%s|%d", expr, ts.Unix()))
	if m.InstantErr != nil {
		return nil, m.InstantErr
	}
	if m.InstantErrors != nil {
		if err, ok := m.InstantErrors[expr]; ok {
			return nil, err
		}
	}
	if m.InstantResults != nil {
		if res, ok := m.InstantResults[expr]; ok {
			return res, nil
		}
	}
	return m.InstantResponse, nil
}

// RangeQuery records the call and returns the configured response.
func (m *MockClient) RangeQuery(ctx context.Context, expr string, start, end time.Time, step time.Duration) ([]Series, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.RangeCalls = append(m.RangeCalls, expr)
	if m.RangeErr != nil {
		return nil, m.RangeErr
	}
	if m.RangeResults != nil {
		key := fmt.Sprintf("%s|%s|%s|%s", expr, start.Format(time.RFC3339), end.Format(time.RFC3339), step)
		if res, ok := m.RangeResults[key]; ok {
			return res, nil
		}
	}
	return m.RangeResponse, nil
}

// LabelValues records the call and returns the configured response.
func (m *MockClient) LabelValues(_ context.Context, label string, matches []string, start, end time.Time) ([]string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.LabelValuesCalls = append(m.LabelValuesCalls, fmt.Sprintf("%s|%v|%s|%s", label, matches, start.Format(time.RFC3339), end.Format(time.RFC3339)))
	if m.LabelValuesErr != nil {
		return nil, m.LabelValuesErr
	}
	return append([]string(nil), m.LabelValuesResponse...), nil
}

// Series records the call and returns the configured response.
func (m *MockClient) Series(_ context.Context, matches []string, start, end time.Time) ([]map[string]string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.SeriesCalls = append(m.SeriesCalls, fmt.Sprintf("%v|%s|%s", matches, start.Format(time.RFC3339), end.Format(time.RFC3339)))
	if m.SeriesErr != nil {
		return nil, m.SeriesErr
	}
	return append([]map[string]string(nil), m.SeriesResponse...), nil
}
