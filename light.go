package huesdk

import (
	"context"
	"fmt"
	"net/http"
)

// OnState represents the on/off state shared by several CLIP v2
// resources (e.g. light, grouped_light).
type OnState struct {
	On bool `json:"on"`
}

// Dimming represents brightness as a percentage (0-100), shared by
// several CLIP v2 resources.
type Dimming struct {
	Brightness float64 `json:"brightness"`
}

// XY is a color expressed as CIE 1931 xy chromaticity coordinates.
type XY struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
}

// Light represents a CLIP v2 "light" resource.
type Light struct {
	ID       string      `json:"id"`
	IDV1     string      `json:"id_v1,omitempty"`
	Owner    ResourceRef `json:"owner"`
	Metadata struct {
		Name      string `json:"name"`
		Archetype string `json:"archetype,omitempty"`
	} `json:"metadata"`
	On OnState `json:"on"`
	// Dimming is nil for lights without dimming capability (e.g. smart
	// plugs); its presence in the JSON, not just its zero value,
	// distinguishes "not supported" from "at zero brightness".
	Dimming *Dimming `json:"dimming,omitempty"`
	// ColorTemperature is nil for lights that do not support color
	// temperature.
	ColorTemperature *struct {
		Mirek      *int `json:"mirek"`
		MirekValid bool `json:"mirek_valid,omitempty"`
	} `json:"color_temperature,omitempty"`
	// Color is nil for lights that do not support color. The nested
	// gamut/gamut_type shape is best-effort from public documentation and
	// has not been verified against a live bridge; adjust if integration
	// testing reveals a mismatch.
	Color *struct {
		XY        XY     `json:"xy"`
		GamutType string `json:"gamut_type,omitempty"`
	} `json:"color,omitempty"`
	Type string `json:"type,omitempty"`
}

// LightColorTemperatureUpdate sets a light's white color temperature.
type LightColorTemperatureUpdate struct {
	// Mirek is the color temperature in mirek (lower = cooler/bluer,
	// higher = warmer/more orange).
	Mirek int `json:"mirek"`
}

// LightColorUpdate sets a light's color.
type LightColorUpdate struct {
	XY XY `json:"xy"`
}

// LightUpdate specifies changes to apply to a light via UpdateLight. Only
// non-nil fields are sent to the bridge, so a partial update (e.g. only
// On) leaves the light's other properties untouched. Fields cover the
// common case (power, brightness, color temperature, color); the CLIP v2
// light PUT schema also supports dynamics, effects, gradient, and alert
// signaling, which are not yet modeled here.
type LightUpdate struct {
	On               *OnState                     `json:"on,omitempty"`
	Dimming          *Dimming                     `json:"dimming,omitempty"`
	ColorTemperature *LightColorTemperatureUpdate `json:"color_temperature,omitempty"`
	Color            *LightColorUpdate            `json:"color,omitempty"`
}

// GetLights returns all light resources on the bridge.
func (c *Client) GetLights(ctx context.Context) ([]Light, error) {
	env, err := doJSON[Light](ctx, c, http.MethodGet, "/clip/v2/resource/light", nil)
	if err != nil {
		return nil, err
	}
	return env.Data, nil
}

// GetLight returns the light resource with the given resource ID. It
// returns ErrNotFound if no light with that ID exists.
func (c *Client) GetLight(ctx context.Context, id string) (*Light, error) {
	env, err := doJSON[Light](ctx, c, http.MethodGet, "/clip/v2/resource/light/"+id, nil)
	if err != nil {
		return nil, err
	}
	if len(env.Data) == 0 {
		return nil, fmt.Errorf("huesdk: light %q: %w", id, ErrNotFound)
	}
	return &env.Data[0], nil
}

// UpdateLight applies update to the light with the given resource ID.
func (c *Client) UpdateLight(ctx context.Context, id string, update LightUpdate) (ResourceRef, error) {
	return mutate(ctx, c, http.MethodPut, "/clip/v2/resource/light/"+id, update)
}
