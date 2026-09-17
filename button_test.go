package huesdk

import (
	"context"
	"errors"
	"net/http"
	"testing"
)

const fixtureButton = `{
	"id": "button-1",
	"owner": {"rid": "device-1", "rtype": "device"},
	"metadata": {"control_id": 1},
	"button": {
		"button_report": {"updated": "2026-09-17T12:00:00Z", "event": "short_release"},
		"repeat_interval": 800,
		"event_values": ["initial_press", "short_release"]
	},
	"type": "button"
}`

func TestGetButtons_Success(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/clip/v2/resource/button" {
			t.Errorf("request path = %q, want %q", r.URL.Path, "/clip/v2/resource/button")
		}
		w.Write([]byte(`{"errors":[],"data":[` + fixtureButton + `]}`))
	})

	buttons, err := c.GetButtons(context.Background())
	if err != nil {
		t.Fatalf("GetButtons() error = %v", err)
	}
	if len(buttons) != 1 {
		t.Fatalf("len(buttons) = %d, want 1", len(buttons))
	}
	b := buttons[0]
	if b.Metadata == nil || b.Metadata.ControlID != 1 {
		t.Errorf("buttons[0].Metadata = %+v, want control_id 1", b.Metadata)
	}
	if b.Button == nil || b.Button.Report == nil || b.Button.Report.Event != "short_release" {
		t.Errorf("buttons[0].Button = %+v, unexpected values", b.Button)
	}
}

func TestGetButton_NotFound(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"errors":[],"data":[]}`))
	})

	_, err := c.GetButton(context.Background(), "missing")
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("GetButton() error = %v, want ErrNotFound", err)
	}
}

func TestUpdateButton_Success(t *testing.T) {
	var gotMethod, gotPath string
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		w.Write([]byte(`{"errors":[],"data":[{"rid":"button-1","rtype":"button"}]}`))
	})

	ref, err := c.UpdateButton(context.Background(), "button-1", ButtonUpdate{
		Button: &ButtonStateUpdate{RepeatInterval: 500},
	})
	if err != nil {
		t.Fatalf("UpdateButton() error = %v", err)
	}
	if want := (ResourceRef{RID: "button-1", RType: "button"}); ref != want {
		t.Errorf("ref = %+v, want %+v", ref, want)
	}
	if gotMethod != http.MethodPut {
		t.Errorf("method = %q, want PUT", gotMethod)
	}
	if gotPath != "/clip/v2/resource/button/button-1" {
		t.Errorf("path = %q, want %q", gotPath, "/clip/v2/resource/button/button-1")
	}
}

func TestGetButtons_MalformedJSON(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("not json"))
	})

	if _, err := c.GetButtons(context.Background()); err == nil {
		t.Fatal("GetButtons() error = nil, want error")
	}
}
