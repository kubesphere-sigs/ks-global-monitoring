package prometheus

import (
	"context"
	"time"
)

// MockClient is a test double for Client.
type MockClient struct {
	InstantResponse []Sample
	InstantErr      error
	RangeResponse   []Series
	RangeErr        error
	InstantCalls    []string
	RangeCalls      []string
}

var _ Client = (*MockClient)(nil)

// InstantQuery records the call and returns the configured response.
func (m *MockClient) InstantQuery(ctx context.Context, expr string) ([]Sample, error) {
	m.InstantCalls = append(m.InstantCalls, expr)
	if m.InstantErr != nil {
		return nil, m.InstantErr
	}
	return m.InstantResponse, nil
}

// RangeQuery records the call and returns the configured response.
func (m *MockClient) RangeQuery(ctx context.Context, expr string, start, end time.Time, step time.Duration) ([]Series, error) {
	m.RangeCalls = append(m.RangeCalls, expr)
	if m.RangeErr != nil {
		return nil, m.RangeErr
	}
	return m.RangeResponse, nil
}
