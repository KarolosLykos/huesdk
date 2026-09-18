package huesdk

import (
	"context"
	"errors"
	"net/http"
	"testing"
)

const fixtureConvenienceAreaMotion = `{
	"id": "convenience-area-1",
	"owner": {"rid": "service-group-1", "rtype": "service_group"},
	"enabled": true,
	"motion": {"motion": true, "motion_valid": true, "motion_report": {"changed": "2026-09-18T12:00:00Z", "motion": true}},
	"type": "convenience_area_motion"
}`

func TestGetConvenienceAreaMotions_Success(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/clip/v2/resource/convenience_area_motion" {
			t.Errorf("request path = %q, want %q", r.URL.Path, "/clip/v2/resource/convenience_area_motion")
		}
		w.Write([]byte(`{"errors":[],"data":[` + fixtureConvenienceAreaMotion + `]}`))
	})

	areas, err := c.GetConvenienceAreaMotions(context.Background())
	if err != nil {
		t.Fatalf("GetConvenienceAreaMotions() error = %v", err)
	}
	if len(areas) != 1 || !areas[0].Motion.Motion {
		t.Errorf("areas = %+v, unexpected values", areas)
	}
	if areas[0].Sensitivity != nil {
		t.Errorf("areas[0].Sensitivity = %+v, want nil (not present in fixture)", areas[0].Sensitivity)
	}
}

func TestGetConvenienceAreaMotion_NotFound(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"errors":[],"data":[]}`))
	})

	_, err := c.GetConvenienceAreaMotion(context.Background(), "missing")
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("GetConvenienceAreaMotion() error = %v, want ErrNotFound", err)
	}
}

func TestUpdateConvenienceAreaMotion_Success(t *testing.T) {
	var gotMethod, gotPath string
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		w.Write([]byte(`{"errors":[],"data":[{"rid":"convenience-area-1","rtype":"convenience_area_motion"}]}`))
	})

	enabled := false
	ref, err := c.UpdateConvenienceAreaMotion(context.Background(), "convenience-area-1", ConvenienceAreaMotionUpdate{Enabled: &enabled})
	if err != nil {
		t.Fatalf("UpdateConvenienceAreaMotion() error = %v", err)
	}
	if want := (ResourceRef{RID: "convenience-area-1", RType: "convenience_area_motion"}); ref != want {
		t.Errorf("ref = %+v, want %+v", ref, want)
	}
	if gotMethod != http.MethodPut {
		t.Errorf("method = %q, want PUT", gotMethod)
	}
	if gotPath != "/clip/v2/resource/convenience_area_motion/convenience-area-1" {
		t.Errorf("path = %q, want %q", gotPath, "/clip/v2/resource/convenience_area_motion/convenience-area-1")
	}
}

func TestGetConvenienceAreaMotions_MalformedJSON(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("not json"))
	})

	if _, err := c.GetConvenienceAreaMotions(context.Background()); err == nil {
		t.Fatal("GetConvenienceAreaMotions() error = nil, want error")
	}
}
