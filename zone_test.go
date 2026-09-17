package huesdk

import (
	"context"
	"errors"
	"net/http"
	"testing"
)

const fixtureZone = `{
	"id": "zone-1",
	"children": [{"rid": "light-1", "rtype": "light"}],
	"services": [{"rid": "grouped-light-1", "rtype": "grouped_light"}],
	"metadata": {"name": "TV Zone", "archetype": "tv"},
	"type": "zone"
}`

func TestGetZones_Success(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/clip/v2/resource/zone" {
			t.Errorf("request path = %q, want %q", r.URL.Path, "/clip/v2/resource/zone")
		}
		w.Write([]byte(`{"errors":[],"data":[` + fixtureZone + `]}`))
	})

	zones, err := c.GetZones(context.Background())
	if err != nil {
		t.Fatalf("GetZones() error = %v", err)
	}
	if len(zones) != 1 {
		t.Fatalf("len(zones) = %d, want 1", len(zones))
	}
	want := Zone{
		ID:       "zone-1",
		Children: []ResourceRef{{RID: "light-1", RType: "light"}},
		Services: []ResourceRef{{RID: "grouped-light-1", RType: "grouped_light"}},
		Metadata: GroupMetadata{Name: "TV Zone", Archetype: "tv"},
		Type:     "zone",
	}
	if !zoneEqual(zones[0], want) {
		t.Errorf("zones[0] = %+v, want %+v", zones[0], want)
	}
}

func zoneEqual(a, b Zone) bool {
	if a.ID != b.ID || a.Metadata != b.Metadata || a.Type != b.Type {
		return false
	}
	if len(a.Children) != len(b.Children) || len(a.Services) != len(b.Services) {
		return false
	}
	for i := range a.Children {
		if a.Children[i] != b.Children[i] {
			return false
		}
	}
	for i := range a.Services {
		if a.Services[i] != b.Services[i] {
			return false
		}
	}
	return true
}

func TestGetZone_Success(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/clip/v2/resource/zone/zone-1" {
			t.Errorf("request path = %q, want %q", r.URL.Path, "/clip/v2/resource/zone/zone-1")
		}
		w.Write([]byte(`{"errors":[],"data":[` + fixtureZone + `]}`))
	})

	zone, err := c.GetZone(context.Background(), "zone-1")
	if err != nil {
		t.Fatalf("GetZone() error = %v", err)
	}
	if zone.ID != "zone-1" {
		t.Errorf("zone.ID = %q, want %q", zone.ID, "zone-1")
	}
}

func TestGetZone_NotFound(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"errors":[],"data":[]}`))
	})

	_, err := c.GetZone(context.Background(), "missing")
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("GetZone() error = %v, want ErrNotFound", err)
	}
}

func TestCreateZone_Success(t *testing.T) {
	var gotMethod, gotPath string
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		w.Write([]byte(`{"errors":[],"data":[{"rid":"zone-1","rtype":"zone"}]}`))
	})

	ref, err := c.CreateZone(context.Background(), ZoneCreate{
		Children: []ResourceRef{{RID: "light-1", RType: "light"}},
		Metadata: GroupMetadata{Name: "TV Zone", Archetype: "tv"},
	})
	if err != nil {
		t.Fatalf("CreateZone() error = %v", err)
	}
	if want := (ResourceRef{RID: "zone-1", RType: "zone"}); ref != want {
		t.Errorf("ref = %+v, want %+v", ref, want)
	}
	if gotMethod != http.MethodPost {
		t.Errorf("method = %q, want POST", gotMethod)
	}
	if gotPath != "/clip/v2/resource/zone" {
		t.Errorf("path = %q, want %q", gotPath, "/clip/v2/resource/zone")
	}
}

func TestCreateZone_BridgeErrorEnvelope(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"errors":[{"description":"invalid children"}],"data":[]}`))
	})

	_, err := c.CreateZone(context.Background(), ZoneCreate{Metadata: GroupMetadata{Name: "x"}})
	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("CreateZone() error = %v, want *APIError", err)
	}
}

func TestUpdateZone_Success(t *testing.T) {
	var gotMethod, gotPath string
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		w.Write([]byte(`{"errors":[],"data":[{"rid":"zone-1","rtype":"zone"}]}`))
	})

	name := "Renamed Zone"
	ref, err := c.UpdateZone(context.Background(), "zone-1", ZoneUpdate{
		Metadata: &GroupMetadata{Name: name},
	})
	if err != nil {
		t.Fatalf("UpdateZone() error = %v", err)
	}
	if want := (ResourceRef{RID: "zone-1", RType: "zone"}); ref != want {
		t.Errorf("ref = %+v, want %+v", ref, want)
	}
	if gotMethod != http.MethodPut {
		t.Errorf("method = %q, want PUT", gotMethod)
	}
	if gotPath != "/clip/v2/resource/zone/zone-1" {
		t.Errorf("path = %q, want %q", gotPath, "/clip/v2/resource/zone/zone-1")
	}
}

func TestDeleteZone_Success(t *testing.T) {
	var gotMethod, gotPath string
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		w.Write([]byte(`{"errors":[],"data":[{"rid":"zone-1","rtype":"zone"}]}`))
	})

	ref, err := c.DeleteZone(context.Background(), "zone-1")
	if err != nil {
		t.Fatalf("DeleteZone() error = %v", err)
	}
	if want := (ResourceRef{RID: "zone-1", RType: "zone"}); ref != want {
		t.Errorf("ref = %+v, want %+v", ref, want)
	}
	if gotMethod != http.MethodDelete {
		t.Errorf("method = %q, want DELETE", gotMethod)
	}
	if gotPath != "/clip/v2/resource/zone/zone-1" {
		t.Errorf("path = %q, want %q", gotPath, "/clip/v2/resource/zone/zone-1")
	}
}

func TestDeleteZone_EmptyDataArray(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"errors":[],"data":[]}`))
	})

	_, err := c.DeleteZone(context.Background(), "zone-1")
	if err == nil {
		t.Fatal("DeleteZone() error = nil, want error for empty data array")
	}
}

func TestGetZones_MalformedJSON(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("not json"))
	})

	if _, err := c.GetZones(context.Background()); err == nil {
		t.Fatal("GetZones() error = nil, want error")
	}
}

func TestGetZones_Non2xxStatus(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(`{"errors":[],"data":[]}`))
	})

	if _, err := c.GetZones(context.Background()); err == nil {
		t.Fatal("GetZones() error = nil, want error")
	}
}
