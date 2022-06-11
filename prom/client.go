// Package prom is a minimal client for the Prometheus HTTP query API.
// Only instant queries are supported.
package prom

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"time"
)

// Client queries a single Prometheus server.
type Client struct {
	BaseURL string
	HTTP    *http.Client
}

// NewClient returns a client with a 10s request timeout.
func NewClient(baseURL string) *Client {
	return &Client{
		BaseURL: baseURL,
		HTTP:    &http.Client{Timeout: 10 * time.Second},
	}
}

// queryResponse is the part of /api/v1/query response we care about.
type queryResponse struct {
	Status string `json:"status"`
	Error  string `json:"error"`
	Data   struct {
		ResultType string `json:"resultType"`
		Result     []struct {
			Metric map[string]string `json:"metric"`
			Value  [2]interface{}    `json:"value"` // [unix timestamp, "value"]
		} `json:"result"`
	} `json:"data"`
}

// QueryScalar runs an instant query and returns the value of the first sample.
// The query is expected to return a single series, e.g. a sum(...).
func (c *Client) QueryScalar(ctx context.Context, query string) (float64, error) {
	u := c.BaseURL + "/api/v1/query?query=" + url.QueryEscape(query)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return 0, err
	}
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()

	var qr queryResponse
	if err := json.NewDecoder(resp.Body).Decode(&qr); err != nil {
		return 0, fmt.Errorf("decode response (HTTP %d): %w", resp.StatusCode, err)
	}
	if qr.Status != "success" {
		return 0, fmt.Errorf("query failed: %s", qr.Error)
	}
	if len(qr.Data.Result) == 0 {
		return 0, fmt.Errorf("empty result for query %q", query)
	}
	s, ok := qr.Data.Result[0].Value[1].(string)
	if !ok {
		return 0, fmt.Errorf("unexpected value type %T", qr.Data.Result[0].Value[1])
	}
	return strconv.ParseFloat(s, 64)
}
