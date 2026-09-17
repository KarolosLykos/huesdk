package huesdk

import (
	"context"
	"errors"
	"net/http"
	"testing"
)

const fixtureMotion = `{
	"id": "motion-1",
	"owner": {"rid": "device-1", "rtype": "device"},
	"enabled": true,
	"motion": {"motion_report": {"changed": "2026-09-17T12:00:00Z", "motion": true}},
	"sensitivity": {"sensitivity": 2, "sensitivity_max": 4},
	"type": "motion"
}`

func TestGetMotionSensors_Success(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/clip/v2/resource/motion" {
			t.Errorf("request path = %q, want %q", r.URL.Path, "/clip/v2/resource/motion")
		}
		w.Write([]byte(`{"errors":[],"data":[` + fixtureMotion + `]}`))
	})

	sensors, err := c.GetMotionSensors(context.Background())
	if err != nil {
		t.Fatalf("GetMotionSensors() error = %v", err)
	}
	if len(sensors) != 1 {
		t.Fatalf("len(sensors) = %d, want 1", len(sensors))
	}
	m := sensors[0]
	if !m.Enabled || m.Motion.Report == nil || !m.Motion.Report.Motion {
		t.Errorf("sensors[0] = %+v, unexpected values", m)
	}
	if m.Sensitivity == nil || m.Sensitivity.Sensitivity != 2 {
		t.Errorf("sensors[0].Sensitivity = %+v, want sensitivity 2", m.Sensitivity)
	}
}

func TestGetMotionSensor_NotFound(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"errors":[],"data":[]}`))
	})

	_, err := c.GetMotionSensor(context.Background(), "missing")
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("GetMotionSensor() error = %v, want ErrNotFound", err)
	}
}

func TestUpdateMotionSensor_Success(t *testing.T) {
	var gotMethod, gotPath string
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		w.Write([]byte(`{"errors":[],"data":[{"rid":"motion-1","rtype":"motion"}]}`))
	})

	enabled := false
	ref, err := c.UpdateMotionSensor(context.Background(), "motion-1", MotionUpdate{
		Enabled:     &enabled,
		Sensitivity: &MotionSensitivityUpdate{Sensitivity: 3},
	})
	if err != nil {
		t.Fatalf("UpdateMotionSensor() error = %v", err)
	}
	if want := (ResourceRef{RID: "motion-1", RType: "motion"}); ref != want {
		t.Errorf("ref = %+v, want %+v", ref, want)
	}
	if gotMethod != http.MethodPut {
		t.Errorf("method = %q, want PUT", gotMethod)
	}
	if gotPath != "/clip/v2/resource/motion/motion-1" {
		t.Errorf("path = %q, want %q", gotPath, "/clip/v2/resource/motion/motion-1")
	}
}

func TestUpdateMotionSensor_BridgeErrorEnvelope(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"errors":[{"description":"unauthorized"}],"data":[]}`))
	})

	_, err := c.UpdateMotionSensor(context.Background(), "motion-1", MotionUpdate{})
	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("UpdateMotionSensor() error = %v, want *APIError", err)
	}
}

func TestGetMotionSensors_MalformedJSON(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("not json"))
	})

	if _, err := c.GetMotionSensors(context.Background()); err == nil {
		t.Fatal("GetMotionSensors() error = nil, want error")
	}
}
