package huesdk

import (
	"context"
	"errors"
	"net/http"
	"testing"
)

const fixtureBehaviorScript = `{
	"id": "script-1",
	"description": "Wake up gradually",
	"configuration_schema": {"type": "object"},
	"version": "1.0.0",
	"metadata": {"name": "Wake up", "category": "automation"},
	"type": "behavior_script"
}`

func TestGetBehaviorScripts_Success(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/clip/v2/resource/behavior_script" {
			t.Errorf("request path = %q, want %q", r.URL.Path, "/clip/v2/resource/behavior_script")
		}
		w.Write([]byte(`{"errors":[],"data":[` + fixtureBehaviorScript + `]}`))
	})

	scripts, err := c.GetBehaviorScripts(context.Background())
	if err != nil {
		t.Fatalf("GetBehaviorScripts() error = %v", err)
	}
	if len(scripts) != 1 || scripts[0].Metadata.Category != "automation" {
		t.Errorf("scripts = %+v, unexpected values", scripts)
	}
	if len(scripts[0].ConfigurationSchema) == 0 {
		t.Error("scripts[0].ConfigurationSchema is empty, want raw JSON")
	}
}

func TestGetBehaviorScript_NotFound(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"errors":[],"data":[]}`))
	})

	_, err := c.GetBehaviorScript(context.Background(), "missing")
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("GetBehaviorScript() error = %v, want ErrNotFound", err)
	}
}

func TestGetBehaviorScripts_MalformedJSON(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("not json"))
	})

	if _, err := c.GetBehaviorScripts(context.Background()); err == nil {
		t.Fatal("GetBehaviorScripts() error = nil, want error")
	}
}
