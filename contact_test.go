package huesdk

import (
	"context"
	"errors"
	"net/http"
	"testing"
)

const fixtureContact = `{
	"id": "contact-1",
	"owner": {"rid": "device-1", "rtype": "device"},
	"enabled": true,
	"contact_report": {"changed": "2026-09-17T12:00:00Z", "state": "contact"},
	"type": "contact"
}`

func TestGetContactSensors_Success(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/clip/v2/resource/contact" {
			t.Errorf("request path = %q, want %q", r.URL.Path, "/clip/v2/resource/contact")
		}
		w.Write([]byte(`{"errors":[],"data":[` + fixtureContact + `]}`))
	})

	sensors, err := c.GetContactSensors(context.Background())
	if err != nil {
		t.Fatalf("GetContactSensors() error = %v", err)
	}
	if len(sensors) != 1 {
		t.Fatalf("len(sensors) = %d, want 1", len(sensors))
	}
	s := sensors[0]
	if !s.Enabled || s.ContactReport == nil || s.ContactReport.State != "contact" {
		t.Errorf("sensors[0] = %+v, unexpected values", s)
	}
}

func TestGetContactSensor_NotFound(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"errors":[],"data":[]}`))
	})

	_, err := c.GetContactSensor(context.Background(), "missing")
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("GetContactSensor() error = %v, want ErrNotFound", err)
	}
}

func TestUpdateContactSensor_Success(t *testing.T) {
	var gotMethod, gotPath string
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		w.Write([]byte(`{"errors":[],"data":[{"rid":"contact-1","rtype":"contact"}]}`))
	})

	enabled := false
	ref, err := c.UpdateContactSensor(context.Background(), "contact-1", EnabledUpdate{Enabled: &enabled})
	if err != nil {
		t.Fatalf("UpdateContactSensor() error = %v", err)
	}
	if want := (ResourceRef{RID: "contact-1", RType: "contact"}); ref != want {
		t.Errorf("ref = %+v, want %+v", ref, want)
	}
	if gotMethod != http.MethodPut {
		t.Errorf("method = %q, want PUT", gotMethod)
	}
	if gotPath != "/clip/v2/resource/contact/contact-1" {
		t.Errorf("path = %q, want %q", gotPath, "/clip/v2/resource/contact/contact-1")
	}
}

func TestGetContactSensors_MalformedJSON(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("not json"))
	})

	if _, err := c.GetContactSensors(context.Background()); err == nil {
		t.Fatal("GetContactSensors() error = nil, want error")
	}
}
