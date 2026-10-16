package huesdk

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
)

// eventStreamInitialBackoff and eventStreamMaxBackoff bound the delay
// between reconnect attempts after the eventstream connection drops.
// Backoff resets to the initial value once a connection has stayed up
// longer than the max backoff, so a connection that's otherwise healthy
// and just happened to drop once doesn't creep toward ever-longer
// reconnect delays.
const (
	eventStreamInitialBackoff = 1 * time.Second
	eventStreamMaxBackoff     = 30 * time.Second
)

// EventType is the kind of change an Event reports. Only EventUpdate has
// been observed and exercised against a real bridge; EventAdd/EventDelete/
// EventError are the documented values for resource creation, deletion,
// and stream-level errors, but parsing them has not been verified live
// (no resource was created/deleted during capture) -- Event.Type still
// passes through whatever string the bridge sends, so an event of one of
// these kinds is never dropped, just not specially interpreted.
type EventType string

const (
	EventUpdate EventType = "update"
	EventAdd    EventType = "add"
	EventDelete EventType = "delete"
	EventError  EventType = "error"
)

// Event is one entry from the eventstream's "data:" payload, which is
// always a JSON array of these -- confirmed live, a single SSE message
// can carry more than one Event (e.g. toggling a light produced one
// message containing both the light's own update and its room/zone's
// grouped_light cascade together).
type Event struct {
	ID           string          `json:"id"`
	Type         EventType       `json:"type"`
	CreationTime time.Time       `json:"creationtime"`
	Data         []ResourceEvent `json:"data"`
}

// ResourceEvent is one resource's delta within an Event. Unlike the
// fixed-shape REST GET responses, the eventstream sends a different
// sparse subset of fields depending on what actually changed (confirmed
// live: a brightness-only change carries just "dimming", nothing else) --
// so only the fields present on every delta regardless of resource type
// are pulled out directly; everything else stays in Raw for Decode.
type ResourceEvent struct {
	ID    string
	IDV1  string
	RType string
	Owner *ResourceRef
	Raw   json.RawMessage
}

// Decode unmarshals the resource's raw delta into v, e.g. a *LightEvent
// for an RType of "light". Fields the delta didn't include are left
// untouched on v, so a pointer-typed destination (as LightEvent and
// GroupedLightEvent are) can distinguish "not present in this delta"
// from "explicitly set to zero."
func (r ResourceEvent) Decode(v any) error {
	return json.Unmarshal(r.Raw, v)
}

func (r *ResourceEvent) UnmarshalJSON(data []byte) error {
	var shape struct {
		ID    string       `json:"id"`
		IDV1  string       `json:"id_v1,omitempty"`
		RType string       `json:"type,omitempty"`
		Owner *ResourceRef `json:"owner,omitempty"`
	}
	if err := json.Unmarshal(data, &shape); err != nil {
		return fmt.Errorf("huesdk: decode eventstream resource: %w", err)
	}
	r.ID, r.IDV1, r.RType, r.Owner = shape.ID, shape.IDV1, shape.RType, shape.Owner
	r.Raw = append(json.RawMessage(nil), data...)
	return nil
}

// LightEvent is the sparse set of fields a "light" ResourceEvent's delta
// may carry. Every field is a pointer, mirroring LightUpdate's own
// "nil = not present" convention, so a partial delta is never confused
// with an explicit zero value.
type LightEvent struct {
	On      *OnState `json:"on,omitempty"`
	Dimming *Dimming `json:"dimming,omitempty"`
	Color   *struct {
		XY XY `json:"xy"`
	} `json:"color,omitempty"`
	ColorTemperature *struct {
		Mirek      *int `json:"mirek"`
		MirekValid bool `json:"mirek_valid,omitempty"`
	} `json:"color_temperature,omitempty"`
}

// GroupedLightEvent is the sparse set of fields a "grouped_light"
// ResourceEvent's delta may carry.
type GroupedLightEvent struct {
	On      *OnState `json:"on,omitempty"`
	Dimming *Dimming `json:"dimming,omitempty"`
}

