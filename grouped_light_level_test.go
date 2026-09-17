package huesdk

import (
	"context"
	"errors"
	"net/http"
	"testing"
)

const fixtureGroupedLightLevel = `{
	"id": "grouped-light-level-1",
	"owner": {"rid": "service-group-1", "rtype": "service_group"},
	"enabled": true,
	"light": {"light_level": 25000, "light_level_valid": true, "light_level_report": {"changed": "2026-09-17T12:00:00Z", "light_level": 25000}},
	"type": "grouped_light_level"
}`

func TestGetGroupedLightLevels_Success(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/clip/v2/resource/grouped_light_level" {
			t.Errorf("request path = %q, want %q", r.URL.Path, "/clip/v2/resource/grouped_light_level")
		}
		w.Write([]byte(`{"errors":[],"data":[` + fixtureGroupedLightLevel + `]}`))
	})

	levels, err := c.GetGroupedLightLevels(context.Background())
	if err != nil {
		t.Fatalf("GetGroupedLightLevels() error = %v", err)
	}
	if len(levels) != 1 {
		t.Fatalf("len(levels) = %d, want 1", len(levels))
	}
	if !levels[0].Enabled || levels[0].Light.LightLevel != 25000 {
		t.Errorf("levels[0] = %+v, unexpected values", levels[0])
	}
}

func TestGetGroupedLightLevel_NotFound(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"errors":[],"data":[]}`))
	})

	_, err := c.GetGroupedLightLevel(context.Background(), "missing")
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("GetGroupedLightLevel() error = %v, want ErrNotFound", err)
	}
}

func TestUpdateGroupedLightLevel_Success(t *testing.T) {
	var gotMethod, gotPath string
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		w.Write([]byte(`{"errors":[],"data":[{"rid":"grouped-light-level-1","rtype":"grouped_light_level"}]}`))
	})

	enabled := false
	ref, err := c.UpdateGroupedLightLevel(context.Background(), "grouped-light-level-1", EnabledUpdate{Enabled: &enabled})
	if err != nil {
		t.Fatalf("UpdateGroupedLightLevel() error = %v", err)
	}
	if want := (ResourceRef{RID: "grouped-light-level-1", RType: "grouped_light_level"}); ref != want {
		t.Errorf("ref = %+v, want %+v", ref, want)
	}
	if gotMethod != http.MethodPut {
		t.Errorf("method = %q, want PUT", gotMethod)
	}
	if gotPath != "/clip/v2/resource/grouped_light_level/grouped-light-level-1" {
		t.Errorf("path = %q, want %q", gotPath, "/clip/v2/resource/grouped_light_level/grouped-light-level-1")
	}
}

func TestGetGroupedLightLevels_MalformedJSON(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("not json"))
	})

	if _, err := c.GetGroupedLightLevels(context.Background()); err == nil {
		t.Fatal("GetGroupedLightLevels() error = nil, want error")
	}
}
