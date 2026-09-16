package huesdk

import (
	"context"
	"fmt"
	"net/http"
)

// ResourceRef identifies another CLIP v2 resource by ID and type.
type ResourceRef struct {
	RID   string `json:"rid"`
	RType string `json:"rtype"`
}

// Bridge represents a CLIP v2 "bridge" resource. A bridge normally
// describes exactly one instance of itself.
type Bridge struct {
	ID       string      `json:"id"`
	IDV1     string      `json:"id_v1,omitempty"`
	BridgeID string      `json:"bridge_id,omitempty"`
	Owner    ResourceRef `json:"owner,omitempty"`
	TimeZone struct {
		TimeZone string `json:"time_zone,omitempty"`
	} `json:"time_zone,omitempty"`
	Type string `json:"type,omitempty"`
}

// GetBridges returns all bridge resources exposed by the bridge (normally
// exactly one).
func (c *Client) GetBridges(ctx context.Context) ([]Bridge, error) {
	env, err := doJSON[Bridge](ctx, c, http.MethodGet, "/clip/v2/resource/bridge", nil)
	if err != nil {
		return nil, err
	}
	return env.Data, nil
}

// GetBridge returns the bridge resource with the given resource ID. It
// returns ErrNotFound if no bridge with that ID exists.
func (c *Client) GetBridge(ctx context.Context, id string) (*Bridge, error) {
	env, err := doJSON[Bridge](ctx, c, http.MethodGet, "/clip/v2/resource/bridge/"+id, nil)
	if err != nil {
		return nil, err
	}
	if len(env.Data) == 0 {
		return nil, fmt.Errorf("huesdk: bridge %q: %w", id, ErrNotFound)
	}
	return &env.Data[0], nil
}
