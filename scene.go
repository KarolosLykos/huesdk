package huesdk

import (
	"context"
	"fmt"
	"net/http"
)

// SceneMetadata is the name/image/appdata configuration for a scene.
type SceneMetadata struct {
	Name string `json:"name,omitempty"`
	// Image references a public_image resource used as the scene's icon.
	Image *ResourceRef `json:"image,omitempty"`
	// AppData is an opaque string reserved for the controlling app's own use.
	AppData string `json:"appdata,omitempty"`
}

// SceneActionState specifies the light state a scene action applies to
// its target. Fields cover the common case (power, brightness, color,
// color temperature); the CLIP v2 scene action schema also supports
// gradient and effects, which are not yet modeled here.
type SceneActionState struct {
	On               *OnState                     `json:"on,omitempty"`
	Dimming          *Dimming                     `json:"dimming,omitempty"`
	Color            *LightColorUpdate            `json:"color,omitempty"`
	ColorTemperature *LightColorTemperatureUpdate `json:"color_temperature,omitempty"`
}

// SceneAction stores the state one target (typically a light) should be
// set to when the scene is recalled.
type SceneAction struct {
	Target ResourceRef      `json:"target"`
	Action SceneActionState `json:"action"`
}

// SceneRecall triggers a scene, changing its target lights to the
// scene's stored states, or (in a Scene's read response) reports its
// current activation state.
type SceneRecall struct {
	// Action is one of: active, dynamic_palette, static.
	Action string `json:"action,omitempty"`
	// Duration is the transition time in milliseconds.
	Duration *int `json:"duration,omitempty"`
	// Dimming overrides the scene's stored brightness for this recall.
	Dimming *Dimming `json:"dimming,omitempty"`
}

// Scene represents a CLIP v2 "scene" resource: a stored set of light
// states that can be recalled together. Fields cover the common case;
// the CLIP v2 schema also supports dynamic-palette fields (palette,
// mapping) for auto-cycling scenes, which are not yet modeled here.
type Scene struct {
	ID          string        `json:"id"`
	IDV1        string        `json:"id_v1,omitempty"`
	Actions     []SceneAction `json:"actions"`
	Metadata    SceneMetadata `json:"metadata"`
	Group       ResourceRef   `json:"group"`
	Speed       float64       `json:"speed"`
	AutoDynamic bool          `json:"auto_dynamic"`
	// Status is nil until the bridge has reported the scene's activation
	// state at least once.
	Status *struct {
		Active string `json:"active,omitempty"`
	} `json:"status,omitempty"`
	Type string `json:"type,omitempty"`
}

// SceneCreate specifies a new scene to create via CreateScene.
type SceneCreate struct {
	Actions  []SceneAction `json:"actions"`
	Metadata SceneMetadata `json:"metadata"`
	Group    ResourceRef   `json:"group"`
}

// SceneUpdate specifies changes to apply to a scene via UpdateScene. Only
// non-nil/non-empty fields are sent to the bridge. Set Recall to trigger
// the scene (see RecallScene for a convenience wrapper).
type SceneUpdate struct {
	Actions  []SceneAction  `json:"actions,omitempty"`
	Recall   *SceneRecall   `json:"recall,omitempty"`
	Metadata *SceneMetadata `json:"metadata,omitempty"`
}

// GetScenes returns all scenes on the bridge.
func (c *Client) GetScenes(ctx context.Context) ([]Scene, error) {
	env, err := doJSON[Scene](ctx, c, http.MethodGet, "/clip/v2/resource/scene", nil)
	if err != nil {
		return nil, err
	}
	return env.Data, nil
}

// GetScene returns the scene with the given resource ID. It returns
// ErrNotFound if no scene with that ID exists.
func (c *Client) GetScene(ctx context.Context, id string) (*Scene, error) {
	env, err := doJSON[Scene](ctx, c, http.MethodGet, "/clip/v2/resource/scene/"+id, nil)
	if err != nil {
		return nil, err
	}
	if len(env.Data) == 0 {
		return nil, fmt.Errorf("huesdk: scene %q: %w", id, ErrNotFound)
	}
	return &env.Data[0], nil
}

// CreateScene creates a new scene storing the given per-target actions.
func (c *Client) CreateScene(ctx context.Context, scene SceneCreate) (ResourceRef, error) {
	return mutate(ctx, c, http.MethodPost, "/clip/v2/resource/scene", scene)
}

// UpdateScene applies update to the scene with the given resource ID.
func (c *Client) UpdateScene(ctx context.Context, id string, update SceneUpdate) (ResourceRef, error) {
	return mutate(ctx, c, http.MethodPut, "/clip/v2/resource/scene/"+id, update)
}

// RecallScene activates the scene with the given resource ID, changing
// its target lights to the scene's stored states. This is a convenience
// wrapper around UpdateScene with Recall set.
func (c *Client) RecallScene(ctx context.Context, id string, recall SceneRecall) (ResourceRef, error) {
	return c.UpdateScene(ctx, id, SceneUpdate{Recall: &recall})
}

// DeleteScene deletes the scene with the given resource ID.
func (c *Client) DeleteScene(ctx context.Context, id string) (ResourceRef, error) {
	return mutate(ctx, c, http.MethodDelete, "/clip/v2/resource/scene/"+id, nil)
}
