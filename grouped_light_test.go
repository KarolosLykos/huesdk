package huesdk

import (
	"context"
	"errors"
	"net/http"
	"testing"
)

const fixtureGroupedLight = `{
	"id": "grouped-light-1",
	"owner": {"rid": "room-1", "rtype": "room"},
	"on": {"on": true},
	"dimming": {"brightness": 60},
	"type": "grouped_light"
}`

func TestGetGroupedLights_Success(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/clip/v2/resource/grouped_light" {
			t.Errorf("request path = %q, want %q", r.URL.Path, "/clip/v2/resource/grouped_light")
		}
		w.Write([]byte(`{"errors":[],"data":[` + fixtureGroupedLight + `]}`))
	})

	lights, err := c.GetGroupedLights(context.Background())
	if err != nil {
		t.Fatalf("GetGroupedLights() error = %v", err)
	}
	if len(lights) != 1 {
		t.Fatalf("len(lights) = %d, want 1", len(lights))
	}
	gl := lights[0]
	if gl.On == nil || !gl.On.On {
		t.Errorf("lights[0].On = %+v, want on=true", gl.On)
	}
	if gl.Dimming == nil || gl.Dimming.Brightness != 60 {
		t.Errorf("lights[0].Dimming = %+v, want brightness 60", gl.Dimming)
	}
}

func TestGetGroupedLight_NotFound(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"errors":[],"data":[]}`))
	})

	_, err := c.GetGroupedLight(context.Background(), "missing")
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("GetGroupedLight() error = %v, want ErrNotFound", err)
	}
}

func TestUpdateGroupedLight_Success(t *testing.T) {
	var gotMethod, gotPath string
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		w.Write([]byte(`{"errors":[],"data":[{"rid":"grouped-light-1","rtype":"grouped_light"}]}`))
	})

	ref, err := c.UpdateGroupedLight(context.Background(), "grouped-light-1", GroupedLightUpdate{
		On: &OnState{On: false},
	})
	if err != nil {
		t.Fatalf("UpdateGroupedLight() error = %v", err)
	}
	if want := (ResourceRef{RID: "grouped-light-1", RType: "grouped_light"}); ref != want {
		t.Errorf("ref = %+v, want %+v", ref, want)
	}
	if gotMethod != http.MethodPut {
		t.Errorf("method = %q, want PUT", gotMethod)
	}
	if gotPath != "/clip/v2/resource/grouped_light/grouped-light-1" {
		t.Errorf("path = %q, want %q", gotPath, "/clip/v2/resource/grouped_light/grouped-light-1")
	}
}

func TestUpdateGroupedLight_BridgeErrorEnvelope(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"errors":[{"description":"unauthorized"}],"data":[]}`))
	})

	_, err := c.UpdateGroupedLight(context.Background(), "grouped-light-1", GroupedLightUpdate{On: &OnState{On: true}})
	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("UpdateGroupedLight() error = %v, want *APIError", err)
	}
}

func TestGetGroupedLights_MissingOptionalFieldsAreNil(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"errors":[],"data":[{"id":"grouped-light-2","owner":{"rid":"zone-1","rtype":"zone"},"type":"grouped_light"}]}`))
	})

	lights, err := c.GetGroupedLights(context.Background())
	if err != nil {
		t.Fatalf("GetGroupedLights() error = %v", err)
	}
	if lights[0].On != nil {
		t.Errorf("lights[0].On = %+v, want nil", lights[0].On)
	}
	if lights[0].Dimming != nil {
		t.Errorf("lights[0].Dimming = %+v, want nil", lights[0].Dimming)
	}
}

func TestGetGroupedLights_MalformedJSON(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("not json"))
	})

	if _, err := c.GetGroupedLights(context.Background()); err == nil {
		t.Fatal("GetGroupedLights() error = nil, want error")
	}
}

func TestGetGroupedLights_Non2xxStatus(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(`{"errors":[],"data":[]}`))
	})

	if _, err := c.GetGroupedLights(context.Background()); err == nil {
		t.Fatal("GetGroupedLights() error = nil, want error")
	}
}
