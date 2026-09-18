package huesdk

import (
	"context"
	"fmt"
	"net/http"
)

// EntertainmentStreamProxy configures which node relays a streaming
// session's data to this entertainment configuration's lights.
type EntertainmentStreamProxy struct {
	// Mode is "auto" or "manual".
	Mode string       `json:"mode"`
	Node *ResourceRef `json:"node,omitempty"`
}

// Position is a 3D coordinate (each axis in the range -1 to 1)
// describing a light's physical placement for entertainment streaming.
type Position struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
	Z float64 `json:"z"`
}

// EntertainmentChannelMember references one segment of an entertainment
// service (RType "entertainment" — see Entertainment, not the light
// service itself) contributing to an entertainment channel.
type EntertainmentChannelMember struct {
	Service ResourceRef `json:"service"`
	Index   int         `json:"index"`
}

// EntertainmentChannel is one streamable channel within an entertainment
// configuration, combining one or more light segments (Members) that
// share a physical Position.
type EntertainmentChannel struct {
	ChannelID int                          `json:"channel_id"`
	Position  Position                     `json:"position"`
	Members   []EntertainmentChannelMember `json:"members"`
}

// EntertainmentServiceLocation places one light's entertainment service
// at one or two 3D positions (two for a light strip spanning a range).
//
// Service must reference the light's "entertainment" resource (RType
// "entertainment", RID from Entertainment.ID — see GetEntertainments),
// not the light resource itself (RType "light"): the bridge rejects
// entertainment_configuration creation with "Unable to verify
// Entertainment Configuration locations" otherwise. Only lights whose
// owning device has a renderer-capable entertainment resource support
// streaming; correlate Light.Owner.RID with Entertainment.Owner.RID to
// find them (see the entertainment-streaming example).
type EntertainmentServiceLocation struct {
	Service ResourceRef `json:"service"`
	// Position is nil unless the bridge has computed an average/primary
	// position from Positions.
	Position           *Position  `json:"position,omitempty"`
	Positions          []Position `json:"positions"`
	EqualizationFactor float64    `json:"equalization_factor,omitempty"`
}

// EntertainmentLocations places every entertainment service used by an
// entertainment configuration in 3D space.
type EntertainmentLocations struct {
	ServiceLocations []EntertainmentServiceLocation `json:"service_locations"`
}

// EntertainmentMetadata is the name configuration for an entertainment
// configuration.
type EntertainmentMetadata struct {
	Name string `json:"name"`
}

// EntertainmentConfiguration represents a CLIP v2
// "entertainment_configuration" resource: a named streaming session
// definition mapping light positions to channels.
//
// huesdk manages this resource's full lifecycle over the regular CLIP v2
// REST API (List/Get/Create/Update/Delete, plus Action to start/stop a
// session at the REST level), but does not implement the Hue
// Entertainment streaming protocol itself — sending real-time color data
// over the resulting DTLS/UDP session. See StartEntertainmentStream for
// details.
type EntertainmentConfiguration struct {
	ID       string                `json:"id"`
	IDV1     string                `json:"id_v1,omitempty"`
	Metadata EntertainmentMetadata `json:"metadata"`
	// ConfigurationType is one of: screen, monitor, music, 3dspace,
	// other.
	ConfigurationType string `json:"configuration_type"`
	// Status is "active" or "inactive".
	Status         string                   `json:"status"`
	ActiveStreamer *ResourceRef             `json:"active_streamer,omitempty"`
	StreamProxy    EntertainmentStreamProxy `json:"stream_proxy"`
	Channels       []EntertainmentChannel   `json:"channels"`
	Locations      EntertainmentLocations   `json:"locations"`
	LightServices  []ResourceRef            `json:"light_services,omitempty"`
	Type           string                   `json:"type,omitempty"`
}

// EntertainmentConfigurationCreate specifies a new
// entertainment_configuration to create via
// CreateEntertainmentConfiguration.
type EntertainmentConfigurationCreate struct {
	Metadata EntertainmentMetadata `json:"metadata"`
	// ConfigurationType is one of: screen, monitor, music, 3dspace,
	// other.
	ConfigurationType string                    `json:"configuration_type"`
	StreamProxy       *EntertainmentStreamProxy `json:"stream_proxy,omitempty"`
	Locations         EntertainmentLocations    `json:"locations"`
}

