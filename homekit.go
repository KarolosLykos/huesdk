package huesdk

import (
	"context"
	"fmt"
	"net/http"
)

// Homekit represents a CLIP v2 "homekit" resource: the bridge's Apple
// HomeKit bridging pairing status.
type Homekit struct {
	ID   string `json:"id"`
	IDV1 string `json:"id_v1,omitempty"`
	// Status is one of: paired, pairing, unpaired.
	Status string `json:"status,omitempty"`
	Type   string `json:"type,omitempty"`
}

// GetHomekits returns all homekit resources on the bridge (normally
// exactly one).
func (c *Client) GetHomekits(ctx context.Context) ([]Homekit, error) {
	env, err := doJSON[Homekit](ctx, c, http.MethodGet, "/clip/v2/resource/homekit", nil)
	if err != nil {
		return nil, err
	}
	return env.Data, nil
}

// GetHomekit returns the homekit resource with the given resource ID.
// It returns ErrNotFound if no homekit resource with that ID exists.
func (c *Client) GetHomekit(ctx context.Context, id string) (*Homekit, error) {
	env, err := doJSON[Homekit](ctx, c, http.MethodGet, "/clip/v2/resource/homekit/"+id, nil)
	if err != nil {
		return nil, err
	}
	if len(env.Data) == 0 {
		return nil, fmt.Errorf("huesdk: homekit %q: %w", id, ErrNotFound)
	}
	return &env.Data[0], nil
}

// ResetHomekit resets the bridge's HomeKit pairing, requiring it to be
// re-paired with the Home app.
func (c *Client) ResetHomekit(ctx context.Context, id string) (ResourceRef, error) {
	return mutate(ctx, c, http.MethodPut, "/clip/v2/resource/homekit/"+id, map[string]string{"action": "homekit_reset"})
}
