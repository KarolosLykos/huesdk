package huesdk

import (
	"context"
	"fmt"
	"net/http"
)

// DevicePower represents a CLIP v2 "device_power" resource: battery
// status for a battery-powered device. Like Bridge, its PUT body only
// accepts a `type` field re-asserting "device_power" — there is no
// actual mutable state, so no Update method is implemented.
type DevicePower struct {
	ID         string      `json:"id"`
	IDV1       string      `json:"id_v1,omitempty"`
	Owner      ResourceRef `json:"owner"`
	PowerState struct {
		// BatteryState is one of: normal, low, critical.
		BatteryState string `json:"battery_state,omitempty"`
		BatteryLevel *int   `json:"battery_level,omitempty"`
	} `json:"power_state"`
	Type string `json:"type,omitempty"`
}

// GetDevicePowers returns all device_power resources on the bridge.
func (c *Client) GetDevicePowers(ctx context.Context) ([]DevicePower, error) {
	env, err := doJSON[DevicePower](ctx, c, http.MethodGet, "/clip/v2/resource/device_power", nil)
	if err != nil {
		return nil, err
	}
	return env.Data, nil
}

// GetDevicePower returns the device_power resource with the given
// resource ID. It returns ErrNotFound if no device_power with that ID
// exists.
func (c *Client) GetDevicePower(ctx context.Context, id string) (*DevicePower, error) {
	env, err := doJSON[DevicePower](ctx, c, http.MethodGet, "/clip/v2/resource/device_power/"+id, nil)
	if err != nil {
		return nil, err
	}
	if len(env.Data) == 0 {
		return nil, fmt.Errorf("huesdk: device_power %q: %w", id, ErrNotFound)
	}
	return &env.Data[0], nil
}
