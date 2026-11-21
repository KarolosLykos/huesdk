package ui

import (
	"testing"

	"github.com/karoloslykos/huesdk"
)

func TestBridgeDevice(t *testing.T) {
	devices := []huesdk.Device{
		{ID: "dev-light", Services: []huesdk.ResourceRef{{RID: "svc1", RType: "light"}}},
		{ID: "dev-bridge", Services: []huesdk.ResourceRef{
			{RID: "svc2", RType: "zigbee_connectivity"},
			{RID: "bridge-1", RType: "bridge"},
		}},
	}

	dev, found := bridgeDevice(devices)
	if !found {
		t.Fatal("bridgeDevice() found = false, want true")
	}
	if dev.ID != "dev-bridge" {
		t.Errorf("bridgeDevice() = %q, want dev-bridge", dev.ID)
	}
}

func TestBridgeDevice_NotFound(t *testing.T) {
	devices := []huesdk.Device{
		{ID: "dev-light", Services: []huesdk.ResourceRef{{RID: "svc1", RType: "light"}}},
	}

	_, found := bridgeDevice(devices)
	if found {
		t.Error("bridgeDevice() found = true, want false")
	}
}

func TestBridgeDevice_Empty(t *testing.T) {
	if _, found := bridgeDevice(nil); found {
		t.Error("bridgeDevice(nil) found = true, want false")
	}
}

func TestServiceSummary(t *testing.T) {
	services := []huesdk.ResourceRef{
		{RType: "button"}, {RType: "device_power"}, {RType: "button"},
		{RType: "button"}, {RType: "zigbee_connectivity"}, {RType: "button"},
	}
	got := serviceSummary(services)
	want := "button (4), device_power, zigbee_connectivity"
	if got != want {
		t.Errorf("serviceSummary() = %q, want %q", got, want)
	}
	if got := serviceSummary(nil); got != "—" {
		t.Errorf("serviceSummary(nil) = %q, want —", got)
	}
}

func TestServiceID(t *testing.T) {
	services := []huesdk.ResourceRef{{RID: "b1", RType: "button"}, {RID: "p1", RType: "device_power"}}
	if got := serviceID(services, "device_power"); got != "p1" {
		t.Errorf("serviceID(device_power) = %q, want p1", got)
	}
	if got := serviceID(services, "device_software_update"); got != "" {
		t.Errorf("serviceID(missing) = %q, want empty", got)
	}
}

func TestBatteryText(t *testing.T) {
	level := 87
	tests := []struct {
		state string
		level *int
		want  string
	}{
		{"normal", &level, "87% (normal)"},
		{"", &level, "87%"},
		{"low", nil, "low"},
		{"", nil, "—"},
	}
	for _, tt := range tests {
		var p huesdk.DevicePower
		p.PowerState.BatteryState = tt.state
		p.PowerState.BatteryLevel = tt.level
		if got := batteryText(&p); got != tt.want {
			t.Errorf("batteryText(%q, %v) = %q, want %q", tt.state, tt.level, got, tt.want)
		}
	}
}

func TestOpenDeviceInfo_NoStatusServicesSkipsFetch(t *testing.T) {
	dev := huesdk.Device{ID: "d1", Metadata: huesdk.Metadata{Name: "Bridge"}}
	msg := openDeviceInfo(nil, dev, snapshot{})()
	pm, ok := msg.(pushMsg)
	if !ok {
		t.Fatalf("openDeviceInfo() msg = %T, want pushMsg", msg)
	}
	if pm.then != nil {
		t.Error("openDeviceInfo() scheduled a fetch for a device with no power/update services")
	}
	if pm.page.(*infoPage).loading {
		t.Error("infoPage.loading = true, want false with nothing to fetch")
	}
}
