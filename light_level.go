package huesdk

import (
	"context"
	"fmt"
	"net/http"
)

// LightLevel represents a CLIP v2 "light_level" sensor resource.
type LightLevel struct {
	ID      string      `json:"id"`
	IDV1    string      `json:"id_v1,omitempty"`
	Owner   ResourceRef `json:"owner"`
	Enabled bool        `json:"enabled"`
	Light   struct {
		// Report is nil until the sensor has reported at least once.
		Report *struct {
			Changed string `json:"changed"`
			// LightLevel is measured on a logarithmic scale:
			// 10000*log10(lux) + 1.
			LightLevel int `json:"light_level"`
		} `json:"light_level_report,omitempty"`
	} `json:"light"`
	Type string `json:"type,omitempty"`
}

// GetLightLevelSensors returns all light level sensors on the bridge.
func (c *Client) GetLightLevelSensors(ctx context.Context) ([]LightLevel, error) {
	env, err := doJSON[LightLevel](ctx, c, http.MethodGet, "/clip/v2/resource/light_level", nil)
	if err != nil {
		return nil, err
	}
	return env.Data, nil
}

// GetLightLevelSensor returns the light level sensor with the given
// resource ID. It returns ErrNotFound if no light level sensor with that
// ID exists.
func (c *Client) GetLightLevelSensor(ctx context.Context, id string) (*LightLevel, error) {
	env, err := doJSON[LightLevel](ctx, c, http.MethodGet, "/clip/v2/resource/light_level/"+id, nil)
	if err != nil {
		return nil, err
	}
	if len(env.Data) == 0 {
		return nil, fmt.Errorf("huesdk: light level sensor %q: %w", id, ErrNotFound)
	}
	return &env.Data[0], nil
}

// UpdateLightLevelSensor applies update to the light level sensor with
// the given resource ID.
func (c *Client) UpdateLightLevelSensor(ctx context.Context, id string, update EnabledUpdate) (ResourceRef, error) {
	return mutate(ctx, c, http.MethodPut, "/clip/v2/resource/light_level/"+id, update)
}
