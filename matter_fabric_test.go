package huesdk

import (
	"context"
	"errors"
	"net/http"
	"testing"
)

const fixtureMatterFabric = `{
	"id": "fabric-1",
	"status": "paired",
	"fabric_data": {"label": "Apple Home", "vendor_id": 4996},
	"creation_time": "2026-09-17T12:00:00Z",
	"type": "matter_fabric"
}`

func TestGetMatterFabrics_Success(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/clip/v2/resource/matter_fabric" {
			t.Errorf("request path = %q, want %q", r.URL.Path, "/clip/v2/resource/matter_fabric")
		}
		w.Write([]byte(`{"errors":[],"data":[` + fixtureMatterFabric + `]}`))
	})

	fabrics, err := c.GetMatterFabrics(context.Background())
	if err != nil {
		t.Fatalf("GetMatterFabrics() error = %v", err)
	}
	if len(fabrics) != 1 || fabrics[0].FabricData == nil || fabrics[0].FabricData.Label != "Apple Home" {
		t.Errorf("fabrics = %+v, unexpected values", fabrics)
	}
}

func TestGetMatterFabric_NotFound(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"errors":[],"data":[]}`))
	})

	_, err := c.GetMatterFabric(context.Background(), "missing")
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("GetMatterFabric() error = %v, want ErrNotFound", err)
	}
}

func TestDeleteMatterFabric_Success(t *testing.T) {
	var gotMethod, gotPath string
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		w.Write([]byte(`{"errors":[],"data":[{"rid":"fabric-1","rtype":"matter_fabric"}]}`))
	})

	ref, err := c.DeleteMatterFabric(context.Background(), "fabric-1")
	if err != nil {
		t.Fatalf("DeleteMatterFabric() error = %v", err)
	}
	if want := (ResourceRef{RID: "fabric-1", RType: "matter_fabric"}); ref != want {
		t.Errorf("ref = %+v, want %+v", ref, want)
	}
	if gotMethod != http.MethodDelete {
		t.Errorf("method = %q, want DELETE", gotMethod)
	}
	if gotPath != "/clip/v2/resource/matter_fabric/fabric-1" {
		t.Errorf("path = %q, want %q", gotPath, "/clip/v2/resource/matter_fabric/fabric-1")
	}
}

func TestGetMatterFabrics_MalformedJSON(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("not json"))
	})

	if _, err := c.GetMatterFabrics(context.Background()); err == nil {
		t.Fatal("GetMatterFabrics() error = nil, want error")
	}
}
