package huesdk

import (
	"context"
	"fmt"
	"net/http"
)

// ZigbeeDeviceDiscovery represents a CLIP v2 "zigbee_device_discovery"
// resource: the bridge's Zigbee commissioning (new-device search) state.
type ZigbeeDeviceDiscovery struct {
	ID    string      `json:"id"`
	IDV1  string      `json:"id_v1,omitempty"`
	Owner ResourceRef `json:"owner"`
	// Status is "active" or "ready".
	Status string `json:"status,omitempty"`
	Type   string `json:"type,omitempty"`
}

// ZigbeeDeviceSearchAction starts a Zigbee device search.
type ZigbeeDeviceSearchAction struct {
	// ActionType is "search" or "search_allow_default_link_key".
	ActionType string `json:"action_type"`
}

// ZigbeeDeviceDiscoveryUpdate triggers a Zigbee device search via
// SearchForZigbeeDevices.
type ZigbeeDeviceDiscoveryUpdate struct {
	Action ZigbeeDeviceSearchAction `json:"action"`
}

// GetZigbeeDeviceDiscoveries returns all zigbee_device_discovery
// resources on the bridge.
func (c *Client) GetZigbeeDeviceDiscoveries(ctx context.Context) ([]ZigbeeDeviceDiscovery, error) {
	env, err := doJSON[ZigbeeDeviceDiscovery](ctx, c, http.MethodGet, "/clip/v2/resource/zigbee_device_discovery", nil)
	if err != nil {
		return nil, err
	}
	return env.Data, nil
}

// GetZigbeeDeviceDiscovery returns the zigbee_device_discovery resource
// with the given resource ID. It returns ErrNotFound if no
// zigbee_device_discovery with that ID exists.
func (c *Client) GetZigbeeDeviceDiscovery(ctx context.Context, id string) (*ZigbeeDeviceDiscovery, error) {
	env, err := doJSON[ZigbeeDeviceDiscovery](ctx, c, http.MethodGet, "/clip/v2/resource/zigbee_device_discovery/"+id, nil)
	if err != nil {
		return nil, err
	}
	if len(env.Data) == 0 {
		return nil, fmt.Errorf("huesdk: zigbee_device_discovery %q: %w", id, ErrNotFound)
	}
	return &env.Data[0], nil
}

// SearchForZigbeeDevices starts a Zigbee device search on the
// zigbee_device_discovery resource with the given resource ID, putting
// the bridge into commissioning mode so new Zigbee devices can join.
func (c *Client) SearchForZigbeeDevices(ctx context.Context, id string, action ZigbeeDeviceSearchAction) (ResourceRef, error) {
	return mutate(ctx, c, http.MethodPut, "/clip/v2/resource/zigbee_device_discovery/"+id, ZigbeeDeviceDiscoveryUpdate{Action: action})
}
