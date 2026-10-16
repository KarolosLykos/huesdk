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
