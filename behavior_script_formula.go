package huesdk

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
)

// BehaviorScriptFormula represents a CLIP v2 "behavior_script_formula"
// resource: a user-authored HSL (Hue Scripting Language) automation
// script, as opposed to BehaviorScript's firmware-embedded scripts.
// Formula creation is currently restricted by the bridge for most
// application keys.
type BehaviorScriptFormula struct {
	ID                  string                 `json:"id"`
	IDV1                string                 `json:"id_v1,omitempty"`
	Description         string                 `json:"description"`
	ConfigurationSchema json.RawMessage        `json:"configuration_schema,omitempty"`
	TriggerSchema       json.RawMessage        `json:"trigger_schema,omitempty"`
	StateSchema         json.RawMessage        `json:"state_schema,omitempty"`
	Version             string                 `json:"version,omitempty"`
	Metadata            BehaviorScriptMetadata `json:"metadata"`
	SupportedFeatures   []string               `json:"supported_features,omitempty"`
	MaxNumberInstances  *int                   `json:"max_number_instances,omitempty"`
	// Language is the script language, e.g. "hsl".
	Language string          `json:"language,omitempty"`
	Content  json.RawMessage `json:"content,omitempty"`
	Type     string          `json:"type,omitempty"`
}

// BehaviorScriptFormulaCreate specifies a new behavior_script_formula to
// create via CreateBehaviorScriptFormula.
type BehaviorScriptFormulaCreate struct {
	Description         string                 `json:"description"`
	ConfigurationSchema json.RawMessage        `json:"configuration_schema"`
	TriggerSchema       json.RawMessage        `json:"trigger_schema,omitempty"`
	StateSchema         json.RawMessage        `json:"state_schema,omitempty"`
	Metadata            BehaviorScriptMetadata `json:"metadata,omitempty"`
	Language            string                 `json:"language,omitempty"`
	Content             json.RawMessage        `json:"content,omitempty"`
}

// GetBehaviorScriptFormulas returns all behavior_script_formula
// resources on the bridge.
func (c *Client) GetBehaviorScriptFormulas(ctx context.Context) ([]BehaviorScriptFormula, error) {
	env, err := doJSON[BehaviorScriptFormula](ctx, c, http.MethodGet, "/clip/v2/resource/behavior_script_formula", nil)
	if err != nil {
		return nil, err
	}
	return env.Data, nil
}

// GetBehaviorScriptFormula returns the behavior_script_formula with the
// given resource ID. It returns ErrNotFound if no
// behavior_script_formula with that ID exists.
func (c *Client) GetBehaviorScriptFormula(ctx context.Context, id string) (*BehaviorScriptFormula, error) {
	env, err := doJSON[BehaviorScriptFormula](ctx, c, http.MethodGet, "/clip/v2/resource/behavior_script_formula/"+id, nil)
	if err != nil {
		return nil, err
	}
	if len(env.Data) == 0 {
		return nil, fmt.Errorf("huesdk: behavior_script_formula %q: %w", id, ErrNotFound)
	}
	return &env.Data[0], nil
}

// CreateBehaviorScriptFormula creates a new user-authored script. The
// bridge currently restricts formula creation for most application
// keys; expect this to return an error unless yours has been granted
// access.
func (c *Client) CreateBehaviorScriptFormula(ctx context.Context, formula BehaviorScriptFormulaCreate) (ResourceRef, error) {
	return mutate(ctx, c, http.MethodPost, "/clip/v2/resource/behavior_script_formula", formula)
}

// DeleteBehaviorScriptFormula deletes the behavior_script_formula with
// the given resource ID. Deleting a formula also deletes any
// BehaviorInstance that references it.
func (c *Client) DeleteBehaviorScriptFormula(ctx context.Context, id string) (ResourceRef, error) {
	return mutate(ctx, c, http.MethodDelete, "/clip/v2/resource/behavior_script_formula/"+id, nil)
}
