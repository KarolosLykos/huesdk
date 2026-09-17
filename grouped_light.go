package huesdk

import (
	"context"
	"fmt"
	"net/http"
)

// GroupedLight represents a CLIP v2 "grouped_light" resource: an
// aggregate service exposed by a room, zone, or bridge_home that lets
// all of its lights be controlled as one (e.g. turning a whole room on
// or off in a single request).
type GroupedLight struct {
	ID    string      `json:"id"`
	IDV1  string      `json:"id_v1,omitempty"`
	Owner ResourceRef `json:"owner"`
	// On is nil if none of the group's lights support on/off reporting.
	On *OnState `json:"on,omitempty"`
	// Dimming is nil if none of the group's lights support dimming.
	Dimming *Dimming `json:"dimming,omitempty"`
	Type    string   `json:"type,omitempty"`
}

// GroupedLightUpdate specifies changes to apply to a grouped_light via
// UpdateGroupedLight; every field set is applied to all lights in the
// group at once. Only non-nil fields are sent to the bridge. Fields
// cover the common case (power, brightness, color, color temperature);
// the CLIP v2 schema also supports dimming/color-temperature deltas,
// alert, signaling, and dynamics, which are not yet modeled here.
type GroupedLightUpdate struct {
	On               *OnState                     `json:"on,omitempty"`
	Dimming          *Dimming                     `json:"dimming,omitempty"`
	ColorTemperature *LightColorTemperatureUpdate `json:"color_temperature,omitempty"`
	Color            *LightColorUpdate            `json:"color,omitempty"`
}

// GetGroupedLights returns all grouped_light resources on the bridge.
func (c *Client) GetGroupedLights(ctx context.Context) ([]GroupedLight, error) {
	env, err := doJSON[GroupedLight](ctx, c, http.MethodGet, "/clip/v2/resource/grouped_light", nil)
	if err != nil {
		return nil, err
	}
	return env.Data, nil
}

// GetGroupedLight returns the grouped_light resource with the given
// resource ID. It returns ErrNotFound if no grouped_light with that ID
// exists.
func (c *Client) GetGroupedLight(ctx context.Context, id string) (*GroupedLight, error) {
	env, err := doJSON[GroupedLight](ctx, c, http.MethodGet, "/clip/v2/resource/grouped_light/"+id, nil)
	if err != nil {
		return nil, err
	}
	if len(env.Data) == 0 {
		return nil, fmt.Errorf("huesdk: grouped_light %q: %w", id, ErrNotFound)
	}
	return &env.Data[0], nil
}

// UpdateGroupedLight applies update to the grouped_light with the given
// resource ID, affecting every light in the group.
func (c *Client) UpdateGroupedLight(ctx context.Context, id string, update GroupedLightUpdate) (ResourceRef, error) {
	return mutate(ctx, c, http.MethodPut, "/clip/v2/resource/grouped_light/"+id, update)
}
