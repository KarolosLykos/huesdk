package huesdk

import (
	"context"
	"fmt"
	"net/http"
)

// SmartSceneClockTime is a time of day within a SmartSceneTimePoint.
// All three fields are required by the bridge's schema (a request
// without "second" is rejected with a json-schema validation error,
// confirmed against a real bridge), so none of them are omitempty --
// Second is usually 0 and must still be sent.
type SmartSceneClockTime struct {
	Hour   int `json:"hour"`
	Minute int `json:"minute"`
	Second int `json:"second"`
}

// SmartSceneTimePoint specifies when a smart scene timeslot begins:
// either a fixed time of day or the local sunset.
type SmartSceneTimePoint struct {
	// Kind is "time" or "sunset".
	Kind string `json:"kind"`
	// Time is set when Kind is "time".
	Time *SmartSceneClockTime `json:"time,omitempty"`
}

// SmartSceneTimeslot is one scheduled scene change within a day.
type SmartSceneTimeslot struct {
	StartTime SmartSceneTimePoint `json:"start_time"`
	// Target is the scene to recall when this timeslot starts.
	Target ResourceRef `json:"target"`
}

// SmartSceneDayTimeslots groups an ordered list of timeslots that recur
// on the given weekdays.
type SmartSceneDayTimeslots struct {
	Timeslots []SmartSceneTimeslot `json:"timeslots"`
	// Recurrence lists the weekdays this group applies to, e.g.
	// "monday", "tuesday".
	Recurrence []string `json:"recurrence"`
}

// SmartSceneRecall activates or deactivates a smart scene's schedule.
type SmartSceneRecall struct {
	// Action is "activate" or "deactivate".
	Action string `json:"action,omitempty"`
}

// SmartScene represents a CLIP v2 "smart_scene" resource: a weekly
// schedule that automatically recalls different scenes throughout the
// day.
type SmartScene struct {
	ID                 string                   `json:"id"`
	IDV1               string                   `json:"id_v1,omitempty"`
	Metadata           SceneMetadata            `json:"metadata"`
	Group              ResourceRef              `json:"group"`
	WeekTimeslots      []SmartSceneDayTimeslots `json:"week_timeslots"`
	TransitionDuration int                      `json:"transition_duration,omitempty"`
	// ActiveTimeslot is nil when the smart scene is inactive.
	ActiveTimeslot *struct {
		TimeslotID int    `json:"timeslot_id"`
		Weekday    string `json:"weekday"`
	} `json:"active_timeslot,omitempty"`
	// State is "active" or "inactive".
	State string `json:"state,omitempty"`
	Type  string `json:"type,omitempty"`
}

// SmartSceneCreate specifies a new smart_scene to create via
// CreateSmartScene.
type SmartSceneCreate struct {
	Metadata      SceneMetadata            `json:"metadata"`
	Group         ResourceRef              `json:"group"`
	WeekTimeslots []SmartSceneDayTimeslots `json:"week_timeslots"`
}

// SmartSceneUpdate specifies changes to apply to a smart_scene via
// UpdateSmartScene. Only non-nil/non-empty fields are sent to the
// bridge. Set Recall to activate or deactivate the schedule (see
// RecallSmartScene for a convenience wrapper).
type SmartSceneUpdate struct {
	Metadata      *SceneMetadata           `json:"metadata,omitempty"`
	WeekTimeslots []SmartSceneDayTimeslots `json:"week_timeslots,omitempty"`
	Recall        *SmartSceneRecall        `json:"recall,omitempty"`
}

// GetSmartScenes returns all smart_scene resources on the bridge.
func (c *Client) GetSmartScenes(ctx context.Context) ([]SmartScene, error) {
	env, err := doJSON[SmartScene](ctx, c, http.MethodGet, "/clip/v2/resource/smart_scene", nil)
	if err != nil {
		return nil, err
	}
	return env.Data, nil
}

// GetSmartScene returns the smart_scene with the given resource ID. It
// returns ErrNotFound if no smart_scene with that ID exists.
func (c *Client) GetSmartScene(ctx context.Context, id string) (*SmartScene, error) {
	env, err := doJSON[SmartScene](ctx, c, http.MethodGet, "/clip/v2/resource/smart_scene/"+id, nil)
	if err != nil {
		return nil, err
	}
	if len(env.Data) == 0 {
		return nil, fmt.Errorf("huesdk: smart_scene %q: %w", id, ErrNotFound)
	}
	return &env.Data[0], nil
}

// CreateSmartScene creates a new smart_scene with the given weekly
// schedule.
func (c *Client) CreateSmartScene(ctx context.Context, scene SmartSceneCreate) (ResourceRef, error) {
	return mutate(ctx, c, http.MethodPost, "/clip/v2/resource/smart_scene", scene)
}

// UpdateSmartScene applies update to the smart_scene with the given
// resource ID.
func (c *Client) UpdateSmartScene(ctx context.Context, id string, update SmartSceneUpdate) (ResourceRef, error) {
	return mutate(ctx, c, http.MethodPut, "/clip/v2/resource/smart_scene/"+id, update)
}

// RecallSmartScene activates or deactivates the smart_scene with the
// given resource ID. This is a convenience wrapper around
// UpdateSmartScene with Recall set.
func (c *Client) RecallSmartScene(ctx context.Context, id string, recall SmartSceneRecall) (ResourceRef, error) {
	return c.UpdateSmartScene(ctx, id, SmartSceneUpdate{Recall: &recall})
}

// DeleteSmartScene deletes the smart_scene with the given resource ID.
func (c *Client) DeleteSmartScene(ctx context.Context, id string) (ResourceRef, error) {
	return mutate(ctx, c, http.MethodDelete, "/clip/v2/resource/smart_scene/"+id, nil)
}
