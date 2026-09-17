package huesdk

import (
	"context"
	"errors"
	"net/http"
	"testing"
)

const fixtureClipResource = `{
	"id": "clip-1",
	"resources": ["light", "room", "zone", "scene"],
	"type": "clip"
}`

func TestGetClipResources_Success(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/clip/v2/resource/clip" {
			t.Errorf("request path = %q, want %q", r.URL.Path, "/clip/v2/resource/clip")
		}
		w.Write([]byte(`{"errors":[],"data":[` + fixtureClipResource + `]}`))
	})

	resources, err := c.GetClipResources(context.Background())
	if err != nil {
		t.Fatalf("GetClipResources() error = %v", err)
	}
	if len(resources) != 1 || len(resources[0].Resources) != 4 {
		t.Errorf("resources = %+v, unexpected values", resources)
	}
}

func TestGetClipResource_NotFound(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"errors":[],"data":[]}`))
	})

	_, err := c.GetClipResource(context.Background(), "missing")
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("GetClipResource() error = %v, want ErrNotFound", err)
	}
}

func TestGetClipResources_MalformedJSON(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("not json"))
	})

	if _, err := c.GetClipResources(context.Background()); err == nil {
		t.Fatal("GetClipResources() error = nil, want error")
	}
}
