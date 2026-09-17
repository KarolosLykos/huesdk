package huesdk

import (
	"context"
	"fmt"
	"net/http"
)

// Temperature represents a CLIP v2 "temperature" sensor resource.
type Temperature struct {
	ID          string      `json:"id"`
	IDV1        string      `json:"id_v1,omitempty"`
	Owner       ResourceRef `json:"owner"`
	Enabled     bool        `json:"enabled"`
	Temperature struct {
		// Report is nil until the sensor has reported at least once.
		Report *struct {
			Changed     string  `json:"changed"`
			Temperature float64 `json:"temperature"`
		} `json:"temperature_report,omitempty"`
	} `json:"temperature"`
	Type string `json:"type,omitempty"`
}

// GetTemperatureSensors returns all temperature sensors on the bridge.
func (c *Client) GetTemperatureSensors(ctx context.Context) ([]Temperature, error) {
	env, err := doJSON[Temperature](ctx, c, http.MethodGet, "/clip/v2/resource/temperature", nil)
	if err != nil {
		return nil, err
	}
	return env.Data, nil
}

// GetTemperatureSensor returns the temperature sensor with the given
// resource ID. It returns ErrNotFound if no temperature sensor with that
// ID exists.
func (c *Client) GetTemperatureSensor(ctx context.Context, id string) (*Temperature, error) {
	env, err := doJSON[Temperature](ctx, c, http.MethodGet, "/clip/v2/resource/temperature/"+id, nil)
	if err != nil {
		return nil, err
	}
	if len(env.Data) == 0 {
		return nil, fmt.Errorf("huesdk: temperature sensor %q: %w", id, ErrNotFound)
	}
	return &env.Data[0], nil
}

// UpdateTemperatureSensor applies update to the temperature sensor with
// the given resource ID.
func (c *Client) UpdateTemperatureSensor(ctx context.Context, id string, update EnabledUpdate) (ResourceRef, error) {
	return mutate(ctx, c, http.MethodPut, "/clip/v2/resource/temperature/"+id, update)
}
