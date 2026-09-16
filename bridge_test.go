package huesdk

import (
	"context"
	"errors"
	"net/http"
	"testing"
)

func TestGetBridges_Success(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/clip/v2/resource/bridge" {
			t.Errorf("request path = %q, want %q", r.URL.Path, "/clip/v2/resource/bridge")
		}
		w.Write([]byte(`{"errors":[],"data":[{"id":"bridge-1","bridge_id":"AABBCC","owner":{"rid":"dev-1","rtype":"device"},"type":"bridge"}]}`))
	})

	bridges, err := c.GetBridges(context.Background())
	if err != nil {
		t.Fatalf("GetBridges() error = %v", err)
	}
	if len(bridges) != 1 {
		t.Fatalf("len(bridges) = %d, want 1", len(bridges))
	}
	want := Bridge{ID: "bridge-1", BridgeID: "AABBCC", Owner: ResourceRef{RID: "dev-1", RType: "device"}, Type: "bridge"}
	if bridges[0] != want {
		t.Errorf("bridges[0] = %+v, want %+v", bridges[0], want)
	}
}

func TestGetBridge_Success(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/clip/v2/resource/bridge/bridge-1" {
			t.Errorf("request path = %q, want %q", r.URL.Path, "/clip/v2/resource/bridge/bridge-1")
		}
		w.Write([]byte(`{"errors":[],"data":[{"id":"bridge-1"}]}`))
	})

	bridge, err := c.GetBridge(context.Background(), "bridge-1")
	if err != nil {
		t.Fatalf("GetBridge() error = %v", err)
	}
	if bridge.ID != "bridge-1" {
		t.Errorf("bridge.ID = %q, want %q", bridge.ID, "bridge-1")
	}
}

func TestGetBridge_NotFound(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"errors":[],"data":[]}`))
	})

	_, err := c.GetBridge(context.Background(), "missing")
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("GetBridge() error = %v, want ErrNotFound", err)
	}
}

func TestGetBridges_BridgeErrorEnvelope(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"errors":[{"description":"unauthorized"}],"data":[]}`))
	})

	_, err := c.GetBridges(context.Background())
	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("GetBridges() error = %v, want *APIError", err)
	}
	if apiErr.Description != "unauthorized" {
		t.Errorf("apiErr.Description = %q, want %q", apiErr.Description, "unauthorized")
	}
}

func TestGetBridges_MalformedJSON(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("not json"))
	})

	if _, err := c.GetBridges(context.Background()); err == nil {
		t.Fatal("GetBridges() error = nil, want error")
	}
}

func TestGetBridges_Non2xxStatus(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(`{"errors":[],"data":[]}`))
	})

	if _, err := c.GetBridges(context.Background()); err == nil {
		t.Fatal("GetBridges() error = nil, want error")
	}
}
