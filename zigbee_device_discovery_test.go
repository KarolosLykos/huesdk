package huesdk

import (
	"context"
	"errors"
	"net/http"
	"testing"
)

const fixtureZigbeeDeviceDiscovery = `{
	"id": "zdd-1",
	"owner": {"rid": "bridge-1", "rtype": "bridge"},
	"status": "ready",
	"type": "zigbee_device_discovery"
}`

func TestGetZigbeeDeviceDiscoveries_Success(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/clip/v2/resource/zigbee_device_discovery" {
			t.Errorf("request path = %q, want %q", r.URL.Path, "/clip/v2/resource/zigbee_device_discovery")
		}
		w.Write([]byte(`{"errors":[],"data":[` + fixtureZigbeeDeviceDiscovery + `]}`))
	})

	discoveries, err := c.GetZigbeeDeviceDiscoveries(context.Background())
	if err != nil {
		t.Fatalf("GetZigbeeDeviceDiscoveries() error = %v", err)
	}
	if len(discoveries) != 1 || discoveries[0].Status != "ready" {
		t.Errorf("discoveries = %+v, unexpected values", discoveries)
	}
}

func TestGetZigbeeDeviceDiscovery_NotFound(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"errors":[],"data":[]}`))
	})

	_, err := c.GetZigbeeDeviceDiscovery(context.Background(), "missing")
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("GetZigbeeDeviceDiscovery() error = %v, want ErrNotFound", err)
	}
}

func TestSearchForZigbeeDevices_Success(t *testing.T) {
	var gotMethod, gotPath string
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		w.Write([]byte(`{"errors":[],"data":[{"rid":"zdd-1","rtype":"zigbee_device_discovery"}]}`))
	})

	ref, err := c.SearchForZigbeeDevices(context.Background(), "zdd-1", ZigbeeDeviceSearchAction{ActionType: "search"})
	if err != nil {
		t.Fatalf("SearchForZigbeeDevices() error = %v", err)
	}
	if want := (ResourceRef{RID: "zdd-1", RType: "zigbee_device_discovery"}); ref != want {
		t.Errorf("ref = %+v, want %+v", ref, want)
	}
	if gotMethod != http.MethodPut {
		t.Errorf("method = %q, want PUT", gotMethod)
	}
	if gotPath != "/clip/v2/resource/zigbee_device_discovery/zdd-1" {
		t.Errorf("path = %q, want %q", gotPath, "/clip/v2/resource/zigbee_device_discovery/zdd-1")
	}
}

func TestGetZigbeeDeviceDiscoveries_MalformedJSON(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("not json"))
	})

	if _, err := c.GetZigbeeDeviceDiscoveries(context.Background()); err == nil {
		t.Fatal("GetZigbeeDeviceDiscoveries() error = nil, want error")
	}
}
