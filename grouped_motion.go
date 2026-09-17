package huesdk

import (
	"context"
	"fmt"
	"net/http"
)

// GroupedMotion represents a CLIP v2 "grouped_motion" resource: an
// aggregate report across several motion sensors grouped by a
// service_group.
type GroupedMotion struct {
	ID      string      `json:"id"`
	IDV1    string      `json:"id_v1,omitempty"`
	Owner   ResourceRef `json:"owner"`
	Enabled bool        `json:"enabled"`
	Motion  struct {
		Motion      bool `json:"motion"`
		MotionValid bool `json:"motion_valid"`
		// Report is nil until the group has reported at least once.
		Report *struct {
			Changed string `json:"changed"`
			Motion  bool   `json:"motion"`
		} `json:"motion_report,omitempty"`
	} `json:"motion"`
	Type string `json:"type,omitempty"`
}

// GetGroupedMotions returns all grouped_motion resources on the bridge.
func (c *Client) GetGroupedMotions(ctx context.Context) ([]GroupedMotion, error) {
	env, err := doJSON[GroupedMotion](ctx, c, http.MethodGet, "/clip/v2/resource/grouped_motion", nil)
	if err != nil {
		return nil, err
	}
	return env.Data, nil
}

// GetGroupedMotion returns the grouped_motion with the given resource
// ID. It returns ErrNotFound if no grouped_motion with that ID exists.
func (c *Client) GetGroupedMotion(ctx context.Context, id string) (*GroupedMotion, error) {
	env, err := doJSON[GroupedMotion](ctx, c, http.MethodGet, "/clip/v2/resource/grouped_motion/"+id, nil)
	if err != nil {
		return nil, err
	}
	if len(env.Data) == 0 {
		return nil, fmt.Errorf("huesdk: grouped_motion %q: %w", id, ErrNotFound)
	}
	return &env.Data[0], nil
}

// UpdateGroupedMotion applies update to the grouped_motion with the
// given resource ID.
func (c *Client) UpdateGroupedMotion(ctx context.Context, id string, update EnabledUpdate) (ResourceRef, error) {
	return mutate(ctx, c, http.MethodPut, "/clip/v2/resource/grouped_motion/"+id, update)
}
