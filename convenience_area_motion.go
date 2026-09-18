package huesdk

import (
	"context"
	"fmt"
	"net/http"
)

// ConvenienceAreaMotion represents a CLIP v2 "convenience_area_motion"
// resource: motion detection for a Hue Secure convenience-purpose area
// (a named zone spanning one or more cameras, configured via
// MotionAreaConfiguration). Its shape is identical to Motion.
type ConvenienceAreaMotion struct {
	ID      string      `json:"id"`
	IDV1    string      `json:"id_v1,omitempty"`
	Owner   ResourceRef `json:"owner"`
	Enabled bool        `json:"enabled"`
	Motion  struct {
		Motion      bool `json:"motion"`
		MotionValid bool `json:"motion_valid"`
		// Report is nil until the area has reported at least once.
		Report *struct {
			Changed string `json:"changed"`
			Motion  bool   `json:"motion"`
		} `json:"motion_report,omitempty"`
	} `json:"motion"`
	// Sensitivity is nil for areas that don't support configurable
	// sensitivity.
	Sensitivity *struct {
		Sensitivity    int `json:"sensitivity"`
		SensitivityMax int `json:"sensitivity_max,omitempty"`
	} `json:"sensitivity,omitempty"`
	Type string `json:"type,omitempty"`
}

// ConvenienceAreaMotionUpdate specifies changes to apply to a
// convenience_area_motion resource via UpdateConvenienceAreaMotion.
// Only non-nil fields are sent to the bridge.
type ConvenienceAreaMotionUpdate struct {
	Enabled     *bool                    `json:"enabled,omitempty"`
	Sensitivity *MotionSensitivityUpdate `json:"sensitivity,omitempty"`
}

// GetConvenienceAreaMotions returns all convenience_area_motion
// resources on the bridge.
func (c *Client) GetConvenienceAreaMotions(ctx context.Context) ([]ConvenienceAreaMotion, error) {
	env, err := doJSON[ConvenienceAreaMotion](ctx, c, http.MethodGet, "/clip/v2/resource/convenience_area_motion", nil)
	if err != nil {
		return nil, err
	}
	return env.Data, nil
}

// GetConvenienceAreaMotion returns the convenience_area_motion with the
// given resource ID. It returns ErrNotFound if no
// convenience_area_motion with that ID exists.
func (c *Client) GetConvenienceAreaMotion(ctx context.Context, id string) (*ConvenienceAreaMotion, error) {
	env, err := doJSON[ConvenienceAreaMotion](ctx, c, http.MethodGet, "/clip/v2/resource/convenience_area_motion/"+id, nil)
	if err != nil {
		return nil, err
	}
	if len(env.Data) == 0 {
		return nil, fmt.Errorf("huesdk: convenience_area_motion %q: %w", id, ErrNotFound)
	}
	return &env.Data[0], nil
}

// UpdateConvenienceAreaMotion applies update to the
// convenience_area_motion resource with the given resource ID.
func (c *Client) UpdateConvenienceAreaMotion(ctx context.Context, id string, update ConvenienceAreaMotionUpdate) (ResourceRef, error) {
	return mutate(ctx, c, http.MethodPut, "/clip/v2/resource/convenience_area_motion/"+id, update)
}
