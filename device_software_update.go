package huesdk

import (
	"context"
	"fmt"
	"net/http"
)

// DeviceSoftwareUpdate represents a CLIP v2 "device_software_update"
// resource: firmware update status for a device. Like Bridge, its PUT
// body only accepts a `type` field re-asserting
// "device_software_update" — there is no actual mutable state, so no
// Update method is implemented.
type DeviceSoftwareUpdate struct {
	ID    string      `json:"id"`
	IDV1  string      `json:"id_v1,omitempty"`
	Owner ResourceRef `json:"owner"`
	// State is one of: no_update, update_pending, ready_to_install, and
	// other bridge-defined values.
	State    string   `json:"state,omitempty"`
	Problems []string `json:"problems,omitempty"`
	Type     string   `json:"type,omitempty"`
}

// GetDeviceSoftwareUpdates returns all device_software_update resources
// on the bridge.
func (c *Client) GetDeviceSoftwareUpdates(ctx context.Context) ([]DeviceSoftwareUpdate, error) {
	env, err := doJSON[DeviceSoftwareUpdate](ctx, c, http.MethodGet, "/clip/v2/resource/device_software_update", nil)
	if err != nil {
		return nil, err
	}
	return env.Data, nil
}

// GetDeviceSoftwareUpdate returns the device_software_update resource
// with the given resource ID. It returns ErrNotFound if no
// device_software_update with that ID exists.
func (c *Client) GetDeviceSoftwareUpdate(ctx context.Context, id string) (*DeviceSoftwareUpdate, error) {
	env, err := doJSON[DeviceSoftwareUpdate](ctx, c, http.MethodGet, "/clip/v2/resource/device_software_update/"+id, nil)
	if err != nil {
		return nil, err
	}
	if len(env.Data) == 0 {
		return nil, fmt.Errorf("huesdk: device_software_update %q: %w", id, ErrNotFound)
	}
	return &env.Data[0], nil
}
