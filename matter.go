package huesdk

import (
	"context"
	"fmt"
	"net/http"
)

// Matter represents a CLIP v2 "matter" resource: the bridge's Matter
// commissioning status.
type Matter struct {
	ID                    string `json:"id"`
	IDV1                  string `json:"id_v1,omitempty"`
	MaxFabrics            int    `json:"max_fabrics"`
	HasQRCode             bool   `json:"has_qr_code"`
	SoftwareVersionString string `json:"software_version_string,omitempty"`
	Type                  string `json:"type,omitempty"`
}

// GetMatters returns all matter resources on the bridge (normally
// exactly one).
func (c *Client) GetMatters(ctx context.Context) ([]Matter, error) {
	env, err := doJSON[Matter](ctx, c, http.MethodGet, "/clip/v2/resource/matter", nil)
	if err != nil {
		return nil, err
	}
	return env.Data, nil
}

// GetMatter returns the matter resource with the given resource ID. It
// returns ErrNotFound if no matter resource with that ID exists.
func (c *Client) GetMatter(ctx context.Context, id string) (*Matter, error) {
	env, err := doJSON[Matter](ctx, c, http.MethodGet, "/clip/v2/resource/matter/"+id, nil)
	if err != nil {
		return nil, err
	}
	if len(env.Data) == 0 {
		return nil, fmt.Errorf("huesdk: matter %q: %w", id, ErrNotFound)
	}
	return &env.Data[0], nil
}

// ResetMatter resets the bridge's Matter commissioning state, removing
// all Matter fabrics.
func (c *Client) ResetMatter(ctx context.Context, id string) (ResourceRef, error) {
	return mutate(ctx, c, http.MethodPut, "/clip/v2/resource/matter/"+id, map[string]string{"action": "matter_reset"})
}
