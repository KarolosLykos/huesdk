package huesdk

import (
	"context"
	"fmt"
	"net/http"
)

// PowerOutputConfiguration represents a CLIP v2
// "power_output_configuration" resource: the output mode of a device
// with a configurable power output (e.g. a smart plug's socket).
type PowerOutputConfiguration struct {
	ID         string      `json:"id"`
	IDV1       string      `json:"id_v1,omitempty"`
	Owner      ResourceRef `json:"owner"`
	OutputMode *struct {
		Status string `json:"status,omitempty"`
		// Mode is "controllable" or "always_on".
		Mode       string   `json:"mode,omitempty"`
		ModeValues []string `json:"mode_values,omitempty"`
	} `json:"output_mode,omitempty"`
	LinkedServices []ResourceRef `json:"linked_services"`
	Type           string        `json:"type,omitempty"`
}

// PowerOutputModeUpdate sets a device's power output mode.
type PowerOutputModeUpdate struct {
	// Mode is "controllable" or "always_on".
	Mode string `json:"mode"`
}

// PowerOutputConfigurationUpdate specifies changes to apply via
// UpdatePowerOutputConfiguration. Only non-nil fields are sent to the
// bridge.
type PowerOutputConfigurationUpdate struct {
	OutputMode *PowerOutputModeUpdate `json:"output_mode,omitempty"`
}

// GetPowerOutputConfigurations returns all power_output_configuration
// resources on the bridge.
func (c *Client) GetPowerOutputConfigurations(ctx context.Context) ([]PowerOutputConfiguration, error) {
	env, err := doJSON[PowerOutputConfiguration](ctx, c, http.MethodGet, "/clip/v2/resource/power_output_configuration", nil)
	if err != nil {
		return nil, err
	}
	return env.Data, nil
}

// GetPowerOutputConfiguration returns the power_output_configuration
// resource with the given resource ID. It returns ErrNotFound if no
// power_output_configuration with that ID exists.
func (c *Client) GetPowerOutputConfiguration(ctx context.Context, id string) (*PowerOutputConfiguration, error) {
	env, err := doJSON[PowerOutputConfiguration](ctx, c, http.MethodGet, "/clip/v2/resource/power_output_configuration/"+id, nil)
	if err != nil {
		return nil, err
	}
	if len(env.Data) == 0 {
		return nil, fmt.Errorf("huesdk: power_output_configuration %q: %w", id, ErrNotFound)
	}
	return &env.Data[0], nil
}

// UpdatePowerOutputConfiguration applies update to the
// power_output_configuration resource with the given resource ID.
func (c *Client) UpdatePowerOutputConfiguration(ctx context.Context, id string, update PowerOutputConfigurationUpdate) (ResourceRef, error) {
	return mutate(ctx, c, http.MethodPut, "/clip/v2/resource/power_output_configuration/"+id, update)
}
