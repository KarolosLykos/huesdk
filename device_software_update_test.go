package huesdk

import (
	"context"
	"errors"
	"net/http"
	"testing"
)

const fixtureDeviceSoftwareUpdate = `{
	"id": "dsu-1",
	"owner": {"rid": "device-1", "rtype": "device"},
	"state": "no_update",
	"problems": [],
	"type": "device_software_update"
}`

func TestGetDeviceSoftwareUpdates_Success(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/clip/v2/resource/device_software_update" {
			t.Errorf("request path = %q, want %q", r.URL.Path, "/clip/v2/resource/device_software_update")
		}
		w.Write([]byte(`{"errors":[],"data":[` + fixtureDeviceSoftwareUpdate + `]}`))
	})

	updates, err := c.GetDeviceSoftwareUpdates(context.Background())
	if err != nil {
		t.Fatalf("GetDeviceSoftwareUpdates() error = %v", err)
	}
	if len(updates) != 1 || updates[0].State != "no_update" {
		t.Errorf("updates = %+v, unexpected values", updates)
	}
}

func TestGetDeviceSoftwareUpdate_NotFound(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"errors":[],"data":[]}`))
	})

	_, err := c.GetDeviceSoftwareUpdate(context.Background(), "missing")
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("GetDeviceSoftwareUpdate() error = %v, want ErrNotFound", err)
	}
}

func TestGetDeviceSoftwareUpdates_MalformedJSON(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("not json"))
	})

	if _, err := c.GetDeviceSoftwareUpdates(context.Background()); err == nil {
		t.Fatal("GetDeviceSoftwareUpdates() error = nil, want error")
	}
}
