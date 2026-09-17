package huesdk

import (
	"context"
	"errors"
	"net/http"
	"testing"
)

const fixtureTamper = `{
	"id": "tamper-1",
	"owner": {"rid": "device-1", "rtype": "device"},
	"tamper_reports": [{"changed": "2026-09-17T12:00:00Z", "source": "battery_door", "state": "not_tampered"}],
	"type": "tamper"
}`

func TestGetTampers_Success(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/clip/v2/resource/tamper" {
			t.Errorf("request path = %q, want %q", r.URL.Path, "/clip/v2/resource/tamper")
		}
		w.Write([]byte(`{"errors":[],"data":[` + fixtureTamper + `]}`))
	})

	tampers, err := c.GetTampers(context.Background())
	if err != nil {
		t.Fatalf("GetTampers() error = %v", err)
	}
	if len(tampers) != 1 {
		t.Fatalf("len(tampers) = %d, want 1", len(tampers))
	}
	if len(tampers[0].TamperReports) != 1 || tampers[0].TamperReports[0].State != "not_tampered" {
		t.Errorf("tampers[0].TamperReports = %+v, unexpected values", tampers[0].TamperReports)
	}
}

func TestGetTamper_NotFound(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"errors":[],"data":[]}`))
	})

	_, err := c.GetTamper(context.Background(), "missing")
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("GetTamper() error = %v, want ErrNotFound", err)
	}
}

func TestGetTampers_MalformedJSON(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("not json"))
	})

	if _, err := c.GetTampers(context.Background()); err == nil {
		t.Fatal("GetTampers() error = nil, want error")
	}
}
