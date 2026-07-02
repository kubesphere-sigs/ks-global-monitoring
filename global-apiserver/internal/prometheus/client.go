// Package prometheus defines the Global Prometheus query client contract.
package prometheus

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/Gentleelephant/global-support/global-apiserver/internal/config"
)

// client is the production Prometheus query client.
type client struct {
	baseURL string
	timeout time.Duration
	http    *http.Client
}

// NewClient returns a Client backed by Global Prometheus configured in cfg.
func NewClient(cfg *config.Config) (Client, error) {
	base := strings.TrimRight(cfg.PrometheusURL, "/")
	if base == "" {
		return nil, fmt.Errorf("prometheus client: prometheus_url is required")
	}
	httpClient := &http.Client{}
	if cfg.PrometheusCAFile != "" {
		caCert, err := os.ReadFile(cfg.PrometheusCAFile)
		if err != nil {
			return nil, fmt.Errorf("prometheus client: read CA file %s: %w", cfg.PrometheusCAFile, err)
		}
		caCertPool := x509.NewCertPool()
		if !caCertPool.AppendCertsFromPEM(caCert) {
			return nil, fmt.Errorf("prometheus client: failed to parse CA file %s", cfg.PrometheusCAFile)
		}
		httpClient.Transport = &http.Transport{
			TLSClientConfig: &tls.Config{
				RootCAs:    caCertPool,
				MinVersion: tls.VersionTLS12,
			},
		}
	}

	if cfg.QueryTimeout > 0 {
		httpClient.Timeout = cfg.QueryTimeout
	}
	return &client{
		baseURL: base,
		timeout: cfg.QueryTimeout,
		http:    httpClient,
	}, nil
}

// apiResponse is the top-level JSON envelope returned by Prometheus.
type apiResponse struct {
	Status string          `json:"status"`
	Data   json.RawMessage `json:"data"`
	Error  string          `json:"error,omitempty"`
	Errors []string        `json:"errors,omitempty"`
}

type apiData struct {
	ResultType string          `json:"resultType"`
	Result     json.RawMessage `json:"result"`
}

type apiVectorResult struct {
	Metric map[string]string `json:"metric"`
	Value  [2]any            `json:"value"`
}

type apiMatrixResult struct {
	Metric map[string]string `json:"metric"`
	Values [][2]any          `json:"values"`
}

func parseFloat(v any) (float64, error) {
	var (
		value float64
		err   error
	)
	switch x := v.(type) {
	case string:
		value, err = strconv.ParseFloat(x, 64)
	case float64:
		value = x
	case json.Number:
		value, err = x.Float64()
	default:
		value, err = strconv.ParseFloat(fmt.Sprintf("%v", v), 64)
	}
	if err != nil {
		return 0, err
	}
	if math.IsNaN(value) || math.IsInf(value, 0) {
		return 0, nil
	}
	return value, nil
}

func parseTimestamp(v any) (time.Time, error) {
	switch x := v.(type) {
	case float64:
		return time.Unix(int64(x), 0), nil
	case string:
		f, err := strconv.ParseFloat(x, 64)
		if err != nil {
			return time.Time{}, err
		}
		return time.Unix(int64(f), 0), nil
	case json.Number:
		f, err := x.Float64()
		if err != nil {
			return time.Time{}, err
		}
		return time.Unix(int64(f), 0), nil
	default:
		return time.Time{}, fmt.Errorf("unsupported timestamp type %T", v)
	}
}

func (c *client) do(ctx context.Context, path string, params url.Values) (*apiResponse, error) {
	u, err := url.Parse(c.baseURL + path)
	if err != nil {
		return nil, fmt.Errorf("prometheus client: invalid url: %w", err)
	}
	u.RawQuery = params.Encode()

	reqCtx := ctx
	if c.timeout > 0 {
		var cancel context.CancelFunc
		reqCtx, cancel = context.WithTimeout(ctx, c.timeout)
		defer cancel()
	}

	req, err := http.NewRequestWithContext(reqCtx, http.MethodGet, u.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("prometheus client: new request: %w", err)
	}
	req.Header.Set("Accept", "application/json")

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("prometheus client: query %s: %w", path, err)
	}
	defer resp.Body.Close()

	var apiResp apiResponse
	if err := json.NewDecoder(resp.Body).Decode(&apiResp); err != nil {
		return nil, fmt.Errorf("prometheus client: decode response from %s: %w", path, err)
	}

	if resp.StatusCode != http.StatusOK || apiResp.Status != "success" {
		msg := apiResp.Error
		if msg == "" && len(apiResp.Errors) > 0 {
			msg = strings.Join(apiResp.Errors, "; ")
		}
		if msg == "" {
			msg = fmt.Sprintf("unexpected status %q from Prometheus", apiResp.Status)
		}
		return nil, fmt.Errorf("prometheus client: query %s failed (%d): %s", path, resp.StatusCode, msg)
	}

	return &apiResp, nil
}

// InstantQuery performs an instant query.
func (c *client) InstantQuery(ctx context.Context, expr string) ([]Sample, error) {
	return c.InstantQueryAt(ctx, expr, time.Now())
}

