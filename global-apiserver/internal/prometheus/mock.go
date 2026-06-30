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

	RangeResponse []Series
	RangeErr      error
	RangeResults  map[string][]Series

	InstantCalls []string
	RangeCalls   []string
}

var _ Client = (*MockClient)(nil)

// InstantQuery records the call and returns the configured response.
func (m *MockClient) InstantQuery(ctx context.Context, expr string) ([]Sample, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.InstantCalls = append(m.InstantCalls, expr)
	if m.InstantErr != nil {
		return nil, m.InstantErr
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
