package huesdk

import (
	"context"
	"fmt"
	"net/http"
)

// ZigbeeConnectivity represents a CLIP v2 "zigbee_connectivity"
// resource: Zigbee network connectivity status for a device, and (on
// the bridge's own entry) the network's channel configuration.
type ZigbeeConnectivity struct {
	ID    string      `json:"id"`
	IDV1  string      `json:"id_v1,omitempty"`
	Owner ResourceRef `json:"owner"`
	// Status is one of: connected, disconnected, connectivity_issue, and
	// other bridge-defined values.
	Status     string `json:"status,omitempty"`
	MACAddress string `json:"mac_address,omitempty"`
	Channel    *struct {
		Status string `json:"status,omitempty"`
		// Value is the Zigbee channel, e.g. "channel_11", "channel_15".
		Value string `json:"value,omitempty"`
	} `json:"channel,omitempty"`
	ExtendedPANID string `json:"extended_pan_id,omitempty"`
	Type          string `json:"type,omitempty"`
}

// ZigbeeChannelUpdate sets the Zigbee network channel. This is a
// bridge-wide setting; only the bridge's own zigbee_connectivity
// resource accepts it.
type ZigbeeChannelUpdate struct {
	// Value is the Zigbee channel, e.g. "channel_11", "channel_15",
	// "channel_20", "channel_25".
	Value string `json:"value,omitempty"`
}

// ZigbeeConnectivityUpdate specifies changes to apply via
// UpdateZigbeeConnectivity. Only non-nil fields are sent to the bridge.
type ZigbeeConnectivityUpdate struct {
	Channel *ZigbeeChannelUpdate `json:"channel,omitempty"`
}

// GetZigbeeConnectivities returns all zigbee_connectivity resources on
// the bridge.
func (c *Client) GetZigbeeConnectivities(ctx context.Context) ([]ZigbeeConnectivity, error) {
	env, err := doJSON[ZigbeeConnectivity](ctx, c, http.MethodGet, "/clip/v2/resource/zigbee_connectivity", nil)
	if err != nil {
		return nil, err
	}
	return env.Data, nil
}

// GetZigbeeConnectivity returns the zigbee_connectivity resource with
// the given resource ID. It returns ErrNotFound if no
// zigbee_connectivity with that ID exists.
func (c *Client) GetZigbeeConnectivity(ctx context.Context, id string) (*ZigbeeConnectivity, error) {
	env, err := doJSON[ZigbeeConnectivity](ctx, c, http.MethodGet, "/clip/v2/resource/zigbee_connectivity/"+id, nil)
	if err != nil {
		return nil, err
	}
	if len(env.Data) == 0 {
		return nil, fmt.Errorf("huesdk: zigbee_connectivity %q: %w", id, ErrNotFound)
	}
	return &env.Data[0], nil
}

// UpdateZigbeeConnectivity applies update to the zigbee_connectivity
// resource with the given resource ID.
func (c *Client) UpdateZigbeeConnectivity(ctx context.Context, id string, update ZigbeeConnectivityUpdate) (ResourceRef, error) {
	return mutate(ctx, c, http.MethodPut, "/clip/v2/resource/zigbee_connectivity/"+id, update)
}