// InstantQueryAt performs an instant query at a specific timestamp.
func (c *client) InstantQueryAt(ctx context.Context, expr string, ts time.Time) ([]Sample, error) {
	params := url.Values{}
	params.Set("query", expr)
	params.Set("time", fmt.Sprintf("%d", ts.Unix()))

	apiResp, err := c.do(ctx, "/api/v1/query", params)
	if err != nil {
		return nil, err
	}

	var data apiData
	if err := json.Unmarshal(apiResp.Data, &data); err != nil {
		return nil, fmt.Errorf("prometheus client: unmarshal query data: %w", err)
	}
	if data.ResultType != "vector" {
		return nil, fmt.Errorf("prometheus client: expected vector result, got %q", data.ResultType)
	}

	var raw []apiVectorResult
	if err := json.Unmarshal(data.Result, &raw); err != nil {
		return nil, fmt.Errorf("prometheus client: unmarshal vector: %w", err)
	}

	samples := make([]Sample, 0, len(raw))
	for _, r := range raw {
		ts, err := parseTimestamp(r.Value[0])
		if err != nil {
			return nil, fmt.Errorf("prometheus client: parse sample timestamp %v: %w", r.Value[0], err)
		}
		val, err := parseFloat(r.Value[1])
		if err != nil {
			return nil, fmt.Errorf("prometheus client: parse sample value %v: %w", r.Value[1], err)
		}
		samples = append(samples, Sample{
			Metric:    r.Metric,
			Timestamp: ts,
			Value:     val,
		})
	}
	return samples, nil
}

// RangeQuery performs a range query.
func (c *client) RangeQuery(ctx context.Context, expr string, start, end time.Time, step time.Duration) ([]Series, error) {
	if step <= 0 {
		return nil, fmt.Errorf("prometheus client: step must be positive")
	}
	params := url.Values{}
	params.Set("query", expr)
	params.Set("start", fmt.Sprintf("%d", start.Unix()))
	params.Set("end", fmt.Sprintf("%d", end.Unix()))
	params.Set("step", fmt.Sprintf("%d", int64(step.Seconds())))

	apiResp, err := c.do(ctx, "/api/v1/query_range", params)
	if err != nil {
		return nil, err
	}

	var data apiData
	if err := json.Unmarshal(apiResp.Data, &data); err != nil {
		return nil, fmt.Errorf("prometheus client: unmarshal query range data: %w", err)
	}
	if data.ResultType != "matrix" {
		return nil, fmt.Errorf("prometheus client: expected matrix result, got %q", data.ResultType)
	}

	var raw []apiMatrixResult
	if err := json.Unmarshal(data.Result, &raw); err != nil {
		return nil, fmt.Errorf("prometheus client: unmarshal matrix: %w", err)
	}

	series := make([]Series, 0, len(raw))
	for _, r := range raw {
		points := make([]Point, 0, len(r.Values))
		for _, v := range r.Values {
			ts, err := parseTimestamp(v[0])
			if err != nil {
				return nil, fmt.Errorf("prometheus client: parse point timestamp %v: %w", v[0], err)
			}
			val, err := parseFloat(v[1])
			if err != nil {
				return nil, fmt.Errorf("prometheus client: parse point value %v: %w", v[1], err)
			}
			points = append(points, Point{Timestamp: ts, Value: val})
		}
		series = append(series, Series{
			Metric: r.Metric,
			Points: points,
		})
	}
	return series, nil
}

// LabelValues lists values for a label.
func (c *client) LabelValues(ctx context.Context, label string, matches []string, start, end time.Time) ([]string, error) {
	params := url.Values{}
	params.Set("start", fmt.Sprintf("%d", start.Unix()))
	params.Set("end", fmt.Sprintf("%d", end.Unix()))
	for _, match := range matches {
		params.Add("match[]", match)
	}

	apiResp, err := c.do(ctx, "/api/v1/label/"+url.PathEscape(label)+"/values", params)
	if err != nil {
		return nil, err
	}

	var values []string
	if err := json.Unmarshal(apiResp.Data, &values); err != nil {
		return nil, fmt.Errorf("prometheus client: unmarshal label values: %w", err)
	}
	return values, nil
}

// Series lists series labelsets for the supplied match expressions.
func (c *client) Series(ctx context.Context, matches []string, start, end time.Time) ([]map[string]string, error) {
	params := url.Values{}
	params.Set("start", fmt.Sprintf("%d", start.Unix()))
	params.Set("end", fmt.Sprintf("%d", end.Unix()))
	for _, match := range matches {
		params.Add("match[]", match)
	}

	apiResp, err := c.do(ctx, "/api/v1/series", params)
	if err != nil {
		return nil, err
	}

	var values []map[string]string
	if err := json.Unmarshal(apiResp.Data, &values); err != nil {
		return nil, fmt.Errorf("prometheus client: unmarshal series: %w", err)
	}
	for i := range values {
		delete(values[i], "__name__")
	}
	return values, nil
}
