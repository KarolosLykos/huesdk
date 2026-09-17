package huesdk

import (
	"context"
	"fmt"
	"net/http"
)

// ProductData describes a device's hardware/firmware identity.
type ProductData struct {
	ModelID              string `json:"model_id"`
	ManufacturerName     string `json:"manufacturer_name"`
	ProductName          string `json:"product_name"`
	ProductArchetype     string `json:"product_archetype,omitempty"`
	Certified            bool   `json:"certified"`
	SoftwareVersion      string `json:"software_version,omitempty"`
	HardwarePlatformType string `json:"hardware_platform_type,omitempty"`
}

// Device represents a CLIP v2 "device" resource: a physical piece of Hue
// hardware (e.g. a bulb, a bridge, a sensor), as opposed to the logical
// services it exposes (e.g. a "light" service on a bulb device).
type Device struct {
	ID          string      `json:"id"`
	IDV1        string      `json:"id_v1,omitempty"`
	Owner       ResourceRef `json:"owner,omitempty"`
	ProductData ProductData `json:"product_data"`
	Metadata    Metadata    `json:"metadata"`
	// Services references the resources (e.g. light, button) this device
	// provides control and state for.
	Services []ResourceRef `json:"services,omitempty"`
	Type     string        `json:"type,omitempty"`
}

// DeviceMetadataUpdate renames a device and/or changes its archetype icon.
type DeviceMetadataUpdate struct {
	Name      string `json:"name,omitempty"`
	Archetype string `json:"archetype,omitempty"`
}

// DeviceIdentify triggers a device's visual identification sequence
// (blinking/breathing) when Action is "identify".
type DeviceIdentify struct {
	Action string `json:"action"`
}

// DeviceUpdate specifies changes to apply to a device via UpdateDevice.
// Only non-nil fields are sent to the bridge.
type DeviceUpdate struct {
	Metadata *DeviceMetadataUpdate `json:"metadata,omitempty"`
	Identify *DeviceIdentify       `json:"identify,omitempty"`
}

// GetDevices returns all devices on the bridge.
func (c *Client) GetDevices(ctx context.Context) ([]Device, error) {
	env, err := doJSON[Device](ctx, c, http.MethodGet, "/clip/v2/resource/device", nil)
	if err != nil {
		return nil, err
	}
	return env.Data, nil
}

// GetDevice returns the device with the given resource ID. It returns
// ErrNotFound if no device with that ID exists.
func (c *Client) GetDevice(ctx context.Context, id string) (*Device, error) {
	env, err := doJSON[Device](ctx, c, http.MethodGet, "/clip/v2/resource/device/"+id, nil)
	if err != nil {
		return nil, err
	}
	if len(env.Data) == 0 {
		return nil, fmt.Errorf("huesdk: device %q: %w", id, ErrNotFound)
	}
	return &env.Data[0], nil
}

// UpdateDevice applies update to the device with the given resource ID.
func (c *Client) UpdateDevice(ctx context.Context, id string, update DeviceUpdate) (ResourceRef, error) {
	return mutate(ctx, c, http.MethodPut, "/clip/v2/resource/device/"+id, update)
}

// DeleteDevice removes the device with the given resource ID from the
// bridge (deregisters it; does not factory-reset the physical hardware).
func (c *Client) DeleteDevice(ctx context.Context, id string) (ResourceRef, error) {
	return mutate(ctx, c, http.MethodDelete, "/clip/v2/resource/device/"+id, nil)
}
