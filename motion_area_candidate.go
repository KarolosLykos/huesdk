package huesdk

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
)

// MotionAreaCandidate represents a CLIP v2 "motion_area_candidate"
// resource: a camera-detected candidate zone that can be referenced as a
// MotionAreaParticipant when creating a MotionAreaConfiguration. Like
// Bridge, its PUT body only accepts a `type` field re-asserting
// "motion_area_candidate" — there is no actual mutable state, so no
// Update method is implemented.
//
// Capabilities and Characteristics are left as raw JSON rather than
// typed Go structs: the official API reference names their item types
// (MotionAreaCapability, MotionAreaCharacteristic) but never expands
// their fields anywhere on the reference page (verified by searching the
// full page source for both type names — each appears only as a bare
// reference, with no schema definition to be found). Modeling them as
// structs would mean fabricating field names never confirmed against the
// real API. Unmarshal these into your own types if you've confirmed
// their shape against a live bridge response.
type MotionAreaCandidate struct {
	ID              string            `json:"id"`
	IDV1            string            `json:"id_v1,omitempty"`
	Owner           ResourceRef       `json:"owner"`
	Capabilities    []json.RawMessage `json:"capabilities"`
	Characteristics []json.RawMessage `json:"characteristics,omitempty"`
	Type            string            `json:"type,omitempty"`
}

// GetMotionAreaCandidates returns all motion_area_candidate resources on
// the bridge.
func (c *Client) GetMotionAreaCandidates(ctx context.Context) ([]MotionAreaCandidate, error) {
	env, err := doJSON[MotionAreaCandidate](ctx, c, http.MethodGet, "/clip/v2/resource/motion_area_candidate", nil)
	if err != nil {
		return nil, err
	}
	return env.Data, nil
}

// GetMotionAreaCandidate returns the motion_area_candidate with the
// given resource ID. It returns ErrNotFound if no motion_area_candidate
// with that ID exists.
func (c *Client) GetMotionAreaCandidate(ctx context.Context, id string) (*MotionAreaCandidate, error) {
	env, err := doJSON[MotionAreaCandidate](ctx, c, http.MethodGet, "/clip/v2/resource/motion_area_candidate/"+id, nil)
	if err != nil {
		return nil, err
	}
	if len(env.Data) == 0 {
		return nil, fmt.Errorf("huesdk: motion_area_candidate %q: %w", id, ErrNotFound)
	}
	return &env.Data[0], nil
}
