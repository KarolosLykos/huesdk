package huesdk

import (
	"context"
	"fmt"
	"net/http"
)

// ZgpConnectivity represents a CLIP v2 "zgp_connectivity" resource:
// connectivity status for a Zigbee Green Power device (e.g. a
// battery-free switch). Like Bridge, its PUT body only accepts a `type`
// field re-asserting "zgp_connectivity" — there is no actual mutable
// state, so no Update method is implemented.
type ZgpConnectivity struct {
	ID    string      `json:"id"`
	IDV1  string      `json:"id_v1,omitempty"`
	Owner ResourceRef `json:"owner"`
	// Status is one of: connected, disconnected, connectivity_issue, and
	// other bridge-defined values.
	Status string `json:"status,omitempty"`
	// SourceID identifies the Zigbee Green Power source.
	SourceID string `json:"source_id,omitempty"`
	// ChannelConfirmed is the timestamp the channel was last confirmed,
	// if any.
	ChannelConfirmed string `json:"channel_confirmed,omitempty"`
	Type             string `json:"type,omitempty"`
}

// GetZgpConnectivities returns all zgp_connectivity resources on the
// bridge.
func (c *Client) GetZgpConnectivities(ctx context.Context) ([]ZgpConnectivity, error) {
	env, err := doJSON[ZgpConnectivity](ctx, c, http.MethodGet, "/clip/v2/resource/zgp_connectivity", nil)
	if err != nil {
		return nil, err
	}
	return env.Data, nil
}

// GetZgpConnectivity returns the zgp_connectivity resource with the
// given resource ID. It returns ErrNotFound if no zgp_connectivity with
// that ID exists.
func (c *Client) GetZgpConnectivity(ctx context.Context, id string) (*ZgpConnectivity, error) {
	env, err := doJSON[ZgpConnectivity](ctx, c, http.MethodGet, "/clip/v2/resource/zgp_connectivity/"+id, nil)
	if err != nil {
		return nil, err
	}
	if len(env.Data) == 0 {
		return nil, fmt.Errorf("huesdk: zgp_connectivity %q: %w", id, ErrNotFound)
	}
	return &env.Data[0], nil
}
