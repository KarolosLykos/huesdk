package huesdk

import (
	"context"
	"fmt"
	"net/http"
)

// GroupedLightLevel represents a CLIP v2 "grouped_light_level" resource:
// an aggregate report across several light level sensors grouped by a
// service_group.
type GroupedLightLevel struct {
	ID      string      `json:"id"`
	IDV1    string      `json:"id_v1,omitempty"`
	Owner   ResourceRef `json:"owner"`
	Enabled bool        `json:"enabled"`
	Light   struct {
		LightLevel      int  `json:"light_level"`
		LightLevelValid bool `json:"light_level_valid"`
		// Report is nil until the group has reported at least once.
		Report *struct {
			Changed    string `json:"changed"`
			LightLevel int    `json:"light_level"`
		} `json:"light_level_report,omitempty"`
	} `json:"light"`
	Type string `json:"type,omitempty"`
}

// GetGroupedLightLevels returns all grouped_light_level resources on the
// bridge.
func (c *Client) GetGroupedLightLevels(ctx context.Context) ([]GroupedLightLevel, error) {
	env, err := doJSON[GroupedLightLevel](ctx, c, http.MethodGet, "/clip/v2/resource/grouped_light_level", nil)
	if err != nil {
		return nil, err
	}
	return env.Data, nil
}

// GetGroupedLightLevel returns the grouped_light_level with the given
// resource ID. It returns ErrNotFound if no grouped_light_level with
// that ID exists.
func (c *Client) GetGroupedLightLevel(ctx context.Context, id string) (*GroupedLightLevel, error) {
	env, err := doJSON[GroupedLightLevel](ctx, c, http.MethodGet, "/clip/v2/resource/grouped_light_level/"+id, nil)
	if err != nil {
		return nil, err
	}
	if len(env.Data) == 0 {
		return nil, fmt.Errorf("huesdk: grouped_light_level %q: %w", id, ErrNotFound)
	}
	return &env.Data[0], nil
}

// UpdateGroupedLightLevel applies update to the grouped_light_level with
// the given resource ID.
func (c *Client) UpdateGroupedLightLevel(ctx context.Context, id string, update EnabledUpdate) (ResourceRef, error) {
	return mutate(ctx, c, http.MethodPut, "/clip/v2/resource/grouped_light_level/"+id, update)
}
