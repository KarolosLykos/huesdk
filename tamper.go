package huesdk

import (
	"context"
	"fmt"
	"net/http"
)

// TamperReport is one historical tamper event reported by a tamper
// sensor.
type TamperReport struct {
	Changed string `json:"changed"`
	// Source identifies what triggered the report, e.g. "battery_door".
	Source string `json:"source"`
	// State is "tampered" or "not_tampered".
	State string `json:"state"`
}

// Tamper represents a CLIP v2 "tamper" resource: tamper-detection state
// for a device (e.g. its battery door being opened). Like Bridge, its
// PUT body (per the official API reference) only accepts a `type` field
// re-asserting "tamper" — there is no actual mutable state, so no Update
// method is implemented.
type Tamper struct {
	ID            string         `json:"id"`
	IDV1          string         `json:"id_v1,omitempty"`
	Owner         ResourceRef    `json:"owner"`
	TamperReports []TamperReport `json:"tamper_reports"`
	Type          string         `json:"type,omitempty"`
}

// GetTampers returns all tamper sensors on the bridge.
func (c *Client) GetTampers(ctx context.Context) ([]Tamper, error) {
	env, err := doJSON[Tamper](ctx, c, http.MethodGet, "/clip/v2/resource/tamper", nil)
	if err != nil {
		return nil, err
	}
	return env.Data, nil
}

// GetTamper returns the tamper sensor with the given resource ID. It
// returns ErrNotFound if no tamper sensor with that ID exists.
func (c *Client) GetTamper(ctx context.Context, id string) (*Tamper, error) {
	env, err := doJSON[Tamper](ctx, c, http.MethodGet, "/clip/v2/resource/tamper/"+id, nil)
	if err != nil {
		return nil, err
	}
	if len(env.Data) == 0 {
		return nil, fmt.Errorf("huesdk: tamper %q: %w", id, ErrNotFound)
	}
	return &env.Data[0], nil
}
