package huesdk

import (
	"context"
	"errors"
	"net/http"
	"testing"
)

const fixtureZigbeeConnectivity = `{
	"id": "zigbee-1",
	"owner": {"rid": "device-1", "rtype": "device"},
	"status": "connected",
	"mac_address": "00:17:88:01:02:03:04:05",
	"channel": {"status": "set", "value": "channel_15"},
	"type": "zigbee_connectivity"
}`

func TestGetZigbeeConnectivities_Success(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/clip/v2/resource/zigbee_connectivity" {
			t.Errorf("request path = %q, want %q", r.URL.Path, "/clip/v2/resource/zigbee_connectivity")
		}
		w.Write([]byte(`{"errors":[],"data":[` + fixtureZigbeeConnectivity + `]}`))
	})

	conns, err := c.GetZigbeeConnectivities(context.Background())
	if err != nil {
		t.Fatalf("GetZigbeeConnectivities() error = %v", err)
	}
	if len(conns) != 1 || conns[0].Channel == nil || conns[0].Channel.Value != "channel_15" {
		t.Errorf("conns = %+v, unexpected values", conns)
	}
}

func TestGetZigbeeConnectivity_NotFound(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"errors":[],"data":[]}`))
	})

	_, err := c.GetZigbeeConnectivity(context.Background(), "missing")
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("GetZigbeeConnectivity() error = %v, want ErrNotFound", err)
	}
}

func TestUpdateZigbeeConnectivity_Success(t *testing.T) {
	var gotMethod, gotPath string
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		w.Write([]byte(`{"errors":[],"data":[{"rid":"zigbee-1","rtype":"zigbee_connectivity"}]}`))
	})

	ref, err := c.UpdateZigbeeConnectivity(context.Background(), "zigbee-1", ZigbeeConnectivityUpdate{
		Channel: &ZigbeeChannelUpdate{Value: "channel_20"},
	})
	if err != nil {
		t.Fatalf("UpdateZigbeeConnectivity() error = %v", err)
	}
	if want := (ResourceRef{RID: "zigbee-1", RType: "zigbee_connectivity"}); ref != want {
		t.Errorf("ref = %+v, want %+v", ref, want)
	}
	if gotMethod != http.MethodPut {
		t.Errorf("method = %q, want PUT", gotMethod)
	}
	if gotPath != "/clip/v2/resource/zigbee_connectivity/zigbee-1" {
		t.Errorf("path = %q, want %q", gotPath, "/clip/v2/resource/zigbee_connectivity/zigbee-1")
	}
}

func TestGetZigbeeConnectivities_MalformedJSON(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("not json"))
	})

	if _, err := c.GetZigbeeConnectivities(context.Background()); err == nil {
		t.Fatal("GetZigbeeConnectivities() error = nil, want error")
	}
}
