package huesdk

import (
	"context"
	"errors"
	"net/http"
	"testing"
)

const fixtureTemperature = `{
	"id": "temperature-1",
	"owner": {"rid": "device-1", "rtype": "device"},
	"enabled": true,
	"temperature": {"temperature_report": {"changed": "2026-09-17T12:00:00Z", "temperature": 21.5}},
	"type": "temperature"
}`

func TestGetTemperatureSensors_Success(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/clip/v2/resource/temperature" {
			t.Errorf("request path = %q, want %q", r.URL.Path, "/clip/v2/resource/temperature")
		}
		w.Write([]byte(`{"errors":[],"data":[` + fixtureTemperature + `]}`))
	})

	sensors, err := c.GetTemperatureSensors(context.Background())
	if err != nil {
		t.Fatalf("GetTemperatureSensors() error = %v", err)
	}
	if len(sensors) != 1 {
		t.Fatalf("len(sensors) = %d, want 1", len(sensors))
	}
	s := sensors[0]
	if !s.Enabled || s.Temperature.Report == nil || s.Temperature.Report.Temperature != 21.5 {
		t.Errorf("sensors[0] = %+v, unexpected values", s)
	}
}

func TestGetTemperatureSensor_NotFound(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"errors":[],"data":[]}`))
	})

	_, err := c.GetTemperatureSensor(context.Background(), "missing")
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("GetTemperatureSensor() error = %v, want ErrNotFound", err)
	}
}

func TestUpdateTemperatureSensor_Success(t *testing.T) {
	var gotMethod, gotPath string
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		w.Write([]byte(`{"errors":[],"data":[{"rid":"temperature-1","rtype":"temperature"}]}`))
	})

	enabled := false
	ref, err := c.UpdateTemperatureSensor(context.Background(), "temperature-1", EnabledUpdate{Enabled: &enabled})
	if err != nil {
		t.Fatalf("UpdateTemperatureSensor() error = %v", err)
	}
	if want := (ResourceRef{RID: "temperature-1", RType: "temperature"}); ref != want {
		t.Errorf("ref = %+v, want %+v", ref, want)
	}
	if gotMethod != http.MethodPut {
		t.Errorf("method = %q, want PUT", gotMethod)
	}
	if gotPath != "/clip/v2/resource/temperature/temperature-1" {
		t.Errorf("path = %q, want %q", gotPath, "/clip/v2/resource/temperature/temperature-1")
	}
}

func TestGetTemperatureSensors_MalformedJSON(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("not json"))
	})

	if _, err := c.GetTemperatureSensors(context.Background()); err == nil {
		t.Fatal("GetTemperatureSensors() error = nil, want error")
	}
}
