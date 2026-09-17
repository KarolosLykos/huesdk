package huesdk

import (
	"context"
	"errors"
	"net/http"
	"testing"
)

const fixtureDevicePower = `{
	"id": "device-power-1",
	"owner": {"rid": "device-1", "rtype": "device"},
	"power_state": {"battery_state": "normal", "battery_level": 87},
	"type": "device_power"
}`

func TestGetDevicePowers_Success(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/clip/v2/resource/device_power" {
			t.Errorf("request path = %q, want %q", r.URL.Path, "/clip/v2/resource/device_power")
		}
		w.Write([]byte(`{"errors":[],"data":[` + fixtureDevicePower + `]}`))
	})

	powers, err := c.GetDevicePowers(context.Background())
	if err != nil {
		t.Fatalf("GetDevicePowers() error = %v", err)
	}
	if len(powers) != 1 {
		t.Fatalf("len(powers) = %d, want 1", len(powers))
	}
	p := powers[0]
	if p.PowerState.BatteryState != "normal" || p.PowerState.BatteryLevel == nil || *p.PowerState.BatteryLevel != 87 {
		t.Errorf("powers[0].PowerState = %+v, unexpected values", p.PowerState)
	}
}

func TestGetDevicePower_NotFound(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"errors":[],"data":[]}`))
	})

	_, err := c.GetDevicePower(context.Background(), "missing")
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("GetDevicePower() error = %v, want ErrNotFound", err)
	}
}

func TestGetDevicePowers_MalformedJSON(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("not json"))
	})

	if _, err := c.GetDevicePowers(context.Background()); err == nil {
		t.Fatal("GetDevicePowers() error = nil, want error")
	}
}
