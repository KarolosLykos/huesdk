package huesdk

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"testing"
)

const fixtureLightFull = `{
	"id": "light-1",
	"owner": {"rid": "dev-1", "rtype": "device"},
	"metadata": {"name": "Lamp", "archetype": "sultan_bulb"},
	"on": {"on": true},
	"dimming": {"brightness": 75.5},
	"color_temperature": {"mirek": 366, "mirek_valid": true},
	"color": {"xy": {"x": 0.31, "y": 0.32}, "gamut_type": "C"},
	"type": "light"
}`

const fixtureLightMinimal = `{
	"id": "light-2",
	"owner": {"rid": "dev-2", "rtype": "device"},
	"metadata": {"name": "Plug"},
	"on": {"on": false},
	"type": "light"
}`

func TestGetLights_Success(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/clip/v2/resource/light" {
			t.Errorf("request path = %q, want %q", r.URL.Path, "/clip/v2/resource/light")
		}
		w.Write([]byte(`{"errors":[],"data":[` + fixtureLightFull + `,` + fixtureLightMinimal + `]}`))
	})

	lights, err := c.GetLights(context.Background())
	if err != nil {
		t.Fatalf("GetLights() error = %v", err)
	}
	if len(lights) != 2 {
		t.Fatalf("len(lights) = %d, want 2", len(lights))
	}

	full := lights[0]
	if full.ID != "light-1" || full.Metadata.Name != "Lamp" || !full.On.On {
		t.Errorf("lights[0] = %+v, unexpected values", full)
	}
	if full.Dimming == nil || full.Dimming.Brightness != 75.5 {
		t.Errorf("lights[0].Dimming = %+v, want brightness 75.5", full.Dimming)
	}
	if full.ColorTemperature == nil || full.ColorTemperature.Mirek == nil || *full.ColorTemperature.Mirek != 366 {
		t.Errorf("lights[0].ColorTemperature = %+v, want mirek 366", full.ColorTemperature)
	}
	if full.Color == nil || full.Color.GamutType != "C" {
		t.Errorf("lights[0].Color = %+v, want gamut_type C", full.Color)
	}
}

func TestGetLights_MissingOptionalFieldsAreNil(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"errors":[],"data":[` + fixtureLightMinimal + `]}`))
	})

	lights, err := c.GetLights(context.Background())
	if err != nil {
		t.Fatalf("GetLights() error = %v", err)
	}
	if len(lights) != 1 {
		t.Fatalf("len(lights) = %d, want 1", len(lights))
	}

	light := lights[0]
	if light.Dimming != nil {
		t.Errorf("light.Dimming = %+v, want nil for a light without dimming support", light.Dimming)
	}
	if light.ColorTemperature != nil {
		t.Errorf("light.ColorTemperature = %+v, want nil", light.ColorTemperature)
	}
	if light.Color != nil {
		t.Errorf("light.Color = %+v, want nil", light.Color)
	}
}

func TestGetLight_Success(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/clip/v2/resource/light/light-1" {
			t.Errorf("request path = %q, want %q", r.URL.Path, "/clip/v2/resource/light/light-1")
		}
		w.Write([]byte(`{"errors":[],"data":[` + fixtureLightFull + `]}`))
	})

	light, err := c.GetLight(context.Background(), "light-1")
	if err != nil {
		t.Fatalf("GetLight() error = %v", err)
	}
	if light.ID != "light-1" {
		t.Errorf("light.ID = %q, want %q", light.ID, "light-1")
	}
}

func TestGetLight_NotFound(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"errors":[],"data":[]}`))
	})

	_, err := c.GetLight(context.Background(), "missing")
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("GetLight() error = %v, want ErrNotFound", err)
	}
}

func TestGetLights_BridgeErrorEnvelope(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"errors":[{"description":"unauthorized"}],"data":[]}`))
	})

	_, err := c.GetLights(context.Background())
	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("GetLights() error = %v, want *APIError", err)
	}
}

func TestGetLights_MalformedJSON(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("not json"))
	})

	if _, err := c.GetLights(context.Background()); err == nil {
		t.Fatal("GetLights() error = nil, want error")
	}
}

func TestGetLights_Non2xxStatus(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(`{"errors":[],"data":[]}`))
	})

	if _, err := c.GetLights(context.Background()); err == nil {
		t.Fatal("GetLights() error = nil, want error")
	}
}

func TestUpdateLight_Success(t *testing.T) {
	var gotMethod, gotPath string
	var gotBody map[string]any
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		body, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(body, &gotBody)
		w.Write([]byte(`{"errors":[],"data":[{"rid":"light-1","rtype":"light"}]}`))
	})

	brightness := 42.0
	ref, err := c.UpdateLight(context.Background(), "light-1", LightUpdate{
		On:      &OnState{On: true},
		Dimming: &Dimming{Brightness: brightness},
	})
	if err != nil {
		t.Fatalf("UpdateLight() error = %v", err)
	}
	if want := (ResourceRef{RID: "light-1", RType: "light"}); ref != want {
		t.Errorf("ref = %+v, want %+v", ref, want)
	}
	if gotMethod != http.MethodPut {
		t.Errorf("method = %q, want PUT", gotMethod)
	}
	if gotPath != "/clip/v2/resource/light/light-1" {
		t.Errorf("path = %q, want %q", gotPath, "/clip/v2/resource/light/light-1")
	}

	on, _ := gotBody["on"].(map[string]any)
	if on["on"] != true {
		t.Errorf("request body on.on = %v, want true", on["on"])
	}
	dimming, _ := gotBody["dimming"].(map[string]any)
	if dimming["brightness"] != 42.0 {
		t.Errorf("request body dimming.brightness = %v, want 42", dimming["brightness"])
	}
	if _, present := gotBody["color"]; present {
		t.Errorf("request body unexpectedly includes color: %v", gotBody["color"])
	}
}

func TestUpdateLight_BridgeErrorEnvelope(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"errors":[{"description":"unauthorized"}],"data":[]}`))
	})

	_, err := c.UpdateLight(context.Background(), "light-1", LightUpdate{On: &OnState{On: true}})
	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("UpdateLight() error = %v, want *APIError", err)
	}
}

func TestUpdateLight_EmptyDataArray(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"errors":[],"data":[]}`))
	})

	_, err := c.UpdateLight(context.Background(), "light-1", LightUpdate{On: &OnState{On: true}})
	if err == nil {
		t.Fatal("UpdateLight() error = nil, want error for empty data array")
	}
}
