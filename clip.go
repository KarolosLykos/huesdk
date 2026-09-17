package huesdk

import (
	"context"
	"fmt"
	"net/http"
)

// ClipResource represents a CLIP v2 "clip" resource: metadata about
// which CLIP resource types this bridge publicly exposes. Like Bridge,
// its PUT body only accepts a `type` field re-asserting "clip" — there
// is no actual mutable state, so no Update method is implemented.
//
// Named ClipResource, not Clip, to avoid confusion with the CLIP
// protocol itself.
type ClipResource struct {
	ID        string   `json:"id"`
	IDV1      string   `json:"id_v1,omitempty"`
	Resources []string `json:"resources"`
	Type      string   `json:"type,omitempty"`
}

// GetClipResources returns all clip resources on the bridge.
func (c *Client) GetClipResources(ctx context.Context) ([]ClipResource, error) {
	env, err := doJSON[ClipResource](ctx, c, http.MethodGet, "/clip/v2/resource/clip", nil)
	if err != nil {
		return nil, err
	}
	return env.Data, nil
}

// GetClipResource returns the clip resource with the given resource ID.
// It returns ErrNotFound if no clip resource with that ID exists.
func (c *Client) GetClipResource(ctx context.Context, id string) (*ClipResource, error) {
	env, err := doJSON[ClipResource](ctx, c, http.MethodGet, "/clip/v2/resource/clip/"+id, nil)
	if err != nil {
		return nil, err
	}
	if len(env.Data) == 0 {
		return nil, fmt.Errorf("huesdk: clip resource %q: %w", id, ErrNotFound)
	}
	return &env.Data[0], nil
}
