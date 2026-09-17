package huesdk

import (
	"context"
	"fmt"
	"net/http"
)

// Contact represents a CLIP v2 "contact" sensor resource (e.g. an
// open/close sensor on a door or window).
type Contact struct {
	ID      string      `json:"id"`
	IDV1    string      `json:"id_v1,omitempty"`
	Owner   ResourceRef `json:"owner"`
	Enabled bool        `json:"enabled"`
	// ContactReport is nil until the sensor has reported at least once.
	ContactReport *struct {
		Changed string `json:"changed"`
		// State is "contact" or "no_contact".
		State string `json:"state"`
	} `json:"contact_report,omitempty"`
	Type string `json:"type,omitempty"`
}

// GetContactSensors returns all contact sensors on the bridge.
func (c *Client) GetContactSensors(ctx context.Context) ([]Contact, error) {
	env, err := doJSON[Contact](ctx, c, http.MethodGet, "/clip/v2/resource/contact", nil)
	if err != nil {
		return nil, err
	}
	return env.Data, nil
}

// GetContactSensor returns the contact sensor with the given resource ID.
// It returns ErrNotFound if no contact sensor with that ID exists.
func (c *Client) GetContactSensor(ctx context.Context, id string) (*Contact, error) {
	env, err := doJSON[Contact](ctx, c, http.MethodGet, "/clip/v2/resource/contact/"+id, nil)
	if err != nil {
		return nil, err
	}
	if len(env.Data) == 0 {
		return nil, fmt.Errorf("huesdk: contact sensor %q: %w", id, ErrNotFound)
	}
	return &env.Data[0], nil
}

// UpdateContactSensor applies update to the contact sensor with the given
// resource ID.
func (c *Client) UpdateContactSensor(ctx context.Context, id string, update EnabledUpdate) (ResourceRef, error) {
	return mutate(ctx, c, http.MethodPut, "/clip/v2/resource/contact/"+id, update)
}
