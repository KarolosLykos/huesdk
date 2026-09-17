package huesdk

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
)

// BehaviorScriptMetadata is the name/category configuration for a
// behavior script.
type BehaviorScriptMetadata struct {
	Name string `json:"name,omitempty"`
	// Category is one of: automation, entertainment, accessory, and
	// other bridge-defined values.
	Category string `json:"category,omitempty"`
}

// BehaviorScript represents a CLIP v2 "behavior_script" resource: a
// firmware-embedded automation script that can be instantiated as a
// BehaviorInstance. It is read-only and discovery-only — scripts ship
// with the bridge firmware.
//
// ConfigurationSchema, TriggerSchema, and StateSchema are each a JSON
// Schema document describing the shape a BehaviorInstance's
// Configuration/State must take for this script; they are left as raw
// JSON since their shape is entirely script-defined.
type BehaviorScript struct {
	ID                  string                 `json:"id"`
	IDV1                string                 `json:"id_v1,omitempty"`
	Description         string                 `json:"description,omitempty"`
	ConfigurationSchema json.RawMessage        `json:"configuration_schema,omitempty"`
	TriggerSchema       json.RawMessage        `json:"trigger_schema,omitempty"`
	StateSchema         json.RawMessage        `json:"state_schema,omitempty"`
	Version             string                 `json:"version,omitempty"`
	Metadata            BehaviorScriptMetadata `json:"metadata"`
	SupportedFeatures   []string               `json:"supported_features,omitempty"`
	MaxNumberInstances  *int                   `json:"max_number_instances,omitempty"`
	Type                string                 `json:"type,omitempty"`
}

// GetBehaviorScripts returns all behavior_script resources on the
// bridge.
func (c *Client) GetBehaviorScripts(ctx context.Context) ([]BehaviorScript, error) {
	env, err := doJSON[BehaviorScript](ctx, c, http.MethodGet, "/clip/v2/resource/behavior_script", nil)
	if err != nil {
		return nil, err
	}
	return env.Data, nil
}

// GetBehaviorScript returns the behavior_script with the given resource
// ID. It returns ErrNotFound if no behavior_script with that ID exists.
func (c *Client) GetBehaviorScript(ctx context.Context, id string) (*BehaviorScript, error) {
	env, err := doJSON[BehaviorScript](ctx, c, http.MethodGet, "/clip/v2/resource/behavior_script/"+id, nil)
	if err != nil {
		return nil, err
	}
	if len(env.Data) == 0 {
		return nil, fmt.Errorf("huesdk: behavior_script %q: %w", id, ErrNotFound)
	}
	return &env.Data[0], nil
}
