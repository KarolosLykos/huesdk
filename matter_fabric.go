package huesdk

import (
	"context"
	"fmt"
	"net/http"
)

// MatterFabric represents a CLIP v2 "matter_fabric" resource: one Matter
// ecosystem (e.g. Apple Home, Google Home) paired with the bridge.
type MatterFabric struct {
	ID   string `json:"id"`
	IDV1 string `json:"id_v1,omitempty"`
	// Status is one of: pending, timedout, paired.
	Status     string `json:"status,omitempty"`
	FabricData *struct {
		Label    string `json:"label"`
		VendorID int    `json:"vendor_id"`
	} `json:"fabric_data,omitempty"`
	CreationTime string `json:"creation_time,omitempty"`
	Type         string `json:"type,omitempty"`
}

// GetMatterFabrics returns all matter_fabric resources on the bridge.
func (c *Client) GetMatterFabrics(ctx context.Context) ([]MatterFabric, error) {
	env, err := doJSON[MatterFabric](ctx, c, http.MethodGet, "/clip/v2/resource/matter_fabric", nil)
	if err != nil {
		return nil, err
	}
	return env.Data, nil
}

// GetMatterFabric returns the matter_fabric with the given resource ID.
// It returns ErrNotFound if no matter_fabric with that ID exists.
func (c *Client) GetMatterFabric(ctx context.Context, id string) (*MatterFabric, error) {
	env, err := doJSON[MatterFabric](ctx, c, http.MethodGet, "/clip/v2/resource/matter_fabric/"+id, nil)
	if err != nil {
		return nil, err
	}
	if len(env.Data) == 0 {
		return nil, fmt.Errorf("huesdk: matter_fabric %q: %w", id, ErrNotFound)
	}
	return &env.Data[0], nil
}

// DeleteMatterFabric removes the matter_fabric with the given resource
// ID, unpairing that Matter ecosystem from the bridge.
func (c *Client) DeleteMatterFabric(ctx context.Context, id string) (ResourceRef, error) {
	return mutate(ctx, c, http.MethodDelete, "/clip/v2/resource/matter_fabric/"+id, nil)
}
