package huesdk

import (
	"context"
	"errors"
	"net/http"
	"testing"
)

const fixtureLightLevel = `{
	"id": "light-level-1",
	"owner": {"rid": "device-1", "rtype": "device"},
	"enabled": true,
	"light": {"light_level_report": {"changed": "2026-09-17T12:00:00Z", "light_level": 25000}},
	"type": "light_level"
}`

func TestGetLightLevelSensors_Success(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/clip/v2/resource/light_level" {
			t.Errorf("request path = %q, want %q", r.URL.Path, "/clip/v2/resource/light_level")
		}
		w.Write([]byte(`{"errors":[],"data":[` + fixtureLightLevel + `]}`))
	})

	sensors, err := c.GetLightLevelSensors(context.Background())
	if err != nil {
		t.Fatalf("GetLightLevelSensors() error = %v", err)
	}
	if len(sensors) != 1 {
		t.Fatalf("len(sensors) = %d, want 1", len(sensors))
	}
	s := sensors[0]
	if !s.Enabled || s.Light.Report == nil || s.Light.Report.LightLevel != 25000 {
		t.Errorf("sensors[0] = %+v, unexpected values", s)
	}
}

func TestGetLightLevelSensor_NotFound(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"errors":[],"data":[]}`))
	})

	_, err := c.GetLightLevelSensor(context.Background(), "missing")
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("GetLightLevelSensor() error = %v, want ErrNotFound", err)
	}
}

func TestUpdateLightLevelSensor_Success(t *testing.T) {
	var gotMethod, gotPath string
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		w.Write([]byte(`{"errors":[],"data":[{"rid":"light-level-1","rtype":"light_level"}]}`))
	})

	enabled := false
	ref, err := c.UpdateLightLevelSensor(context.Background(), "light-level-1", EnabledUpdate{Enabled: &enabled})
	if err != nil {
		t.Fatalf("UpdateLightLevelSensor() error = %v", err)
	}
	if want := (ResourceRef{RID: "light-level-1", RType: "light_level"}); ref != want {
		t.Errorf("ref = %+v, want %+v", ref, want)
	}
	if gotMethod != http.MethodPut {
		t.Errorf("method = %q, want PUT", gotMethod)
	}
	if gotPath != "/clip/v2/resource/light_level/light-level-1" {
		t.Errorf("path = %q, want %q", gotPath, "/clip/v2/resource/light_level/light-level-1")
	}
}

func TestGetLightLevelSensors_MalformedJSON(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("not json"))
	})

	if _, err := c.GetLightLevelSensors(context.Background()); err == nil {
		t.Fatal("GetLightLevelSensors() error = nil, want error")
	}
}
