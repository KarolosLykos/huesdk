package huesdk

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
)

const fixtureEntertainmentConfiguration = `{
	"id": "ent-config-1",
	"metadata": {"name": "Living Room TV"},
	"configuration_type": "screen",
	"status": "inactive",
	"stream_proxy": {"mode": "auto"},
	"channels": [
		{
			"channel_id": 0,
			"position": {"x": 0, "y": 1, "z": 0},
			"members": [{"service": {"rid": "light-1", "rtype": "light"}, "index": 0}]
		}
	],
	"locations": {
		"service_locations": [
			{"service": {"rid": "light-1", "rtype": "light"}, "positions": [{"x": 0, "y": 1, "z": 0}], "equalization_factor": 1}
		]
	},
	"type": "entertainment_configuration"
}`

func TestGetEntertainmentConfigurations_Success(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/clip/v2/resource/entertainment_configuration" {
			t.Errorf("request path = %q, want %q", r.URL.Path, "/clip/v2/resource/entertainment_configuration")
		}
		w.Write([]byte(`{"errors":[],"data":[` + fixtureEntertainmentConfiguration + `]}`))
	})

	configs, err := c.GetEntertainmentConfigurations(context.Background())
	if err != nil {
		t.Fatalf("GetEntertainmentConfigurations() error = %v", err)
	}
	if len(configs) != 1 || configs[0].Metadata.Name != "Living Room TV" || configs[0].Status != "inactive" {
		t.Errorf("configs = %+v, unexpected values", configs)
	}
	if len(configs[0].Channels) != 1 || configs[0].Channels[0].Position.Y != 1 {
		t.Errorf("configs[0].Channels = %+v, unexpected values", configs[0].Channels)
	}
	if len(configs[0].Locations.ServiceLocations) != 1 {
		t.Errorf("configs[0].Locations = %+v, unexpected values", configs[0].Locations)
	}
}

func TestGetEntertainmentConfiguration_NotFound(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"errors":[],"data":[]}`))
	})

	_, err := c.GetEntertainmentConfiguration(context.Background(), "missing")
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("GetEntertainmentConfiguration() error = %v, want ErrNotFound", err)
	}
}

func TestCreateEntertainmentConfiguration_Success(t *testing.T) {
	var gotMethod, gotPath string
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		w.Write([]byte(`{"errors":[],"data":[{"rid":"ent-config-1","rtype":"entertainment_configuration"}]}`))
	})

	ref, err := c.CreateEntertainmentConfiguration(context.Background(), EntertainmentConfigurationCreate{
		Metadata:          EntertainmentMetadata{Name: "Living Room TV"},
		ConfigurationType: "screen",
		Locations: EntertainmentLocations{
			ServiceLocations: []EntertainmentServiceLocation{{
				Service:   ResourceRef{RID: "entertainment-1", RType: "entertainment"},
				Positions: []Position{{X: 0, Y: 1, Z: 0}},
			}},
		},
	})
	if err != nil {
		t.Fatalf("CreateEntertainmentConfiguration() error = %v", err)
	}
	if want := (ResourceRef{RID: "ent-config-1", RType: "entertainment_configuration"}); ref != want {
		t.Errorf("ref = %+v, want %+v", ref, want)
	}
	if gotMethod != http.MethodPost {
		t.Errorf("method = %q, want POST", gotMethod)
	}
	if gotPath != "/clip/v2/resource/entertainment_configuration" {
		t.Errorf("path = %q, want %q", gotPath, "/clip/v2/resource/entertainment_configuration")
	}
}

func TestCreateEntertainmentConfiguration_BridgeErrorEnvelope(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"errors":[{"description":"invalid locations"}],"data":[]}`))
	})

	_, err := c.CreateEntertainmentConfiguration(context.Background(), EntertainmentConfigurationCreate{
		Metadata: EntertainmentMetadata{Name: "x"},
	})
	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("CreateEntertainmentConfiguration() error = %v, want *APIError", err)
	}
}

