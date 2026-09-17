package huesdk

import (
	"context"
	"errors"
	"net/http"
	"testing"
)

const fixtureRelativeRotary = `{
	"id": "rotary-1",
	"owner": {"rid": "device-1", "rtype": "device"},
	"relative_rotary": {
		"last_event": {"action": "start", "rotation": {"direction": "clock_wise", "steps": 30, "duration": 400}}
	},
	"type": "relative_rotary"
}`

func TestGetRelativeRotaries_Success(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/clip/v2/resource/relative_rotary" {
			t.Errorf("request path = %q, want %q", r.URL.Path, "/clip/v2/resource/relative_rotary")
		}
		w.Write([]byte(`{"errors":[],"data":[` + fixtureRelativeRotary + `]}`))
	})

	rotaries, err := c.GetRelativeRotaries(context.Background())
	if err != nil {
		t.Fatalf("GetRelativeRotaries() error = %v", err)
	}
	if len(rotaries) != 1 {
		t.Fatalf("len(rotaries) = %d, want 1", len(rotaries))
	}
	last := rotaries[0].RelativeRotary.LastEvent
	if last == nil || last.Rotation.Direction != "clock_wise" || last.Rotation.Steps != 30 {
		t.Errorf("rotaries[0].RelativeRotary.LastEvent = %+v, unexpected values", last)
	}
}

func TestGetRelativeRotary_NotFound(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"errors":[],"data":[]}`))
	})

	_, err := c.GetRelativeRotary(context.Background(), "missing")
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("GetRelativeRotary() error = %v, want ErrNotFound", err)
	}
}

func TestGetRelativeRotaries_MalformedJSON(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("not json"))
	})

	if _, err := c.GetRelativeRotaries(context.Background()); err == nil {
		t.Fatal("GetRelativeRotaries() error = nil, want error")
	}
}
