package huesdk

import (
	"context"
	"fmt"
	"net/http"
)

// RelativeRotaryRotation describes one rotary dial movement.
type RelativeRotaryRotation struct {
	// Direction is "clock_wise" or "counter_clock_wise".
	Direction string `json:"direction"`
	Steps     int    `json:"steps"`
	// Duration is in milliseconds.
	Duration int `json:"duration"`
}

// RelativeRotaryEvent is a rotary dial event.
type RelativeRotaryEvent struct {
	// Action is "start" or "repeat".
	Action   string                 `json:"action"`
	Rotation RelativeRotaryRotation `json:"rotation"`
}

// RelativeRotary represents a CLIP v2 "relative_rotary" resource: a
// rotary dial input on a device (e.g. the Hue Tap Dial Switch). Like
// Bridge, its PUT body only accepts a `type` field re-asserting
// "relative_rotary" — there is no actual mutable state, so no Update
// method is implemented.
type RelativeRotary struct {
	ID             string      `json:"id"`
	IDV1           string      `json:"id_v1,omitempty"`
	Owner          ResourceRef `json:"owner"`
	RelativeRotary struct {
		LastEvent *RelativeRotaryEvent `json:"last_event,omitempty"`
		Report    *struct {
			Updated  string                 `json:"updated"`
			Action   string                 `json:"action"`
			Rotation RelativeRotaryRotation `json:"rotation"`
		} `json:"rotary_report,omitempty"`
	} `json:"relative_rotary"`
	Type string `json:"type,omitempty"`
}

// GetRelativeRotaries returns all relative_rotary resources on the
// bridge.
func (c *Client) GetRelativeRotaries(ctx context.Context) ([]RelativeRotary, error) {
	env, err := doJSON[RelativeRotary](ctx, c, http.MethodGet, "/clip/v2/resource/relative_rotary", nil)
	if err != nil {
		return nil, err
	}
	return env.Data, nil
}

// GetRelativeRotary returns the relative_rotary with the given resource
// ID. It returns ErrNotFound if no relative_rotary with that ID exists.
func (c *Client) GetRelativeRotary(ctx context.Context, id string) (*RelativeRotary, error) {
	env, err := doJSON[RelativeRotary](ctx, c, http.MethodGet, "/clip/v2/resource/relative_rotary/"+id, nil)
	if err != nil {
		return nil, err
	}
	if len(env.Data) == 0 {
		return nil, fmt.Errorf("huesdk: relative_rotary %q: %w", id, ErrNotFound)
	}
	return &env.Data[0], nil
}
