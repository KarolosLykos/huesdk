package huesdk

import (
	"context"
	"fmt"
	"net/http"
)

// BellButton represents a CLIP v2 "bell_button" resource: a doorbell-style
// button on a device. Like Bridge, its PUT body only accepts a `type`
// field re-asserting "bell_button" — there is no actual mutable state, so
// no Update method is implemented.
type BellButton struct {
	ID       string      `json:"id"`
	IDV1     string      `json:"id_v1,omitempty"`
	Owner    ResourceRef `json:"owner"`
	Metadata struct {
		ControlID int `json:"control_id"`
	} `json:"metadata"`
	// Button is nil until the bell has reported at least once.
	Button *struct {
		LastEvent string `json:"last_event,omitempty"`
		Report    *struct {
			Updated string `json:"updated"`
			Event   string `json:"event"`
		} `json:"button_report,omitempty"`
		RepeatInterval int      `json:"repeat_interval,omitempty"`
		EventValues    []string `json:"event_values,omitempty"`
	} `json:"button,omitempty"`
	Type string `json:"type,omitempty"`
}

// GetBellButtons returns all bell_button resources on the bridge.
func (c *Client) GetBellButtons(ctx context.Context) ([]BellButton, error) {
	env, err := doJSON[BellButton](ctx, c, http.MethodGet, "/clip/v2/resource/bell_button", nil)
	if err != nil {
		return nil, err
	}
	return env.Data, nil
}

// GetBellButton returns the bell_button with the given resource ID. It
// returns ErrNotFound if no bell_button with that ID exists.
func (c *Client) GetBellButton(ctx context.Context, id string) (*BellButton, error) {
	env, err := doJSON[BellButton](ctx, c, http.MethodGet, "/clip/v2/resource/bell_button/"+id, nil)
	if err != nil {
		return nil, err
	}
	if len(env.Data) == 0 {
		return nil, fmt.Errorf("huesdk: bell_button %q: %w", id, ErrNotFound)
	}
	return &env.Data[0], nil
}
