package huesdk

import (
	"context"
	"fmt"
	"net/http"
)

// Metadata is the shared name/archetype configuration used by several
// CLIP v2 resources (e.g. light, device, room, zone).
type Metadata struct {
	Name      string `json:"name"`
	Archetype string `json:"archetype,omitempty"`
}

// Zone represents a CLIP v2 "zone" resource: a named collection of
// services (e.g. lights) that don't have to share a physical room. Per
// the CLIP v2 spec, zone and room resources have an identical shape; see
// Room for the room equivalent.
type Zone struct {
	ID       string        `json:"id"`
	IDV1     string        `json:"id_v1,omitempty"`
	Children []ResourceRef `json:"children"`
	// Services references the resources (e.g. a grouped_light) that
	// aggregate control and state across this zone's children.
	Services []ResourceRef `json:"services,omitempty"`
	Metadata Metadata      `json:"metadata"`
	Type     string        `json:"type,omitempty"`
}

// ZoneCreate specifies a new zone to create via CreateZone.
type ZoneCreate struct {
	Children []ResourceRef `json:"children"`
	Metadata Metadata      `json:"metadata"`
}

// ZoneUpdate specifies changes to apply to a zone via UpdateZone. Only
// non-nil/non-empty fields are sent to the bridge.
type ZoneUpdate struct {
	Children []ResourceRef `json:"children,omitempty"`
	Metadata *Metadata     `json:"metadata,omitempty"`
}

// GetZones returns all zones on the bridge.
func (c *Client) GetZones(ctx context.Context) ([]Zone, error) {
	env, err := doJSON[Zone](ctx, c, http.MethodGet, "/clip/v2/resource/zone", nil)
	if err != nil {
		return nil, err
	}
	return env.Data, nil
}

// GetZone returns the zone with the given resource ID. It returns
// ErrNotFound if no zone with that ID exists.
func (c *Client) GetZone(ctx context.Context, id string) (*Zone, error) {
	env, err := doJSON[Zone](ctx, c, http.MethodGet, "/clip/v2/resource/zone/"+id, nil)
	if err != nil {
		return nil, err
	}
	if len(env.Data) == 0 {
		return nil, fmt.Errorf("huesdk: zone %q: %w", id, ErrNotFound)
	}
	return &env.Data[0], nil
}

// CreateZone creates a new zone grouping the given children.
func (c *Client) CreateZone(ctx context.Context, zone ZoneCreate) (ResourceRef, error) {
	return mutate(ctx, c, http.MethodPost, "/clip/v2/resource/zone", zone)
}

// UpdateZone applies update to the zone with the given resource ID.
func (c *Client) UpdateZone(ctx context.Context, id string, update ZoneUpdate) (ResourceRef, error) {
	return mutate(ctx, c, http.MethodPut, "/clip/v2/resource/zone/"+id, update)
}

// DeleteZone deletes the zone with the given resource ID.
func (c *Client) DeleteZone(ctx context.Context, id string) (ResourceRef, error) {
	return mutate(ctx, c, http.MethodDelete, "/clip/v2/resource/zone/"+id, nil)
}
