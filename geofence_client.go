package huesdk

import (
	"context"
	"fmt"
	"net/http"
)

// GeofenceClient represents a CLIP v2 "geofence_client" resource: a
// registered device used for presence-based (geofencing) automation.
type GeofenceClient struct {
	ID   string `json:"id"`
	IDV1 string `json:"id_v1,omitempty"`
	Name string `json:"name"`
	Type string `json:"type,omitempty"`
}

// GeofenceClientCreate specifies a new geofence_client to create via
// CreateGeofenceClient.
type GeofenceClientCreate struct {
	Name string `json:"name"`
	// IsAtHome reports whether this client is currently within the
	// configured geofence.
	IsAtHome *bool `json:"is_at_home,omitempty"`
}

// GeofenceClientUpdate specifies changes to apply via
// UpdateGeofenceClient. Only non-nil fields are sent to the bridge.
type GeofenceClientUpdate struct {
	Name     *string `json:"name,omitempty"`
	IsAtHome *bool   `json:"is_at_home,omitempty"`
}

// GetGeofenceClients returns all geofence_client resources on the
// bridge.
func (c *Client) GetGeofenceClients(ctx context.Context) ([]GeofenceClient, error) {
	env, err := doJSON[GeofenceClient](ctx, c, http.MethodGet, "/clip/v2/resource/geofence_client", nil)
	if err != nil {
		return nil, err
	}
	return env.Data, nil
}

// GetGeofenceClient returns the geofence_client with the given resource
// ID. It returns ErrNotFound if no geofence_client with that ID exists.
func (c *Client) GetGeofenceClient(ctx context.Context, id string) (*GeofenceClient, error) {
	env, err := doJSON[GeofenceClient](ctx, c, http.MethodGet, "/clip/v2/resource/geofence_client/"+id, nil)
	if err != nil {
		return nil, err
	}
	if len(env.Data) == 0 {
		return nil, fmt.Errorf("huesdk: geofence_client %q: %w", id, ErrNotFound)
	}
	return &env.Data[0], nil
}

// CreateGeofenceClient registers a new geofence_client.
func (c *Client) CreateGeofenceClient(ctx context.Context, client GeofenceClientCreate) (ResourceRef, error) {
	return mutate(ctx, c, http.MethodPost, "/clip/v2/resource/geofence_client", client)
}

// UpdateGeofenceClient applies update to the geofence_client with the
// given resource ID.
func (c *Client) UpdateGeofenceClient(ctx context.Context, id string, update GeofenceClientUpdate) (ResourceRef, error) {
	return mutate(ctx, c, http.MethodPut, "/clip/v2/resource/geofence_client/"+id, update)
}

// DeleteGeofenceClient deletes the geofence_client with the given
// resource ID.
func (c *Client) DeleteGeofenceClient(ctx context.Context, id string) (ResourceRef, error) {
	return mutate(ctx, c, http.MethodDelete, "/clip/v2/resource/geofence_client/"+id, nil)
}
