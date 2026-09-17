package huesdk

import (
	"context"
	"fmt"
	"net/http"
)

// BridgeHome represents a CLIP v2 "bridge_home" resource: the top-level
// group containing every room, plus any device not assigned to a room.
// It is read-only — the Hue API exposes no Create, Update, or Delete for
// this resource.
type BridgeHome struct {
	ID       string        `json:"id"`
	IDV1     string        `json:"id_v1,omitempty"`
	Children []ResourceRef `json:"children"`
	Services []ResourceRef `json:"services"`
	Type     string        `json:"type,omitempty"`
}

// GetBridgeHomes returns all bridge_home resources (normally exactly
// one).
func (c *Client) GetBridgeHomes(ctx context.Context) ([]BridgeHome, error) {
	env, err := doJSON[BridgeHome](ctx, c, http.MethodGet, "/clip/v2/resource/bridge_home", nil)
	if err != nil {
		return nil, err
	}
	return env.Data, nil
}

// GetBridgeHome returns the bridge_home resource with the given resource
// ID. It returns ErrNotFound if no bridge_home with that ID exists.
func (c *Client) GetBridgeHome(ctx context.Context, id string) (*BridgeHome, error) {
	env, err := doJSON[BridgeHome](ctx, c, http.MethodGet, "/clip/v2/resource/bridge_home/"+id, nil)
	if err != nil {
		return nil, err
	}
	if len(env.Data) == 0 {
		return nil, fmt.Errorf("huesdk: bridge_home %q: %w", id, ErrNotFound)
	}
	return &env.Data[0], nil
}