func TestUpdateEntertainmentConfiguration_Success(t *testing.T) {
	var gotMethod, gotPath string
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		w.Write([]byte(`{"errors":[],"data":[{"rid":"ent-config-1","rtype":"entertainment_configuration"}]}`))
	})

	ref, err := c.UpdateEntertainmentConfiguration(context.Background(), "ent-config-1", EntertainmentConfigurationUpdate{
		Metadata: &EntertainmentMetadata{Name: "Renamed"},
	})
	if err != nil {
		t.Fatalf("UpdateEntertainmentConfiguration() error = %v", err)
	}
	if want := (ResourceRef{RID: "ent-config-1", RType: "entertainment_configuration"}); ref != want {
		t.Errorf("ref = %+v, want %+v", ref, want)
	}
	if gotMethod != http.MethodPut {
		t.Errorf("method = %q, want PUT", gotMethod)
	}
	if gotPath != "/clip/v2/resource/entertainment_configuration/ent-config-1" {
		t.Errorf("path = %q, want %q", gotPath, "/clip/v2/resource/entertainment_configuration/ent-config-1")
	}
}

func TestStartEntertainmentStream_Success(t *testing.T) {
	var gotBody string
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		buf, _ := io.ReadAll(r.Body)
		gotBody = string(buf)
		w.Write([]byte(`{"errors":[],"data":[{"rid":"ent-config-1","rtype":"entertainment_configuration"}]}`))
	})

	ref, err := c.StartEntertainmentStream(context.Background(), "ent-config-1")
	if err != nil {
		t.Fatalf("StartEntertainmentStream() error = %v", err)
	}
	if want := (ResourceRef{RID: "ent-config-1", RType: "entertainment_configuration"}); ref != want {
		t.Errorf("ref = %+v, want %+v", ref, want)
	}
	if !strings.Contains(gotBody, `"action":"start"`) {
		t.Errorf("request body = %q, want it to contain the start action", gotBody)
	}
}

func TestStopEntertainmentStream_Success(t *testing.T) {
	var gotBody string
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		buf, _ := io.ReadAll(r.Body)
		gotBody = string(buf)
		w.Write([]byte(`{"errors":[],"data":[{"rid":"ent-config-1","rtype":"entertainment_configuration"}]}`))
	})

	_, err := c.StopEntertainmentStream(context.Background(), "ent-config-1")
	if err != nil {
		t.Fatalf("StopEntertainmentStream() error = %v", err)
	}
	if !strings.Contains(gotBody, `"action":"stop"`) {
		t.Errorf("request body = %q, want it to contain the stop action", gotBody)
	}
}

func TestDeleteEntertainmentConfiguration_Success(t *testing.T) {
	var gotMethod, gotPath string
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		w.Write([]byte(`{"errors":[],"data":[{"rid":"ent-config-1","rtype":"entertainment_configuration"}]}`))
	})

	ref, err := c.DeleteEntertainmentConfiguration(context.Background(), "ent-config-1")
	if err != nil {
		t.Fatalf("DeleteEntertainmentConfiguration() error = %v", err)
	}
	if want := (ResourceRef{RID: "ent-config-1", RType: "entertainment_configuration"}); ref != want {
		t.Errorf("ref = %+v, want %+v", ref, want)
	}
	if gotMethod != http.MethodDelete {
		t.Errorf("method = %q, want DELETE", gotMethod)
	}
	if gotPath != "/clip/v2/resource/entertainment_configuration/ent-config-1" {
		t.Errorf("path = %q, want %q", gotPath, "/clip/v2/resource/entertainment_configuration/ent-config-1")
	}
}

func TestGetEntertainmentConfigurations_MalformedJSON(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("not json"))
	})

	if _, err := c.GetEntertainmentConfigurations(context.Background()); err == nil {
		t.Fatal("GetEntertainmentConfigurations() error = nil, want error")
	}
}
