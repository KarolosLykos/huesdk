package huesdk

import (
	"context"
	"fmt"
	"net/http"
)

// Button represents a CLIP v2 "button" resource (a single button on a
// device like the Hue Smart Button or Hue Tap Dial).
type Button struct {
	ID       string      `json:"id"`
	IDV1     string      `json:"id_v1,omitempty"`
	Owner    ResourceRef `json:"owner"`
	Metadata *struct {
		// ControlID identifies this button within its device, unique per
		// device (e.g. button 1 vs button 2 on a multi-button remote).
		ControlID int `json:"control_id,omitempty"`
	} `json:"metadata,omitempty"`
	Button *struct {
		// Report is nil until the button has reported at least once.
		Report *struct {
			Updated string `json:"updated"`
			// Event is one of: initial_press, repeat, short_release,
			// long_release, double_short_release, long_press.
			Event string `json:"event"`
		} `json:"button_report,omitempty"`
		RepeatInterval int      `json:"repeat_interval,omitempty"`
		EventValues    []string `json:"event_values,omitempty"`
	} `json:"button,omitempty"`
	Type string `json:"type,omitempty"`
}

// ButtonMetadataUpdate sets a button's control ID.
type ButtonMetadataUpdate struct {
	ControlID int `json:"control_id,omitempty"`
}

// ButtonStateUpdate sets a button's repeat interval.
type ButtonStateUpdate struct {
	RepeatInterval int `json:"repeat_interval,omitempty"`
}

// ButtonUpdate specifies changes to apply to a button via UpdateButton.
// Only non-nil fields are sent to the bridge.
type ButtonUpdate struct {
	Metadata *ButtonMetadataUpdate `json:"metadata,omitempty"`
	Button   *ButtonStateUpdate    `json:"button,omitempty"`
}

// GetButtons returns all buttons on the bridge.
func (c *Client) GetButtons(ctx context.Context) ([]Button, error) {
	env, err := doJSON[Button](ctx, c, http.MethodGet, "/clip/v2/resource/button", nil)
	if err != nil {
		return nil, err
	}
	return env.Data, nil
}

// GetButton returns the button with the given resource ID. It returns
// ErrNotFound if no button with that ID exists.
func (c *Client) GetButton(ctx context.Context, id string) (*Button, error) {
	env, err := doJSON[Button](ctx, c, http.MethodGet, "/clip/v2/resource/button/"+id, nil)
	if err != nil {
		return nil, err
	}
	if len(env.Data) == 0 {
		return nil, fmt.Errorf("huesdk: button %q: %w", id, ErrNotFound)
	}
	return &env.Data[0], nil
}

// UpdateButton applies update to the button with the given resource ID.
func (c *Client) UpdateButton(ctx context.Context, id string, update ButtonUpdate) (ResourceRef, error) {
	return mutate(ctx, c, http.MethodPut, "/clip/v2/resource/button/"+id, update)
}
