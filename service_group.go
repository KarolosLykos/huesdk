package huesdk

import (
	"context"
	"fmt"
	"net/http"
)

// ServiceGroupMetadata is the name configuration for a service_group.
type ServiceGroupMetadata struct {
	Name string `json:"name"`
}

// ServiceGroup represents a CLIP v2 "service_group" resource: a set of
// same-type child services aggregated into a single grouped service. For
// example, adding several motion services as children produces a
// grouped_motion service that aggregates their combined report.
type ServiceGroup struct {
	ID       string        `json:"id"`
	IDV1     string        `json:"id_v1,omitempty"`
	Children []ResourceRef `json:"children"`
	// Services references the grouped resources (e.g. grouped_motion)
	// produced by aggregating Children.
	Services []ResourceRef        `json:"services"`
	Metadata ServiceGroupMetadata `json:"metadata"`
	Type     string               `json:"type,omitempty"`
}

// ServiceGroupCreate specifies a new service_group to create via
// CreateServiceGroup.
type ServiceGroupCreate struct {
	Children []ResourceRef        `json:"children"`
	Metadata ServiceGroupMetadata `json:"metadata"`
}

// ServiceGroupUpdate specifies changes to apply to a service_group via
// UpdateServiceGroup. Only non-nil/non-empty fields are sent to the
// bridge.
type ServiceGroupUpdate struct {
	Children []ResourceRef         `json:"children,omitempty"`
	Metadata *ServiceGroupMetadata `json:"metadata,omitempty"`
}

// GetServiceGroups returns all service_group resources on the bridge.
func (c *Client) GetServiceGroups(ctx context.Context) ([]ServiceGroup, error) {
	env, err := doJSON[ServiceGroup](ctx, c, http.MethodGet, "/clip/v2/resource/service_group", nil)
	if err != nil {
		return nil, err
	}
	return env.Data, nil
}

// GetServiceGroup returns the service_group with the given resource ID.
// It returns ErrNotFound if no service_group with that ID exists.
func (c *Client) GetServiceGroup(ctx context.Context, id string) (*ServiceGroup, error) {
	env, err := doJSON[ServiceGroup](ctx, c, http.MethodGet, "/clip/v2/resource/service_group/"+id, nil)
	if err != nil {
		return nil, err
	}
	if len(env.Data) == 0 {
		return nil, fmt.Errorf("huesdk: service_group %q: %w", id, ErrNotFound)
	}
	return &env.Data[0], nil
}

// CreateServiceGroup creates a new service_group aggregating the given
// children.
func (c *Client) CreateServiceGroup(ctx context.Context, group ServiceGroupCreate) (ResourceRef, error) {
	return mutate(ctx, c, http.MethodPost, "/clip/v2/resource/service_group", group)
}

// UpdateServiceGroup applies update to the service_group with the given
// resource ID.
func (c *Client) UpdateServiceGroup(ctx context.Context, id string, update ServiceGroupUpdate) (ResourceRef, error) {
	return mutate(ctx, c, http.MethodPut, "/clip/v2/resource/service_group/"+id, update)
}

// DeleteServiceGroup deletes the service_group with the given resource
// ID.
func (c *Client) DeleteServiceGroup(ctx context.Context, id string) (ResourceRef, error) {
	return mutate(ctx, c, http.MethodDelete, "/clip/v2/resource/service_group/"+id, nil)
}
