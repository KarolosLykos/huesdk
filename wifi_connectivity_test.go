package huesdk

import (
	"context"
	"errors"
	"net/http"
	"testing"
)

const fixtureWifiConnectivity = `{
	"id": "wifi-1",
	"status": "connected",
	"has_ssid": true,
	"type": "wifi_connectivity"
}`

func TestGetWifiConnectivities_Success(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/clip/v2/resource/wifi_connectivity" {
			t.Errorf("request path = %q, want %q", r.URL.Path, "/clip/v2/resource/wifi_connectivity")
		}
		w.Write([]byte(`{"errors":[],"data":[` + fixtureWifiConnectivity + `]}`))
	})

	conns, err := c.GetWifiConnectivities(context.Background())
	if err != nil {
		t.Fatalf("GetWifiConnectivities() error = %v", err)
	}
	if len(conns) != 1 || conns[0].Status != "connected" || !conns[0].HasSSID {
		t.Errorf("conns = %+v, unexpected values", conns)
	}
}

func TestGetWifiConnectivity_NotFound(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"errors":[],"data":[]}`))
	})

	_, err := c.GetWifiConnectivity(context.Background(), "missing")
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("GetWifiConnectivity() error = %v, want ErrNotFound", err)
	}
}

func TestGetWifiConnectivities_MalformedJSON(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("not json"))
	})

	if _, err := c.GetWifiConnectivities(context.Background()); err == nil {
		t.Fatal("GetWifiConnectivities() error = nil, want error")
	}
}
