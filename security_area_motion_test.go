package huesdk

import (
	"context"
	"errors"
	"net/http"
	"testing"
)

const fixtureSecurityAreaMotion = `{
	"id": "security-area-1",
	"owner": {"rid": "service-group-1", "rtype": "service_group"},
	"enabled": true,
	"motion": {"motion": false, "motion_valid": true, "motion_report": {"changed": "2026-09-18T12:00:00Z", "motion": false}},
	"sensitivity": {"sensitivity": 2, "sensitivity_max": 4},
	"type": "security_area_motion"
}`

func TestGetSecurityAreaMotions_Success(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/clip/v2/resource/security_area_motion" {
			t.Errorf("request path = %q, want %q", r.URL.Path, "/clip/v2/resource/security_area_motion")
		}
		w.Write([]byte(`{"errors":[],"data":[` + fixtureSecurityAreaMotion + `]}`))
	})

	areas, err := c.GetSecurityAreaMotions(context.Background())
	if err != nil {
		t.Fatalf("GetSecurityAreaMotions() error = %v", err)
	}
	if len(areas) != 1 || !areas[0].Enabled || areas[0].Motion.Motion {
		t.Errorf("areas = %+v, unexpected values", areas)
	}
}

func TestGetSecurityAreaMotion_NotFound(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"errors":[],"data":[]}`))
	})

	_, err := c.GetSecurityAreaMotion(context.Background(), "missing")
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("GetSecurityAreaMotion() error = %v, want ErrNotFound", err)
	}
}

func TestUpdateSecurityAreaMotion_Success(t *testing.T) {
	var gotMethod, gotPath string
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		w.Write([]byte(`{"errors":[],"data":[{"rid":"security-area-1","rtype":"security_area_motion"}]}`))
	})

	enabled := false
	ref, err := c.UpdateSecurityAreaMotion(context.Background(), "security-area-1", SecurityAreaMotionUpdate{Enabled: &enabled})
	if err != nil {
		t.Fatalf("UpdateSecurityAreaMotion() error = %v", err)
	}
	if want := (ResourceRef{RID: "security-area-1", RType: "security_area_motion"}); ref != want {
		t.Errorf("ref = %+v, want %+v", ref, want)
	}
	if gotMethod != http.MethodPut {
		t.Errorf("method = %q, want PUT", gotMethod)
	}
	if gotPath != "/clip/v2/resource/security_area_motion/security-area-1" {
		t.Errorf("path = %q, want %q", gotPath, "/clip/v2/resource/security_area_motion/security-area-1")
	}
}

func TestGetSecurityAreaMotions_MalformedJSON(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("not json"))
	})

	if _, err := c.GetSecurityAreaMotions(context.Background()); err == nil {
		t.Fatal("GetSecurityAreaMotions() error = nil, want error")
	}
}
