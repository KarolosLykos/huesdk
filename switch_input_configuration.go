package huesdk

import (
	"context"
	"fmt"
	"net/http"
)

// SwitchInputConfiguration represents a CLIP v2
// "switch_input_configuration" resource: the button-layout mode of a
// configurable switch device (e.g. the Hue Wall Switch Module).
type SwitchInputConfiguration struct {
	ID         string      `json:"id"`
	IDV1       string      `json:"id_v1,omitempty"`
	Owner      ResourceRef `json:"owner"`
	SwitchMode *struct {
		Status string `json:"status,omitempty"`
		// Mode is one of: switch_single_rocker,
		// switch_single_pushbutton, switch_dual_rocker, and other
		// bridge-defined values.
		Mode       string   `json:"mode,omitempty"`
		ModeValues []string `json:"mode_values,omitempty"`
	} `json:"switch_mode,omitempty"`
	LinkedServices []ResourceRef `json:"linked_services"`
	Type           string        `json:"type,omitempty"`
}

// SwitchModeUpdate sets a switch device's button-layout mode.
type SwitchModeUpdate struct {
	Mode string `json:"mode"`
}

// SwitchInputConfigurationUpdate specifies changes to apply via
// UpdateSwitchInputConfiguration. Only non-nil fields are sent to the
// bridge.
type SwitchInputConfigurationUpdate struct {
	SwitchMode *SwitchModeUpdate `json:"switch_mode,omitempty"`
}

// GetSwitchInputConfigurations returns all switch_input_configuration
// resources on the bridge.
func (c *Client) GetSwitchInputConfigurations(ctx context.Context) ([]SwitchInputConfiguration, error) {
	env, err := doJSON[SwitchInputConfiguration](ctx, c, http.MethodGet, "/clip/v2/resource/switch_input_configuration", nil)
	if err != nil {
		return nil, err
	}
	return env.Data, nil
}

// GetSwitchInputConfiguration returns the switch_input_configuration
// resource with the given resource ID. It returns ErrNotFound if no
// switch_input_configuration with that ID exists.
func (c *Client) GetSwitchInputConfiguration(ctx context.Context, id string) (*SwitchInputConfiguration, error) {
	env, err := doJSON[SwitchInputConfiguration](ctx, c, http.MethodGet, "/clip/v2/resource/switch_input_configuration/"+id, nil)
	if err != nil {
		return nil, err
	}
	if len(env.Data) == 0 {
		return nil, fmt.Errorf("huesdk: switch_input_configuration %q: %w", id, ErrNotFound)
	}
	return &env.Data[0], nil
}

// UpdateSwitchInputConfiguration applies update to the
// switch_input_configuration resource with the given resource ID.
func (c *Client) UpdateSwitchInputConfiguration(ctx context.Context, id string, update SwitchInputConfigurationUpdate) (ResourceRef, error) {
	return mutate(ctx, c, http.MethodPut, "/clip/v2/resource/switch_input_configuration/"+id, update)
}
