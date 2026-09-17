package huesdk

import (
	"context"
	"errors"
	"net/http"
	"testing"
)

const fixtureSwitchInputConfiguration = `{
	"id": "switch-config-1",
	"owner": {"rid": "device-1", "rtype": "device"},
	"switch_mode": {"status": "set", "mode": "switch_dual_rocker", "mode_values": ["switch_single_rocker", "switch_dual_rocker"]},
	"linked_services": [{"rid": "light-1", "rtype": "light"}],
	"type": "switch_input_configuration"
}`

func TestGetSwitchInputConfigurations_Success(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/clip/v2/resource/switch_input_configuration" {
			t.Errorf("request path = %q, want %q", r.URL.Path, "/clip/v2/resource/switch_input_configuration")
		}
		w.Write([]byte(`{"errors":[],"data":[` + fixtureSwitchInputConfiguration + `]}`))
	})

	configs, err := c.GetSwitchInputConfigurations(context.Background())
	if err != nil {
		t.Fatalf("GetSwitchInputConfigurations() error = %v", err)
	}
	if len(configs) != 1 || configs[0].SwitchMode == nil || configs[0].SwitchMode.Mode != "switch_dual_rocker" {
		t.Errorf("configs = %+v, unexpected values", configs)
	}
}

func TestGetSwitchInputConfiguration_NotFound(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"errors":[],"data":[]}`))
	})

	_, err := c.GetSwitchInputConfiguration(context.Background(), "missing")
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("GetSwitchInputConfiguration() error = %v, want ErrNotFound", err)
	}
}

func TestUpdateSwitchInputConfiguration_Success(t *testing.T) {
	var gotMethod, gotPath string
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		w.Write([]byte(`{"errors":[],"data":[{"rid":"switch-config-1","rtype":"switch_input_configuration"}]}`))
	})

	ref, err := c.UpdateSwitchInputConfiguration(context.Background(), "switch-config-1", SwitchInputConfigurationUpdate{
		SwitchMode: &SwitchModeUpdate{Mode: "switch_single_rocker"},
	})
	if err != nil {
		t.Fatalf("UpdateSwitchInputConfiguration() error = %v", err)
	}
	if want := (ResourceRef{RID: "switch-config-1", RType: "switch_input_configuration"}); ref != want {
		t.Errorf("ref = %+v, want %+v", ref, want)
	}
	if gotMethod != http.MethodPut {
		t.Errorf("method = %q, want PUT", gotMethod)
	}
	if gotPath != "/clip/v2/resource/switch_input_configuration/switch-config-1" {
		t.Errorf("path = %q, want %q", gotPath, "/clip/v2/resource/switch_input_configuration/switch-config-1")
	}
}

func TestGetSwitchInputConfigurations_MalformedJSON(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("not json"))
	})

	if _, err := c.GetSwitchInputConfigurations(context.Background()); err == nil {
		t.Fatal("GetSwitchInputConfigurations() error = nil, want error")
	}
}
