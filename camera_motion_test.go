package huesdk

import (
	"context"
	"errors"
	"net/http"
	"testing"
)

const fixtureCameraMotion = `{
	"id": "camera-motion-1",
	"owner": {"rid": "device-1", "rtype": "device"},
	"enabled": true,
	"motion": {"motion_report": {"changed": "2026-09-17T12:00:00Z", "motion": true}},
	"sensitivity": {"sensitivity": 3, "sensitivity_max": 5},
	"type": "camera_motion"
}`

func TestGetCameraMotions_Success(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/clip/v2/resource/camera_motion" {
			t.Errorf("request path = %q, want %q", r.URL.Path, "/clip/v2/resource/camera_motion")
		}
		w.Write([]byte(`{"errors":[],"data":[` + fixtureCameraMotion + `]}`))
	})

	motions, err := c.GetCameraMotions(context.Background())
	if err != nil {
		t.Fatalf("GetCameraMotions() error = %v", err)
	}
	if len(motions) != 1 {
		t.Fatalf("len(motions) = %d, want 1", len(motions))
	}
	m := motions[0]
	if !m.Enabled || m.Motion.Report == nil || !m.Motion.Report.Motion {
		t.Errorf("motions[0] = %+v, unexpected values", m)
	}
	if m.Sensitivity == nil || m.Sensitivity.Sensitivity != 3 {
		t.Errorf("motions[0].Sensitivity = %+v, want sensitivity 3", m.Sensitivity)
	}
}

func TestGetCameraMotion_NotFound(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"errors":[],"data":[]}`))
	})

	_, err := c.GetCameraMotion(context.Background(), "missing")
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("GetCameraMotion() error = %v, want ErrNotFound", err)
	}
}

func TestUpdateCameraMotion_Success(t *testing.T) {
	var gotMethod, gotPath string
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		w.Write([]byte(`{"errors":[],"data":[{"rid":"camera-motion-1","rtype":"camera_motion"}]}`))
	})

	enabled := false
	ref, err := c.UpdateCameraMotion(context.Background(), "camera-motion-1", CameraMotionUpdate{
		Enabled:     &enabled,
		Sensitivity: &MotionSensitivityUpdate{Sensitivity: 2},
	})
	if err != nil {
		t.Fatalf("UpdateCameraMotion() error = %v", err)
	}
	if want := (ResourceRef{RID: "camera-motion-1", RType: "camera_motion"}); ref != want {
		t.Errorf("ref = %+v, want %+v", ref, want)
	}
	if gotMethod != http.MethodPut {
		t.Errorf("method = %q, want PUT", gotMethod)
	}
	if gotPath != "/clip/v2/resource/camera_motion/camera-motion-1" {
		t.Errorf("path = %q, want %q", gotPath, "/clip/v2/resource/camera_motion/camera-motion-1")
	}
}

func TestGetCameraMotions_MalformedJSON(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("not json"))
	})

	if _, err := c.GetCameraMotions(context.Background()); err == nil {
		t.Fatal("GetCameraMotions() error = nil, want error")
	}
}