// EntertainmentConfigurationUpdate specifies changes to apply via
// UpdateEntertainmentConfiguration. Only non-nil/non-empty fields are
// sent to the bridge. Set Action to start or stop a streaming session
// (see StartEntertainmentStream/StopEntertainmentStream for convenience
// wrappers).
type EntertainmentConfigurationUpdate struct {
	Metadata          *EntertainmentMetadata `json:"metadata,omitempty"`
	ConfigurationType string                 `json:"configuration_type,omitempty"`
	// Action is "start" or "stop".
	Action      string                    `json:"action,omitempty"`
	StreamProxy *EntertainmentStreamProxy `json:"stream_proxy,omitempty"`
	Locations   *EntertainmentLocations   `json:"locations,omitempty"`
}

// GetEntertainmentConfigurations returns all entertainment_configuration
// resources on the bridge.
func (c *Client) GetEntertainmentConfigurations(ctx context.Context) ([]EntertainmentConfiguration, error) {
	env, err := doJSON[EntertainmentConfiguration](ctx, c, http.MethodGet, "/clip/v2/resource/entertainment_configuration", nil)
	if err != nil {
		return nil, err
	}
	return env.Data, nil
}

// GetEntertainmentConfiguration returns the entertainment_configuration
// with the given resource ID. It returns ErrNotFound if no
// entertainment_configuration with that ID exists.
func (c *Client) GetEntertainmentConfiguration(ctx context.Context, id string) (*EntertainmentConfiguration, error) {
	env, err := doJSON[EntertainmentConfiguration](ctx, c, http.MethodGet, "/clip/v2/resource/entertainment_configuration/"+id, nil)
	if err != nil {
		return nil, err
	}
	if len(env.Data) == 0 {
		return nil, fmt.Errorf("huesdk: entertainment_configuration %q: %w", id, ErrNotFound)
	}
	return &env.Data[0], nil
}

// CreateEntertainmentConfiguration creates a new entertainment_configuration.
func (c *Client) CreateEntertainmentConfiguration(ctx context.Context, config EntertainmentConfigurationCreate) (ResourceRef, error) {
	return mutate(ctx, c, http.MethodPost, "/clip/v2/resource/entertainment_configuration", config)
}

// UpdateEntertainmentConfiguration applies update to the
// entertainment_configuration with the given resource ID.
func (c *Client) UpdateEntertainmentConfiguration(ctx context.Context, id string, update EntertainmentConfigurationUpdate) (ResourceRef, error) {
	return mutate(ctx, c, http.MethodPut, "/clip/v2/resource/entertainment_configuration/"+id, update)
}

// DeleteEntertainmentConfiguration deletes the entertainment_configuration
// with the given resource ID.
func (c *Client) DeleteEntertainmentConfiguration(ctx context.Context, id string) (ResourceRef, error) {
	return mutate(ctx, c, http.MethodDelete, "/clip/v2/resource/entertainment_configuration/"+id, nil)
}

// StartEntertainmentStream tells the bridge a client is about to open a
// real-time streaming session for this entertainment configuration.
//
// This performs only the REST-level handshake (PUT .../entertainment_configuration/{id}
// with {"action":"start"}); it does not itself open the DTLS streaming
// connection. Wait for the configuration's Status to become "active"
// (poll GetEntertainmentConfiguration), then call
// Client.DialEntertainmentStream. Call StopEntertainmentStream when done,
// whether or not you went on to stream.
func (c *Client) StartEntertainmentStream(ctx context.Context, id string) (ResourceRef, error) {
	return c.UpdateEntertainmentConfiguration(ctx, id, EntertainmentConfigurationUpdate{Action: "start"})
}

// StopEntertainmentStream ends a streaming session started with
// StartEntertainmentStream.
func (c *Client) StopEntertainmentStream(ctx context.Context, id string) (ResourceRef, error) {
	return c.UpdateEntertainmentConfiguration(ctx, id, EntertainmentConfigurationUpdate{Action: "stop"})
}
