package huesdk

import (
	"context"
	"errors"
	"net/http"
	"testing"
)

const fixtureMotionAreaConfiguration = `{
	"id": "area-config-1",
	"name": "Front Yard",
	"group": {"rid": "zone-1", "rtype": "zone"},
	"participants": [{"resource": {"rid": "camera-1", "rtype": "device"}, "status": {"health": "healthy"}}],
	"services": [{"rid": "security-area-1", "rtype": "security_area_motion"}],
	"health": "healthy",
	"enabled": true,
	"type": "motion_area_configuration"
}`

func TestGetMotionAreaConfigurations_Success(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/clip/v2/resource/motion_area_configuration" {
			t.Errorf("request path = %q, want %q", r.URL.Path, "/clip/v2/resource/motion_area_configuration")
		}
		w.Write([]byte(`{"errors":[],"data":[` + fixtureMotionAreaConfiguration + `]}`))
	})

	areas, err := c.GetMotionAreaConfigurations(context.Background())
	if err != nil {
		t.Fatalf("GetMotionAreaConfigurations() error = %v", err)
	}
	if len(areas) != 1 || areas[0].Name != "Front Yard" || areas[0].Health != "healthy" {
		t.Errorf("areas = %+v, unexpected values", areas)
	}
	if len(areas[0].Participants) != 1 || areas[0].Participants[0].Status.Health != "healthy" {
		t.Errorf("areas[0].Participants = %+v, unexpected values", areas[0].Participants)
	}
}

func TestGetMotionAreaConfiguration_NotFound(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"errors":[],"data":[]}`))
	})

	_, err := c.GetMotionAreaConfiguration(context.Background(), "missing")
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("GetMotionAreaConfiguration() error = %v, want ErrNotFound", err)
	}
}

func TestCreateMotionAreaConfiguration_Success(t *testing.T) {
	var gotMethod, gotPath string
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		w.Write([]byte(`{"errors":[],"data":[{"rid":"area-config-1","rtype":"motion_area_configuration"}]}`))
	})

	ref, err := c.CreateMotionAreaConfiguration(context.Background(), MotionAreaConfigurationCreate{
		Name:  "Front Yard",
		Group: ResourceRef{RID: "zone-1", RType: "zone"},
		Participants: []MotionAreaParticipantRef{
			{Resource: ResourceRef{RID: "camera-1", RType: "device"}},
		},
	})
	if err != nil {
		t.Fatalf("CreateMotionAreaConfiguration() error = %v", err)
	}
	if want := (ResourceRef{RID: "area-config-1", RType: "motion_area_configuration"}); ref != want {
		t.Errorf("ref = %+v, want %+v", ref, want)
	}
	if gotMethod != http.MethodPost {
		t.Errorf("method = %q, want POST", gotMethod)
	}
	if gotPath != "/clip/v2/resource/motion_area_configuration" {
		t.Errorf("path = %q, want %q", gotPath, "/clip/v2/resource/motion_area_configuration")
	}
}

func TestCreateMotionAreaConfiguration_BridgeErrorEnvelope(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"errors":[{"description":"invalid group"}],"data":[]}`))
	})

	_, err := c.CreateMotionAreaConfiguration(context.Background(), MotionAreaConfigurationCreate{Name: "x"})
	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("CreateMotionAreaConfiguration() error = %v, want *APIError", err)
	}
}

func TestUpdateMotionAreaConfiguration_Success(t *testing.T) {
	var gotMethod, gotPath string
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		w.Write([]byte(`{"errors":[],"data":[{"rid":"area-config-1","rtype":"motion_area_configuration"}]}`))
	})

	name := "Backyard"
	ref, err := c.UpdateMotionAreaConfiguration(context.Background(), "area-config-1", MotionAreaConfigurationUpdate{Name: &name})
	if err != nil {
		t.Fatalf("UpdateMotionAreaConfiguration() error = %v", err)
	}
	if want := (ResourceRef{RID: "area-config-1", RType: "motion_area_configuration"}); ref != want {
		t.Errorf("ref = %+v, want %+v", ref, want)
	}
	if gotMethod != http.MethodPut {
		t.Errorf("method = %q, want PUT", gotMethod)
	}
	if gotPath != "/clip/v2/resource/motion_area_configuration/area-config-1" {
		t.Errorf("path = %q, want %q", gotPath, "/clip/v2/resource/motion_area_configuration/area-config-1")
	}
}

func TestDeleteMotionAreaConfiguration_Success(t *testing.T) {
	var gotMethod, gotPath string
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		w.Write([]byte(`{"errors":[],"data":[{"rid":"area-config-1","rtype":"motion_area_configuration"}]}`))
	})

	ref, err := c.DeleteMotionAreaConfiguration(context.Background(), "area-config-1")
	if err != nil {
		t.Fatalf("DeleteMotionAreaConfiguration() error = %v", err)
	}
	if want := (ResourceRef{RID: "area-config-1", RType: "motion_area_configuration"}); ref != want {
		t.Errorf("ref = %+v, want %+v", ref, want)
	}
	if gotMethod != http.MethodDelete {
		t.Errorf("method = %q, want DELETE", gotMethod)
	}
	if gotPath != "/clip/v2/resource/motion_area_configuration/area-config-1" {
		t.Errorf("path = %q, want %q", gotPath, "/clip/v2/resource/motion_area_configuration/area-config-1")
	}
}

func TestGetMotionAreaConfigurations_MalformedJSON(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("not json"))
	})

	if _, err := c.GetMotionAreaConfigurations(context.Background()); err == nil {
		t.Fatal("GetMotionAreaConfigurations() error = nil, want error")
	}
}