// Events opens the CLIP v2 eventstream (GET /eventstream/clip/v2) and
// returns a channel of parsed Events plus a channel of connection errors.
// It reconnects automatically, with capped exponential backoff, whenever
// the stream's underlying connection fails or is closed by the bridge --
// every disconnect is reported on the returned error channel (never
// silently retried) before the next attempt. There is no replay of
// events missed while disconnected: resuming via the bridge's own "id:"
// field (akin to SSE's Last-Event-ID) has not been attempted or verified
// against real hardware, so Events only ever subscribes live.
//
// Both channels are closed once ctx is canceled, which is also the only
// way to stop reconnecting.
func (c *Client) Events(ctx context.Context) (<-chan Event, <-chan error) {
	events := make(chan Event)
	errs := make(chan error)
	go c.runEventLoop(ctx, events, errs)
	return events, errs
}

func (c *Client) runEventLoop(ctx context.Context, events chan<- Event, errs chan<- error) {
	defer close(events)
	defer close(errs)

	backoff := eventStreamInitialBackoff
	for ctx.Err() == nil {
		connectedAt := time.Now()
		err := c.streamOnce(ctx, events)
		if ctx.Err() != nil {
			return
		}

		if time.Since(connectedAt) > eventStreamMaxBackoff {
			backoff = eventStreamInitialBackoff
		}

		select {
		case errs <- err:
		case <-ctx.Done():
			return
		}

		select {
		case <-time.After(backoff):
		case <-ctx.Done():
			return
		}
		backoff = min(backoff*2, eventStreamMaxBackoff)
	}
}

// streamOnce opens one eventstream connection and delivers Events until
// it fails, is closed by the bridge, or ctx is canceled. It always
// returns a non-nil error except when ctx is the reason it stopped.
func (c *Client) streamOnce(ctx context.Context, events chan<- Event) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL()+"/eventstream/clip/v2", nil)
	if err != nil {
		return fmt.Errorf("huesdk: build eventstream request: %w", err)
	}
	req.Header.Set("Accept", "text/event-stream")
	if c.appKey != "" {
		req.Header.Set("hue-application-key", c.appKey)
	}

	resp, err := c.streamHTTPClient().Do(req)
	if err != nil {
		return fmt.Errorf("huesdk: eventstream connect: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("huesdk: eventstream connect: %w", &APIError{StatusCode: resp.StatusCode})
	}

	scanner := bufio.NewScanner(resp.Body)
	// The default 64KiB token cap can be too small for a batch covering
	// many resources at once (e.g. a scene recall touching every light in
	// a room); 1MiB is a generous margin for a LAN bridge's own payloads.
	scanner.Buffer(make([]byte, 64*1024), 1024*1024)

	for scanner.Scan() {
		line := scanner.Text()
		data, ok := strings.CutPrefix(line, "data:")
		if !ok {
			// Blank lines separate SSE messages, ":"-prefixed lines are
			// comments (the bridge sends exactly one, ": hi", right after
			// connecting, then goes quiet until something changes -- there
			// is no periodic keep-alive to watch for), and "id:" lines
			// carry the bridge's own stream position, which Events does
			// not use (see the no-replay note on Events).
			continue
		}

		batch, err := parseEventBatch(strings.TrimSpace(data))
		if err != nil {
			// A single malformed message from the bridge is not worth
			// tearing down an otherwise-healthy connection over.
			continue
		}

		for _, ev := range batch {
			select {
			case events <- ev:
			case <-ctx.Done():
				return ctx.Err()
			}
		}
	}

	if err := scanner.Err(); err != nil {
		return fmt.Errorf("huesdk: eventstream read: %w", err)
	}
	return fmt.Errorf("huesdk: eventstream closed by bridge")
}

// parseEventBatch decodes one SSE "data:" line's payload -- always a
// JSON array of Events, confirmed live.
func parseEventBatch(payload string) ([]Event, error) {
	var batch []Event
	if err := json.Unmarshal([]byte(payload), &batch); err != nil {
		return nil, fmt.Errorf("huesdk: decode eventstream message: %w", err)
	}
	return batch, nil
}

// streamHTTPClient returns an *http.Client for the long-lived eventstream
// connection, sharing c.httpClient's Transport (so WithHTTPClient's TLS
// behavior still applies) but never applying its request timeout.
// http.Client.Timeout bounds the entire request including reading the
// response body, which would forcibly kill a healthy, simply-idle stream --
// confirmed live, the bridge sends no periodic keep-alive to reset such a
// deadline against, and can stay silent for a long time between real
// events. Cancellation is via ctx alone.
func (c *Client) streamHTTPClient() *http.Client {
	return &http.Client{Transport: c.httpClient.Transport}
}
