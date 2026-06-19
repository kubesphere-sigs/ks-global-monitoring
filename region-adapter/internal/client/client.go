// Package client implements the Region Adapter Prometheus query client.
//
// It calls the Region unified monitoring query layer (validated as
// Whizard/Thanos-compatible Prometheus HTTP API) and returns neutral samples
// for the transformer.
package client

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"github.com/Gentleelephant/global-support/region-adapter/internal/model"
)

// Client queries the Region unified monitoring query layer.
type Client struct {
	baseURL string
	http    *http.Client
}

// New creates a Client for the given Prometheus/Thanos-compatible base URL and timeout.
func New(baseURL string, timeout time.Duration) *Client {
	return &Client{
		baseURL: baseURL,
		http:    &http.Client{Timeout: timeout},
	}
}

// Query performs an instant query and returns MetricSamples.
func (c *Client) Query(ctx context.Context, expr string) ([]model.MetricSample, error) {
	u, err := url.Parse(c.baseURL + "/api/v1/query")
	if err != nil {
		return nil, fmt.Errorf("client: parse url: %w", err)
	}
	q := u.Query()
	q.Set("query", expr)
	q.Set("time", fmt.Sprintf("%d", time.Now().Unix()))
	u.RawQuery = q.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("client: build request: %w", err)
	}

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("client: do request: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("client: read body: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("client: unexpected status %d: %s", resp.StatusCode, string(body))
	}

	var promResp prometheusResponse
	if err := json.Unmarshal(body, &promResp); err != nil {
		return nil, fmt.Errorf("client: decode response: %w", err)
	}
	if promResp.Status != "success" {
		return nil, fmt.Errorf("client: query failed: %s", promResp.Error)
	}

	return decodeVector(promResp.Data.Result)
}

// prometheusResponse mirrors the Prometheus instant-query JSON envelope.
type prometheusResponse struct {
	Status    string         `json:"status"`
	Data      prometheusData `json:"data"`
	Error     string         `json:"error,omitempty"`
	ErrorType string         `json:"errorType,omitempty"`
}

type prometheusData struct {
	ResultType string          `json:"resultType"`
	Result     json.RawMessage `json:"result"`
}

// promVectorSample is one instant-vector sample from Prometheus.
type promVectorSample struct {
	Metric map[string]string `json:"metric"`
	Value  json.RawMessage   `json:"value"`
}

func decodeVector(raw json.RawMessage) ([]model.MetricSample, error) {
	var samples []promVectorSample
	if err := json.Unmarshal(raw, &samples); err != nil {
		return nil, fmt.Errorf("decode vector: %w", err)
	}

	out := make([]model.MetricSample, 0, len(samples))
	for _, s := range samples {
		name := s.Metric["__name__"]
		delete(s.Metric, "__name__")

		value, err := decodeVectorValue(s.Value)
		if err != nil {
			continue
		}

		out = append(out, model.MetricSample{
			Name:   name,
			Labels: s.Metric,
			Value:  value,
		})
	}
	return out, nil
}

func decodeVectorValue(raw json.RawMessage) (float64, error) {
	var value []interface{}
	if err := json.Unmarshal(raw, &value); err != nil {
		return 0, err
	}
	if len(value) < 2 {
		return 0, fmt.Errorf("vector value missing numeric sample")
	}
	valStr, ok := value[1].(string)
	if !ok {
		return 0, fmt.Errorf("vector value is not numeric string")
	}
	valueFloat, err := strconv.ParseFloat(valStr, 64)
	if err != nil {
		return 0, err
	}
	if math.IsNaN(valueFloat) || math.IsInf(valueFloat, 0) {
		return 0, nil
	}
	return valueFloat, nil
}
