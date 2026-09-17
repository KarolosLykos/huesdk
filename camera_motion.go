package huesdk

import (
	"context"
	"fmt"
	"net/http"
)

// CameraMotion represents a CLIP v2 "camera_motion" resource: motion
// detection state for a camera-based device (e.g. Hue Secure).
type CameraMotion struct {
	ID      string      `json:"id"`
	IDV1    string      `json:"id_v1,omitempty"`
	Owner   ResourceRef `json:"owner"`
	Enabled bool        `json:"enabled"`
	Motion  struct {
		// Report is nil until the camera has reported at least once.
		Report *struct {
			Changed string `json:"changed"`
			Motion  bool   `json:"motion"`
		} `json:"motion_report,omitempty"`
	} `json:"motion"`
	// Sensitivity is nil for cameras that don't support configurable
	// sensitivity.
	Sensitivity *struct {
		Sensitivity    int `json:"sensitivity"`
		SensitivityMax int `json:"sensitivity_max,omitempty"`
	} `json:"sensitivity,omitempty"`
	Type string `json:"type,omitempty"`
}

// CameraMotionUpdate specifies changes to apply to a camera_motion
// resource via UpdateCameraMotion. Only non-nil fields are sent to the
// bridge.
type CameraMotionUpdate struct {
	Enabled     *bool                    `json:"enabled,omitempty"`
	Sensitivity *MotionSensitivityUpdate `json:"sensitivity,omitempty"`
}

// GetCameraMotions returns all camera_motion resources on the bridge.
func (c *Client) GetCameraMotions(ctx context.Context) ([]CameraMotion, error) {
	env, err := doJSON[CameraMotion](ctx, c, http.MethodGet, "/clip/v2/resource/camera_motion", nil)
	if err != nil {
		return nil, err
	}
	return env.Data, nil
}

// GetCameraMotion returns the camera_motion with the given resource ID.
// It returns ErrNotFound if no camera_motion with that ID exists.
func (c *Client) GetCameraMotion(ctx context.Context, id string) (*CameraMotion, error) {
	env, err := doJSON[CameraMotion](ctx, c, http.MethodGet, "/clip/v2/resource/camera_motion/"+id, nil)
	if err != nil {
		return nil, err
	}
	if len(env.Data) == 0 {
		return nil, fmt.Errorf("huesdk: camera_motion %q: %w", id, ErrNotFound)
	}
	return &env.Data[0], nil
}

// UpdateCameraMotion applies update to the camera_motion with the given
// resource ID.
func (c *Client) UpdateCameraMotion(ctx context.Context, id string, update CameraMotionUpdate) (ResourceRef, error) {
	return mutate(ctx, c, http.MethodPut, "/clip/v2/resource/camera_motion/"+id, update)
}
