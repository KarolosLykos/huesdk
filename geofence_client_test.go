package huesdk

import (
	"context"
	"errors"
	"net/http"
	"testing"
)

const fixtureGeofenceClient = `{
	"id": "geofence-1",
	"name": "My Phone",
	"type": "geofence_client"
}`

func TestGetGeofenceClients_Success(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/clip/v2/resource/geofence_client" {
			t.Errorf("request path = %q, want %q", r.URL.Path, "/clip/v2/resource/geofence_client")
		}
		w.Write([]byte(`{"errors":[],"data":[` + fixtureGeofenceClient + `]}`))
	})

	clients, err := c.GetGeofenceClients(context.Background())
	if err != nil {
		t.Fatalf("GetGeofenceClients() error = %v", err)
	}
	if len(clients) != 1 || clients[0].Name != "My Phone" {
		t.Errorf("clients = %+v, unexpected values", clients)
	}
}

func TestGetGeofenceClient_NotFound(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"errors":[],"data":[]}`))
	})

	_, err := c.GetGeofenceClient(context.Background(), "missing")
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("GetGeofenceClient() error = %v, want ErrNotFound", err)
	}
}

func TestCreateGeofenceClient_Success(t *testing.T) {
	var gotMethod, gotPath string
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		w.Write([]byte(`{"errors":[],"data":[{"rid":"geofence-1","rtype":"geofence_client"}]}`))
	})

	ref, err := c.CreateGeofenceClient(context.Background(), GeofenceClientCreate{Name: "My Phone"})
	if err != nil {
		t.Fatalf("CreateGeofenceClient() error = %v", err)
	}
	if want := (ResourceRef{RID: "geofence-1", RType: "geofence_client"}); ref != want {
		t.Errorf("ref = %+v, want %+v", ref, want)
	}
	if gotMethod != http.MethodPost {
		t.Errorf("method = %q, want POST", gotMethod)
	}
	if gotPath != "/clip/v2/resource/geofence_client" {
		t.Errorf("path = %q, want %q", gotPath, "/clip/v2/resource/geofence_client")
	}
}

func TestCreateGeofenceClient_BridgeErrorEnvelope(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"errors":[{"description":"invalid name"}],"data":[]}`))
	})

	_, err := c.CreateGeofenceClient(context.Background(), GeofenceClientCreate{Name: "x"})
	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("CreateGeofenceClient() error = %v, want *APIError", err)
	}
}

func TestUpdateGeofenceClient_Success(t *testing.T) {
	var gotMethod, gotPath string
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		w.Write([]byte(`{"errors":[],"data":[{"rid":"geofence-1","rtype":"geofence_client"}]}`))
	})

	isAtHome := true
	ref, err := c.UpdateGeofenceClient(context.Background(), "geofence-1", GeofenceClientUpdate{IsAtHome: &isAtHome})
	if err != nil {
		t.Fatalf("UpdateGeofenceClient() error = %v", err)
	}
	if want := (ResourceRef{RID: "geofence-1", RType: "geofence_client"}); ref != want {
		t.Errorf("ref = %+v, want %+v", ref, want)
	}
	if gotMethod != http.MethodPut {
		t.Errorf("method = %q, want PUT", gotMethod)
	}
	if gotPath != "/clip/v2/resource/geofence_client/geofence-1" {
		t.Errorf("path = %q, want %q", gotPath, "/clip/v2/resource/geofence_client/geofence-1")
	}
}

func TestDeleteGeofenceClient_Success(t *testing.T) {
	var gotMethod, gotPath string
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		w.Write([]byte(`{"errors":[],"data":[{"rid":"geofence-1","rtype":"geofence_client"}]}`))
	})

	ref, err := c.DeleteGeofenceClient(context.Background(), "geofence-1")
	if err != nil {
		t.Fatalf("DeleteGeofenceClient() error = %v", err)
	}
	if want := (ResourceRef{RID: "geofence-1", RType: "geofence_client"}); ref != want {
		t.Errorf("ref = %+v, want %+v", ref, want)
	}
	if gotMethod != http.MethodDelete {
		t.Errorf("method = %q, want DELETE", gotMethod)
	}
	if gotPath != "/clip/v2/resource/geofence_client/geofence-1" {
		t.Errorf("path = %q, want %q", gotPath, "/clip/v2/resource/geofence_client/geofence-1")
	}
}

func TestGetGeofenceClients_MalformedJSON(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("not json"))
	})

	if _, err := c.GetGeofenceClients(context.Background()); err == nil {
		t.Fatal("GetGeofenceClients() error = nil, want error")
	}
}
