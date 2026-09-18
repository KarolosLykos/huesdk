package huesdk

import (
	"context"
	"fmt"
	"net/http"
)

// ApplicationID retrieves this application's hue-application-id, by
// performing a GET on /auth/v1 using the Client's configured application
// key. This id is required as the DTLS PSK identity when opening an
// Entertainment stream (see DialEntertainmentStream) — it is distinct
// from the application key itself.
func (c *Client) ApplicationID(ctx context.Context) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL()+"/auth/v1", nil)
	if err != nil {
		return "", fmt.Errorf("huesdk: build request: %w", err)
	}
	if c.appKey != "" {
		req.Header.Set("hue-application-key", c.appKey)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("huesdk: request GET /auth/v1: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", fmt.Errorf("huesdk: request GET /auth/v1: %w", &APIError{StatusCode: resp.StatusCode})
	}

	id := resp.Header.Get("hue-application-id")
	if id == "" {
		return "", fmt.Errorf("huesdk: GET /auth/v1: %w", &APIError{Description: "response missing hue-application-id header"})
	}
	return id, nil
}
