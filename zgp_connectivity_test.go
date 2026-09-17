package huesdk

import (
	"context"
	"errors"
	"net/http"
	"testing"
)

const fixtureZgpConnectivity = `{
	"id": "zgp-1",
	"owner": {"rid": "device-1", "rtype": "device"},
	"status": "connected",
	"source_id": "abc123",
	"type": "zgp_connectivity"
}`

func TestGetZgpConnectivities_Success(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/clip/v2/resource/zgp_connectivity" {
			t.Errorf("request path = %q, want %q", r.URL.Path, "/clip/v2/resource/zgp_connectivity")
		}
		w.Write([]byte(`{"errors":[],"data":[` + fixtureZgpConnectivity + `]}`))
	})

	conns, err := c.GetZgpConnectivities(context.Background())
	if err != nil {
		t.Fatalf("GetZgpConnectivities() error = %v", err)
	}
	if len(conns) != 1 || conns[0].Status != "connected" {
		t.Errorf("conns = %+v, unexpected values", conns)
	}
}

func TestGetZgpConnectivity_NotFound(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"errors":[],"data":[]}`))
	})

	_, err := c.GetZgpConnectivity(context.Background(), "missing")
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("GetZgpConnectivity() error = %v, want ErrNotFound", err)
	}
}

func TestGetZgpConnectivities_MalformedJSON(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("not json"))
	})

	if _, err := c.GetZgpConnectivities(context.Background()); err == nil {
		t.Fatal("GetZgpConnectivities() error = nil, want error")
	}
}
