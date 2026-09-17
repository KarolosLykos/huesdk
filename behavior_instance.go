package huesdk

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
)

// BehaviorInstanceMetadata is the name configuration for a behavior
// instance.
type BehaviorInstanceMetadata struct {
	Name string `json:"name,omitempty"`
}

// BehaviorInstanceDependee describes another resource a behavior
// instance depends on.
type BehaviorInstanceDependee struct {
	Type   string      `json:"type"`
	Target ResourceRef `json:"target"`
	// Level is the dependency's criticality, e.g. "critical".
	Level string `json:"level"`
}

// BehaviorInstance represents a CLIP v2 "behavior_instance" resource: a
// running instance of a BehaviorScript or BehaviorScriptFormula (i.e. a
// configured automation).
//
// Configuration and State are each raw JSON since their shape is
// defined by the referenced script's configuration_schema/state_schema,
// not by this SDK.
type BehaviorInstance struct {
	ID            string                     `json:"id"`
	IDV1          string                     `json:"id_v1,omitempty"`
	ScriptID      string                     `json:"script_id"`
	Enabled       bool                       `json:"enabled"`
	State         json.RawMessage            `json:"state,omitempty"`
	Configuration json.RawMessage            `json:"configuration"`
	Dependees     []BehaviorInstanceDependee `json:"dependees,omitempty"`
	// Status is one of: initializing, running, disabled, and other
	// bridge-defined values.
	Status       string                   `json:"status,omitempty"`
	LastError    string                   `json:"last_error,omitempty"`
	Metadata     BehaviorInstanceMetadata `json:"metadata,omitempty"`
	MigratedFrom string                   `json:"migrated_from,omitempty"`
	Type         string                   `json:"type,omitempty"`
}

// BehaviorInstanceCreate specifies a new behavior_instance to create via
// CreateBehaviorInstance.
type BehaviorInstanceCreate struct {
	ScriptID      string                    `json:"script_id"`
	Enabled       bool                      `json:"enabled"`
	Configuration json.RawMessage           `json:"configuration"`
	Metadata      *BehaviorInstanceMetadata `json:"metadata,omitempty"`
}

// BehaviorInstanceUpdate specifies changes to apply via
// UpdateBehaviorInstance. Only non-nil fields are sent to the bridge.
type BehaviorInstanceUpdate struct {
	Enabled       *bool                     `json:"enabled,omitempty"`
	Configuration json.RawMessage           `json:"configuration,omitempty"`
	Trigger       json.RawMessage           `json:"trigger,omitempty"`
	Metadata      *BehaviorInstanceMetadata `json:"metadata,omitempty"`
}

// GetBehaviorInstances returns all behavior_instance resources on the
// bridge.
func (c *Client) GetBehaviorInstances(ctx context.Context) ([]BehaviorInstance, error) {
	env, err := doJSON[BehaviorInstance](ctx, c, http.MethodGet, "/clip/v2/resource/behavior_instance", nil)
	if err != nil {
		return nil, err
	}
	return env.Data, nil
}

// GetBehaviorInstance returns the behavior_instance with the given
// resource ID. It returns ErrNotFound if no behavior_instance with that
// ID exists.
func (c *Client) GetBehaviorInstance(ctx context.Context, id string) (*BehaviorInstance, error) {
	env, err := doJSON[BehaviorInstance](ctx, c, http.MethodGet, "/clip/v2/resource/behavior_instance/"+id, nil)
	if err != nil {
		return nil, err
	}
	if len(env.Data) == 0 {
		return nil, fmt.Errorf("huesdk: behavior_instance %q: %w", id, ErrNotFound)
	}
	return &env.Data[0], nil
}

// CreateBehaviorInstance creates a new automation instance from the
// script identified by create.ScriptID.
func (c *Client) CreateBehaviorInstance(ctx context.Context, create BehaviorInstanceCreate) (ResourceRef, error) {
	return mutate(ctx, c, http.MethodPost, "/clip/v2/resource/behavior_instance", create)
}

// UpdateBehaviorInstance applies update to the behavior_instance with
// the given resource ID.
func (c *Client) UpdateBehaviorInstance(ctx context.Context, id string, update BehaviorInstanceUpdate) (ResourceRef, error) {
	return mutate(ctx, c, http.MethodPut, "/clip/v2/resource/behavior_instance/"+id, update)
}

// DeleteBehaviorInstance deletes the behavior_instance with the given
// resource ID.
func (c *Client) DeleteBehaviorInstance(ctx context.Context, id string) (ResourceRef, error) {
	return mutate(ctx, c, http.MethodDelete, "/clip/v2/resource/behavior_instance/"+id, nil)
}
