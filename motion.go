package huesdk

import (
	"context"
	"fmt"
	"net/http"
)

// EnabledUpdate toggles a sensor resource's enabled state. It's the
// entire update payload for several CLIP v2 sensor resources (e.g.
// temperature, light_level, contact) whose only mutable field is Enabled.
type EnabledUpdate struct {
	Enabled *bool `json:"enabled,omitempty"`
}

// Motion represents a CLIP v2 "motion" sensor resource.
type Motion struct {
	ID      string      `json:"id"`
	IDV1    string      `json:"id_v1,omitempty"`
	Owner   ResourceRef `json:"owner"`
	Enabled bool        `json:"enabled"`
	Motion  struct {
		// Report is nil until the sensor has reported at least once.
		Report *struct {
			Changed string `json:"changed"`
			Motion  bool   `json:"motion"`
		} `json:"motion_report,omitempty"`
	} `json:"motion"`
	// Sensitivity is nil for motion sensors that don't support
	// configurable sensitivity.
	Sensitivity *struct {
		Sensitivity    int `json:"sensitivity"`
		SensitivityMax int `json:"sensitivity_max,omitempty"`
	} `json:"sensitivity,omitempty"`
	Type string `json:"type,omitempty"`
}

// MotionSensitivityUpdate sets a motion sensor's sensitivity level (0 to
// the sensor's reported sensitivity_max).
type MotionSensitivityUpdate struct {
	Sensitivity int `json:"sensitivity"`
}

// MotionUpdate specifies changes to apply to a motion sensor via
// UpdateMotion. Only non-nil fields are sent to the bridge.
type MotionUpdate struct {
	Enabled     *bool                    `json:"enabled,omitempty"`
	Sensitivity *MotionSensitivityUpdate `json:"sensitivity,omitempty"`
}

// GetMotionSensors returns all motion sensors on the bridge.
func (c *Client) GetMotionSensors(ctx context.Context) ([]Motion, error) {
	env, err := doJSON[Motion](ctx, c, http.MethodGet, "/clip/v2/resource/motion", nil)
	if err != nil {
		return nil, err
	}
	return env.Data, nil
}

// GetMotionSensor returns the motion sensor with the given resource ID.
// It returns ErrNotFound if no motion sensor with that ID exists.
func (c *Client) GetMotionSensor(ctx context.Context, id string) (*Motion, error) {
	env, err := doJSON[Motion](ctx, c, http.MethodGet, "/clip/v2/resource/motion/"+id, nil)
	if err != nil {
		return nil, err
	}
	if len(env.Data) == 0 {
		return nil, fmt.Errorf("huesdk: motion sensor %q: %w", id, ErrNotFound)
	}
	return &env.Data[0], nil
}

// UpdateMotionSensor applies update to the motion sensor with the given
// resource ID.
func (c *Client) UpdateMotionSensor(ctx context.Context, id string, update MotionUpdate) (ResourceRef, error) {
	return mutate(ctx, c, http.MethodPut, "/clip/v2/resource/motion/"+id, update)
}
