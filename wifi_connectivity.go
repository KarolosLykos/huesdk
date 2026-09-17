package huesdk

import (
	"context"
	"fmt"
	"net/http"
)

// WifiConnectivity represents a CLIP v2 "wifi_connectivity" resource:
// the bridge's Wi-Fi connection status. Like Bridge, its PUT body only
// accepts a `type` field re-asserting "wifi_connectivity" — there is no
// actual mutable state, so no Update method is implemented.
type WifiConnectivity struct {
	ID      string `json:"id"`
	IDV1    string `json:"id_v1,omitempty"`
	Status  string `json:"status,omitempty"` // "connected" or "disconnected"
	HasSSID bool   `json:"has_ssid"`
	Type    string `json:"type,omitempty"`
}

// GetWifiConnectivities returns all wifi_connectivity resources on the
// bridge.
func (c *Client) GetWifiConnectivities(ctx context.Context) ([]WifiConnectivity, error) {
	env, err := doJSON[WifiConnectivity](ctx, c, http.MethodGet, "/clip/v2/resource/wifi_connectivity", nil)
	if err != nil {
		return nil, err
	}
	return env.Data, nil
}

// GetWifiConnectivity returns the wifi_connectivity resource with the
// given resource ID. It returns ErrNotFound if no wifi_connectivity with
// that ID exists.
func (c *Client) GetWifiConnectivity(ctx context.Context, id string) (*WifiConnectivity, error) {
	env, err := doJSON[WifiConnectivity](ctx, c, http.MethodGet, "/clip/v2/resource/wifi_connectivity/"+id, nil)
	if err != nil {
		return nil, err
	}
	if len(env.Data) == 0 {
		return nil, fmt.Errorf("huesdk: wifi_connectivity %q: %w", id, ErrNotFound)
	}
	return &env.Data[0], nil
}
