package huesdk

import (
	"context"
	"fmt"
	"net/http"
)

// Light represents a CLIP v2 "light" resource. Fields cover read-only
// light information; mutation-only fields are omitted since this SDK does
// not yet support PUT requests.
type Light struct {
	ID       string      `json:"id"`
	IDV1     string      `json:"id_v1,omitempty"`
	Owner    ResourceRef `json:"owner"`
	Metadata struct {
		Name      string `json:"name"`
		Archetype string `json:"archetype,omitempty"`
	} `json:"metadata"`
	On struct {
		On bool `json:"on"`
	} `json:"on"`
	// Dimming is nil for lights without dimming capability (e.g. smart
	// plugs); its presence in the JSON, not just its zero value,
	// distinguishes "not supported" from "at zero brightness".
	Dimming *struct {
		Brightness float64 `json:"brightness"`
	} `json:"dimming,omitempty"`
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
		XY struct {
			X float64 `json:"x"`
			Y float64 `json:"y"`
		} `json:"xy"`
		GamutType string `json:"gamut_type,omitempty"`
	} `json:"color,omitempty"`
	Type string `json:"type,omitempty"`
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
