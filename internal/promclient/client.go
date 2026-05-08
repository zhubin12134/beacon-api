package promclient

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"time"

	"monitorhub/backend/internal/config"
)

type Client struct {
	baseURL    string
	enableProm bool
	httpClient *http.Client
}

func New(cfg config.Config) *Client {
	return &Client{
		baseURL:    cfg.PromURL,
		enableProm: cfg.EnableProm,
		httpClient: &http.Client{Timeout: 8 * time.Second},
	}
}

func (c *Client) QueryInstant(ctx context.Context, promQL string) (float64, error) {
	if !c.enableProm {
		return 0, nil
	}

	values := url.Values{}
	values.Set("query", promQL)
	endpoint := fmt.Sprintf("%s/api/v1/query?%s", c.baseURL, values.Encode())

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return 0, err
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()

	var payload struct {
		Status string `json:"status"`
		Data   struct {
			ResultType string `json:"resultType"`
			Result     []struct {
				Value []interface{} `json:"value"`
			} `json:"result"`
		} `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return 0, err
	}

	if len(payload.Data.Result) == 0 || len(payload.Data.Result[0].Value) < 2 {
		return 0, nil
	}

	raw, ok := payload.Data.Result[0].Value[1].(string)
	if !ok {
		return 0, nil
	}

	var out float64
	_, err = fmt.Sscanf(raw, "%f", &out)
	return out, err
}
