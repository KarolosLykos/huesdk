package huesdk

import (
	"context"
	"fmt"
	"net/http"
)

// EntertainmentSegment describes one addressable LED segment within an
// entertainment-capable device (e.g. one section of a light strip).
type EntertainmentSegment struct {
	Start  int `json:"start"`
	Length int `json:"length"`
}

// Entertainment represents a CLIP v2 "entertainment" resource: a
// device's streaming capabilities, as referenced by an
// EntertainmentConfiguration's channels. Like Bridge, its PUT body only
// accepts a `type` field re-asserting "entertainment" — there is no
// actual mutable state, so no Update method is implemented.
type Entertainment struct {
	ID                string       `json:"id"`
	IDV1              string       `json:"id_v1,omitempty"`
	Owner             ResourceRef  `json:"owner"`
	Renderer          bool         `json:"renderer"`
	RendererReference *ResourceRef `json:"renderer_reference,omitempty"`
	Proxy             bool         `json:"proxy"`
	Equalizer         bool         `json:"equalizer"`
	MaxStreams        *int         `json:"max_streams,omitempty"`
	// Segments is nil for devices that don't support per-segment
	// streaming (e.g. a single-zone bulb).
	Segments *struct {
		Configurable bool                   `json:"configurable"`
		MaxSegments  int                    `json:"max_segments"`
		Segments     []EntertainmentSegment `json:"segments"`
	} `json:"segments,omitempty"`
	Type string `json:"type,omitempty"`
}

// GetEntertainments returns all entertainment resources on the bridge.
func (c *Client) GetEntertainments(ctx context.Context) ([]Entertainment, error) {
	env, err := doJSON[Entertainment](ctx, c, http.MethodGet, "/clip/v2/resource/entertainment", nil)
	if err != nil {
		return nil, err
	}
	return env.Data, nil
}

// GetEntertainment returns the entertainment resource with the given
// resource ID. It returns ErrNotFound if no entertainment resource with
// that ID exists.
func (c *Client) GetEntertainment(ctx context.Context, id string) (*Entertainment, error) {
	env, err := doJSON[Entertainment](ctx, c, http.MethodGet, "/clip/v2/resource/entertainment/"+id, nil)
	if err != nil {
		return nil, err
	}
	if len(env.Data) == 0 {
		return nil, fmt.Errorf("huesdk: entertainment %q: %w", id, ErrNotFound)
	}
	return &env.Data[0], nil
}
