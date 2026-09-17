package huesdk

import (
	"context"
	"fmt"
	"net/http"
)

// Room represents a CLIP v2 "room" resource: a named physical space (e.g.
// "Kitchen") grouping devices. Unlike a zone, each device can belong to
// at most one room. Per the CLIP v2 spec, room and zone resources have an
// identical shape; see Zone for the zone equivalent.
type Room struct {
	ID       string        `json:"id"`
	IDV1     string        `json:"id_v1,omitempty"`
	Children []ResourceRef `json:"children"`
	// Services references the resources (e.g. a grouped_light) that
	// aggregate control and state across this room's children.
	Services []ResourceRef `json:"services,omitempty"`
	Metadata Metadata      `json:"metadata"`
	Type     string        `json:"type,omitempty"`
}

// RoomCreate specifies a new room to create via CreateRoom.
type RoomCreate struct {
	Children []ResourceRef `json:"children"`
	Metadata Metadata      `json:"metadata"`
}

// RoomUpdate specifies changes to apply to a room via UpdateRoom. Only
// non-nil/non-empty fields are sent to the bridge.
type RoomUpdate struct {
	Children []ResourceRef `json:"children,omitempty"`
	Metadata *Metadata     `json:"metadata,omitempty"`
}

// GetRooms returns all rooms on the bridge.
func (c *Client) GetRooms(ctx context.Context) ([]Room, error) {
	env, err := doJSON[Room](ctx, c, http.MethodGet, "/clip/v2/resource/room", nil)
	if err != nil {
		return nil, err
	}
	return env.Data, nil
}

// GetRoom returns the room with the given resource ID. It returns
// ErrNotFound if no room with that ID exists.
func (c *Client) GetRoom(ctx context.Context, id string) (*Room, error) {
	env, err := doJSON[Room](ctx, c, http.MethodGet, "/clip/v2/resource/room/"+id, nil)
	if err != nil {
		return nil, err
	}
	if len(env.Data) == 0 {
		return nil, fmt.Errorf("huesdk: room %q: %w", id, ErrNotFound)
	}
	return &env.Data[0], nil
}

// CreateRoom creates a new room grouping the given children.
func (c *Client) CreateRoom(ctx context.Context, room RoomCreate) (ResourceRef, error) {
	return mutate(ctx, c, http.MethodPost, "/clip/v2/resource/room", room)
}

// UpdateRoom applies update to the room with the given resource ID.
func (c *Client) UpdateRoom(ctx context.Context, id string, update RoomUpdate) (ResourceRef, error) {
	return mutate(ctx, c, http.MethodPut, "/clip/v2/resource/room/"+id, update)
}

// DeleteRoom deletes the room with the given resource ID.
func (c *Client) DeleteRoom(ctx context.Context, id string) (ResourceRef, error) {
	return mutate(ctx, c, http.MethodDelete, "/clip/v2/resource/room/"+id, nil)
}
