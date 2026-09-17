package huesdk

import (
	"context"
	"errors"
	"net/http"
	"testing"
)

const fixtureBellButton = `{
	"id": "bell-button-1",
	"owner": {"rid": "device-1", "rtype": "device"},
	"metadata": {"control_id": 0},
	"button": {"last_event": "short_release", "button_report": {"updated": "2026-09-17T12:00:00Z", "event": "short_release"}},
	"type": "bell_button"
}`

func TestGetBellButtons_Success(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/clip/v2/resource/bell_button" {
			t.Errorf("request path = %q, want %q", r.URL.Path, "/clip/v2/resource/bell_button")
		}
		w.Write([]byte(`{"errors":[],"data":[` + fixtureBellButton + `]}`))
	})

	buttons, err := c.GetBellButtons(context.Background())
	if err != nil {
		t.Fatalf("GetBellButtons() error = %v", err)
	}
	if len(buttons) != 1 {
		t.Fatalf("len(buttons) = %d, want 1", len(buttons))
	}
	if buttons[0].Button == nil || buttons[0].Button.LastEvent != "short_release" {
		t.Errorf("buttons[0].Button = %+v, unexpected values", buttons[0].Button)
	}
}

func TestGetBellButton_NotFound(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"errors":[],"data":[]}`))
	})

	_, err := c.GetBellButton(context.Background(), "missing")
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("GetBellButton() error = %v, want ErrNotFound", err)
	}
}

func TestGetBellButtons_MalformedJSON(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("not json"))
	})

	if _, err := c.GetBellButtons(context.Background()); err == nil {
		t.Fatal("GetBellButtons() error = nil, want error")
	}
}
