package huesdk

import (
	"context"
	"errors"
	"net/http"
	"testing"
)

const fixtureGroupedMotion = `{
	"id": "grouped-motion-1",
	"owner": {"rid": "service-group-1", "rtype": "service_group"},
	"enabled": true,
	"motion": {"motion": true, "motion_valid": true, "motion_report": {"changed": "2026-09-17T12:00:00Z", "motion": true}},
	"type": "grouped_motion"
}`

func TestGetGroupedMotions_Success(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/clip/v2/resource/grouped_motion" {
			t.Errorf("request path = %q, want %q", r.URL.Path, "/clip/v2/resource/grouped_motion")
		}
		w.Write([]byte(`{"errors":[],"data":[` + fixtureGroupedMotion + `]}`))
	})

	motions, err := c.GetGroupedMotions(context.Background())
	if err != nil {
		t.Fatalf("GetGroupedMotions() error = %v", err)
	}
	if len(motions) != 1 {
		t.Fatalf("len(motions) = %d, want 1", len(motions))
	}
	if !motions[0].Enabled || !motions[0].Motion.Motion {
		t.Errorf("motions[0] = %+v, unexpected values", motions[0])
	}
}

func TestGetGroupedMotion_NotFound(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"errors":[],"data":[]}`))
	})

	_, err := c.GetGroupedMotion(context.Background(), "missing")
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("GetGroupedMotion() error = %v, want ErrNotFound", err)
	}
}

func TestUpdateGroupedMotion_Success(t *testing.T) {
	var gotMethod, gotPath string
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		w.Write([]byte(`{"errors":[],"data":[{"rid":"grouped-motion-1","rtype":"grouped_motion"}]}`))
	})

	enabled := false
	ref, err := c.UpdateGroupedMotion(context.Background(), "grouped-motion-1", EnabledUpdate{Enabled: &enabled})
	if err != nil {
		t.Fatalf("UpdateGroupedMotion() error = %v", err)
	}
	if want := (ResourceRef{RID: "grouped-motion-1", RType: "grouped_motion"}); ref != want {
		t.Errorf("ref = %+v, want %+v", ref, want)
	}
	if gotMethod != http.MethodPut {
		t.Errorf("method = %q, want PUT", gotMethod)
	}
	if gotPath != "/clip/v2/resource/grouped_motion/grouped-motion-1" {
		t.Errorf("path = %q, want %q", gotPath, "/clip/v2/resource/grouped_motion/grouped-motion-1")
	}
}

func TestGetGroupedMotions_MalformedJSON(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("not json"))
	})

	if _, err := c.GetGroupedMotions(context.Background()); err == nil {
		t.Fatal("GetGroupedMotions() error = nil, want error")
	}
}
