package huesdk

import (
	"context"
	"fmt"
	"net/http"
)

// MotionAreaParticipant is one camera (or other motion-capable device)
// contributing to a motion area, along with its health status.
type MotionAreaParticipant struct {
	Resource ResourceRef `json:"resource"`
	Status   struct {
		// Health is "healthy" or "unhealthy".
		Health string `json:"health"`
	} `json:"status"`
}

// MotionAreaParticipantRef identifies a participant to add to a motion
// area via CreateMotionAreaConfiguration or UpdateMotionAreaConfiguration.
type MotionAreaParticipantRef struct {
	Resource ResourceRef `json:"resource,omitempty"`
}

// MotionAreaConfiguration represents a CLIP v2
// "motion_area_configuration" resource: a named Hue Secure detection
// zone spanning one or more cameras (Participants), which produces a
// SecurityAreaMotion or ConvenienceAreaMotion service (listed in
// Services) reporting the zone's combined motion state.
type MotionAreaConfiguration struct {
	ID           string                  `json:"id"`
	IDV1         string                  `json:"id_v1,omitempty"`
	Name         string                  `json:"name"`
	Group        ResourceRef             `json:"group"`
	Participants []MotionAreaParticipant `json:"participants"`
	// Services supports resource types "security_area_motion" and
	// "convenience_area_motion".
	Services []ResourceRef `json:"services"`
	// Health is one of: healthy, degraded, recovering, unrecoverable,
	// not_running.
	Health  string `json:"health"`
	Enabled bool   `json:"enabled"`
	Type    string `json:"type,omitempty"`
}

// MotionAreaConfigurationCreate specifies a new motion_area_configuration
// to create via CreateMotionAreaConfiguration.
type MotionAreaConfigurationCreate struct {
	Name         string                     `json:"name"`
	Group        ResourceRef                `json:"group"`
	Participants []MotionAreaParticipantRef `json:"participants"`
	Enabled      *bool                      `json:"enabled,omitempty"`
}

// MotionAreaConfigurationUpdate specifies changes to apply via
// UpdateMotionAreaConfiguration. Only non-nil/non-empty fields are sent
// to the bridge.
type MotionAreaConfigurationUpdate struct {
	Name         *string                    `json:"name,omitempty"`
	Group        *ResourceRef               `json:"group,omitempty"`
	Participants []MotionAreaParticipantRef `json:"participants,omitempty"`
	Enabled      *bool                      `json:"enabled,omitempty"`
}

// GetMotionAreaConfigurations returns all motion_area_configuration
// resources on the bridge.
func (c *Client) GetMotionAreaConfigurations(ctx context.Context) ([]MotionAreaConfiguration, error) {
	env, err := doJSON[MotionAreaConfiguration](ctx, c, http.MethodGet, "/clip/v2/resource/motion_area_configuration", nil)
	if err != nil {
		return nil, err
	}
	return env.Data, nil
}

// GetMotionAreaConfiguration returns the motion_area_configuration with
// the given resource ID. It returns ErrNotFound if no
// motion_area_configuration with that ID exists.
func (c *Client) GetMotionAreaConfiguration(ctx context.Context, id string) (*MotionAreaConfiguration, error) {
	env, err := doJSON[MotionAreaConfiguration](ctx, c, http.MethodGet, "/clip/v2/resource/motion_area_configuration/"+id, nil)
	if err != nil {
		return nil, err
	}
	if len(env.Data) == 0 {
		return nil, fmt.Errorf("huesdk: motion_area_configuration %q: %w", id, ErrNotFound)
	}
	return &env.Data[0], nil
}

// CreateMotionAreaConfiguration creates a new motion detection area
// spanning the given participants.
func (c *Client) CreateMotionAreaConfiguration(ctx context.Context, area MotionAreaConfigurationCreate) (ResourceRef, error) {
	return mutate(ctx, c, http.MethodPost, "/clip/v2/resource/motion_area_configuration", area)
}

// UpdateMotionAreaConfiguration applies update to the
// motion_area_configuration with the given resource ID.
func (c *Client) UpdateMotionAreaConfiguration(ctx context.Context, id string, update MotionAreaConfigurationUpdate) (ResourceRef, error) {
	return mutate(ctx, c, http.MethodPut, "/clip/v2/resource/motion_area_configuration/"+id, update)
}

// DeleteMotionAreaConfiguration deletes the motion_area_configuration
// with the given resource ID.
func (c *Client) DeleteMotionAreaConfiguration(ctx context.Context, id string) (ResourceRef, error) {
	return mutate(ctx, c, http.MethodDelete, "/clip/v2/resource/motion_area_configuration/"+id, nil)
}
