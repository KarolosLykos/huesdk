package huesdk

import (
	"context"
	"fmt"
	"net/http"
)

// Geolocation represents a CLIP v2 "geolocation" resource: the bridge's
// configured location, used for sunset-based automations.
type Geolocation struct {
	ID           string `json:"id"`
	IDV1         string `json:"id_v1,omitempty"`
	IsConfigured bool   `json:"is_configured"`
	// SunToday is nil until the bridge has a location configured.
	SunToday *struct {
		SunsetTime string `json:"sunset_time"`
		// DayType is one of: normal_day, polar_day, polar_night.
		DayType string `json:"day_type"`
	} `json:"sun_today,omitempty"`
	Type string `json:"type,omitempty"`
}

// GeolocationUpdate sets the bridge's location via UpdateGeolocation.
type GeolocationUpdate struct {
	Longitude float64 `json:"longitude"`
	Latitude  float64 `json:"latitude"`
}

// GetGeolocations returns all geolocation resources on the bridge
// (normally exactly one).
func (c *Client) GetGeolocations(ctx context.Context) ([]Geolocation, error) {
	env, err := doJSON[Geolocation](ctx, c, http.MethodGet, "/clip/v2/resource/geolocation", nil)
	if err != nil {
		return nil, err
	}
	return env.Data, nil
}

// GetGeolocation returns the geolocation resource with the given
// resource ID. It returns ErrNotFound if no geolocation with that ID
// exists.
func (c *Client) GetGeolocation(ctx context.Context, id string) (*Geolocation, error) {
	env, err := doJSON[Geolocation](ctx, c, http.MethodGet, "/clip/v2/resource/geolocation/"+id, nil)
	if err != nil {
		return nil, err
	}
	if len(env.Data) == 0 {
		return nil, fmt.Errorf("huesdk: geolocation %q: %w", id, ErrNotFound)
	}
	return &env.Data[0], nil
}

// UpdateGeolocation sets the bridge's location.
func (c *Client) UpdateGeolocation(ctx context.Context, id string, update GeolocationUpdate) (ResourceRef, error) {
	return mutate(ctx, c, http.MethodPut, "/clip/v2/resource/geolocation/"+id, update)
}
