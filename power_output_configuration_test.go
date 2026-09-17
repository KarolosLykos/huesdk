package huesdk

import (
	"context"
	"errors"
	"net/http"
	"testing"
)

const fixturePowerOutputConfiguration = `{
	"id": "power-config-1",
	"owner": {"rid": "device-1", "rtype": "device"},
	"output_mode": {"status": "set", "mode": "controllable", "mode_values": ["controllable", "always_on"]},
	"linked_services": [{"rid": "light-1", "rtype": "light"}],
	"type": "power_output_configuration"
}`

func TestGetPowerOutputConfigurations_Success(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/clip/v2/resource/power_output_configuration" {
			t.Errorf("request path = %q, want %q", r.URL.Path, "/clip/v2/resource/power_output_configuration")
		}
		w.Write([]byte(`{"errors":[],"data":[` + fixturePowerOutputConfiguration + `]}`))
	})

	configs, err := c.GetPowerOutputConfigurations(context.Background())
	if err != nil {
		t.Fatalf("GetPowerOutputConfigurations() error = %v", err)
	}
	if len(configs) != 1 || configs[0].OutputMode == nil || configs[0].OutputMode.Mode != "controllable" {
		t.Errorf("configs = %+v, unexpected values", configs)
	}
}

func TestGetPowerOutputConfiguration_NotFound(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"errors":[],"data":[]}`))
	})

	_, err := c.GetPowerOutputConfiguration(context.Background(), "missing")
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("GetPowerOutputConfiguration() error = %v, want ErrNotFound", err)
	}
}

func TestUpdatePowerOutputConfiguration_Success(t *testing.T) {
	var gotMethod, gotPath string
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		w.Write([]byte(`{"errors":[],"data":[{"rid":"power-config-1","rtype":"power_output_configuration"}]}`))
	})

	ref, err := c.UpdatePowerOutputConfiguration(context.Background(), "power-config-1", PowerOutputConfigurationUpdate{
		OutputMode: &PowerOutputModeUpdate{Mode: "always_on"},
	})
	if err != nil {
		t.Fatalf("UpdatePowerOutputConfiguration() error = %v", err)
	}
	if want := (ResourceRef{RID: "power-config-1", RType: "power_output_configuration"}); ref != want {
		t.Errorf("ref = %+v, want %+v", ref, want)
	}
	if gotMethod != http.MethodPut {
		t.Errorf("method = %q, want PUT", gotMethod)
	}
	if gotPath != "/clip/v2/resource/power_output_configuration/power-config-1" {
		t.Errorf("path = %q, want %q", gotPath, "/clip/v2/resource/power_output_configuration/power-config-1")
	}
}

func TestGetPowerOutputConfigurations_MalformedJSON(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("not json"))
	})

	if _, err := c.GetPowerOutputConfigurations(context.Background()); err == nil {
		t.Fatal("GetPowerOutputConfigurations() error = nil, want error")
	}
}
