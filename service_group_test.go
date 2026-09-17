package huesdk

import (
	"context"
	"errors"
	"net/http"
	"testing"
)

const fixtureServiceGroup = `{
	"id": "service-group-1",
	"children": [{"rid": "motion-1", "rtype": "motion"}, {"rid": "motion-2", "rtype": "motion"}],
	"services": [{"rid": "grouped-motion-1", "rtype": "grouped_motion"}],
	"metadata": {"name": "Hallway Motion"},
	"type": "service_group"
}`

func TestGetServiceGroups_Success(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/clip/v2/resource/service_group" {
			t.Errorf("request path = %q, want %q", r.URL.Path, "/clip/v2/resource/service_group")
		}
		w.Write([]byte(`{"errors":[],"data":[` + fixtureServiceGroup + `]}`))
	})

	groups, err := c.GetServiceGroups(context.Background())
	if err != nil {
		t.Fatalf("GetServiceGroups() error = %v", err)
	}
	if len(groups) != 1 {
		t.Fatalf("len(groups) = %d, want 1", len(groups))
	}
	g := groups[0]
	if g.ID != "service-group-1" || g.Metadata.Name != "Hallway Motion" {
		t.Errorf("groups[0] = %+v, unexpected values", g)
	}
	if len(g.Children) != 2 || len(g.Services) != 1 {
		t.Errorf("groups[0] children/services = %+v/%+v, unexpected lengths", g.Children, g.Services)
	}
}

func TestGetServiceGroup_NotFound(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"errors":[],"data":[]}`))
	})

	_, err := c.GetServiceGroup(context.Background(), "missing")
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("GetServiceGroup() error = %v, want ErrNotFound", err)
	}
}

func TestCreateServiceGroup_Success(t *testing.T) {
	var gotMethod, gotPath string
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		w.Write([]byte(`{"errors":[],"data":[{"rid":"service-group-1","rtype":"service_group"}]}`))
	})

	ref, err := c.CreateServiceGroup(context.Background(), ServiceGroupCreate{
		Children: []ResourceRef{{RID: "motion-1", RType: "motion"}},
		Metadata: ServiceGroupMetadata{Name: "Hallway Motion"},
	})
	if err != nil {
		t.Fatalf("CreateServiceGroup() error = %v", err)
	}
	if want := (ResourceRef{RID: "service-group-1", RType: "service_group"}); ref != want {
		t.Errorf("ref = %+v, want %+v", ref, want)
	}
	if gotMethod != http.MethodPost {
		t.Errorf("method = %q, want POST", gotMethod)
	}
	if gotPath != "/clip/v2/resource/service_group" {
		t.Errorf("path = %q, want %q", gotPath, "/clip/v2/resource/service_group")
	}
}

func TestCreateServiceGroup_BridgeErrorEnvelope(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"errors":[{"description":"invalid children"}],"data":[]}`))
	})

	_, err := c.CreateServiceGroup(context.Background(), ServiceGroupCreate{Metadata: ServiceGroupMetadata{Name: "x"}})
	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("CreateServiceGroup() error = %v, want *APIError", err)
	}
}

func TestUpdateServiceGroup_Success(t *testing.T) {
	var gotMethod, gotPath string
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		w.Write([]byte(`{"errors":[],"data":[{"rid":"service-group-1","rtype":"service_group"}]}`))
	})

	ref, err := c.UpdateServiceGroup(context.Background(), "service-group-1", ServiceGroupUpdate{
		Metadata: &ServiceGroupMetadata{Name: "Renamed"},
	})
	if err != nil {
		t.Fatalf("UpdateServiceGroup() error = %v", err)
	}
	if want := (ResourceRef{RID: "service-group-1", RType: "service_group"}); ref != want {
		t.Errorf("ref = %+v, want %+v", ref, want)
	}
	if gotMethod != http.MethodPut {
		t.Errorf("method = %q, want PUT", gotMethod)
	}
	if gotPath != "/clip/v2/resource/service_group/service-group-1" {
		t.Errorf("path = %q, want %q", gotPath, "/clip/v2/resource/service_group/service-group-1")
	}
}

func TestDeleteServiceGroup_Success(t *testing.T) {
	var gotMethod, gotPath string
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		w.Write([]byte(`{"errors":[],"data":[{"rid":"service-group-1","rtype":"service_group"}]}`))
	})

	ref, err := c.DeleteServiceGroup(context.Background(), "service-group-1")
	if err != nil {
		t.Fatalf("DeleteServiceGroup() error = %v", err)
	}
	if want := (ResourceRef{RID: "service-group-1", RType: "service_group"}); ref != want {
		t.Errorf("ref = %+v, want %+v", ref, want)
	}
	if gotMethod != http.MethodDelete {
		t.Errorf("method = %q, want DELETE", gotMethod)
	}
	if gotPath != "/clip/v2/resource/service_group/service-group-1" {
		t.Errorf("path = %q, want %q", gotPath, "/clip/v2/resource/service_group/service-group-1")
	}
}

func TestGetServiceGroups_MalformedJSON(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("not json"))
	})

	if _, err := c.GetServiceGroups(context.Background()); err == nil {
		t.Fatal("GetServiceGroups() error = nil, want error")
	}
}
