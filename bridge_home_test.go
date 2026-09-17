package huesdk

import (
	"context"
	"errors"
	"net/http"
	"testing"
)

const fixtureBridgeHome = `{
	"id": "bridge-home-1",
	"children": [{"rid": "room-1", "rtype": "room"}],
	"services": [{"rid": "grouped-light-1", "rtype": "grouped_light"}],
	"type": "bridge_home"
}`

func TestGetBridgeHomes_Success(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/clip/v2/resource/bridge_home" {
			t.Errorf("request path = %q, want %q", r.URL.Path, "/clip/v2/resource/bridge_home")
		}
		w.Write([]byte(`{"errors":[],"data":[` + fixtureBridgeHome + `]}`))
	})

	homes, err := c.GetBridgeHomes(context.Background())
	if err != nil {
		t.Fatalf("GetBridgeHomes() error = %v", err)
	}
	if len(homes) != 1 {
		t.Fatalf("len(homes) = %d, want 1", len(homes))
	}
	if homes[0].ID != "bridge-home-1" || len(homes[0].Children) != 1 {
		t.Errorf("homes[0] = %+v, unexpected values", homes[0])
	}
}

func TestGetBridgeHome_Success(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/clip/v2/resource/bridge_home/bridge-home-1" {
			t.Errorf("request path = %q, want %q", r.URL.Path, "/clip/v2/resource/bridge_home/bridge-home-1")
		}
		w.Write([]byte(`{"errors":[],"data":[` + fixtureBridgeHome + `]}`))
	})

	home, err := c.GetBridgeHome(context.Background(), "bridge-home-1")
	if err != nil {
		t.Fatalf("GetBridgeHome() error = %v", err)
	}
	if home.ID != "bridge-home-1" {
		t.Errorf("home.ID = %q, want %q", home.ID, "bridge-home-1")
	}
}

func TestGetBridgeHome_NotFound(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"errors":[],"data":[]}`))
	})

	_, err := c.GetBridgeHome(context.Background(), "missing")
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("GetBridgeHome() error = %v, want ErrNotFound", err)
	}
}

func TestGetBridgeHomes_MalformedJSON(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("not json"))
	})

	if _, err := c.GetBridgeHomes(context.Background()); err == nil {
		t.Fatal("GetBridgeHomes() error = nil, want error")
	}
}

func TestGetBridgeHomes_Non2xxStatus(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(`{"errors":[],"data":[]}`))
	})

	if _, err := c.GetBridgeHomes(context.Background()); err == nil {
		t.Fatal("GetBridgeHomes() error = nil, want error")
	}
}
