package huesdk

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
)

// cloudDiscoveryURL is the Philips Hue N-UPnP bridge discovery endpoint.
// It is backed by a publicly-trusted TLS certificate, unlike a bridge's
// own local HTTPS endpoint.
const cloudDiscoveryURL = "https://discovery.meethue.com"

type cloudDiscoveryEntry struct {
	ID                string `json:"id"`
	InternalIPAddress string `json:"internalipaddress"`
	Port              int    `json:"port,omitempty"`
}

// DiscoverCloud queries the discovery.meethue.com endpoint for bridges
// associated with the caller's public IP address. It requires internet
// access and only finds bridges that have registered themselves with
// Philips Hue's cloud service. It returns an empty slice, not an error, if
// no bridges are found.
func DiscoverCloud(ctx context.Context) ([]DiscoveredBridge, error) {
	return discoverCloud(ctx, http.DefaultClient, cloudDiscoveryURL)
}

// discoverCloud is the injectable implementation behind DiscoverCloud,
// used directly by tests to point at an httptest.Server instead of the
// real endpoint.
func discoverCloud(ctx context.Context, hc *http.Client, url string) ([]DiscoveredBridge, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("huesdk: build cloud discovery request: %w", err)
	}

	resp, err := hc.Do(req)
	if err != nil {
		return nil, fmt.Errorf("huesdk: cloud discovery request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("huesdk: cloud discovery: %w", &APIError{StatusCode: resp.StatusCode})
	}

	var entries []cloudDiscoveryEntry
	if err := json.NewDecoder(resp.Body).Decode(&entries); err != nil {
		return nil, fmt.Errorf("huesdk: decode cloud discovery response: %w", err)
	}

	bridges := make([]DiscoveredBridge, len(entries))
	for i, e := range entries {
		port := e.Port
		if port == 0 {
			port = 443
		}
		bridges[i] = DiscoveredBridge{ID: e.ID, IP: e.InternalIPAddress, Port: port}
	}
	return bridges, nil
}
