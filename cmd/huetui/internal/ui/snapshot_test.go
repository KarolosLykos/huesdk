package ui

import (
	"testing"

	"github.com/karoloslykos/huesdk"
)

func TestDeviceRoom(t *testing.T) {
	rooms := []huesdk.Room{
		{ID: "room1", Children: []huesdk.ResourceRef{
			{RID: "dev1", RType: "device"},
			{RID: "dev2", RType: "device"},
		}},
		{ID: "room2", Children: []huesdk.ResourceRef{
			{RID: "dev3", RType: "device"},
			{RID: "light-service-1", RType: "light"}, // non-device children are ignored
		}},
	}

	got := deviceRoom(rooms)
	want := map[string]string{"dev1": "room1", "dev2": "room1", "dev3": "room2"}
	if len(got) != len(want) {
		t.Fatalf("deviceRoom() = %v, want %v", got, want)
	}
	for k, v := range want {
		if got[k] != v {
			t.Errorf("deviceRoom()[%q] = %q, want %q", k, got[k], v)
		}
	}
}

func TestDeviceZones(t *testing.T) {
	zones := []huesdk.Zone{
		{ID: "zoneA", Children: []huesdk.ResourceRef{{RID: "dev1", RType: "device"}}},
		{ID: "zoneB", Children: []huesdk.ResourceRef{{RID: "dev1", RType: "device"}}},
	}

	got := deviceZones(zones)
	if len(got["dev1"]) != 2 {
		t.Fatalf("deviceZones()[dev1] = %v, want 2 zones", got["dev1"])
	}
}

func TestRoomLightsAndUnassigned(t *testing.T) {
	lights := []huesdk.Light{
		{ID: "l1", Owner: huesdk.ResourceRef{RID: "dev1"}},
		{ID: "l2", Owner: huesdk.ResourceRef{RID: "dev2"}},
		{ID: "l3", Owner: huesdk.ResourceRef{RID: "dev-unassigned"}},
	}
	byDevice := map[string]string{"dev1": "room1", "dev2": "room1"}

	grouped := roomLights(lights, byDevice)
	if len(grouped["room1"]) != 2 {
		t.Fatalf("roomLights()[room1] = %d lights, want 2", len(grouped["room1"]))
	}

	unassigned := unassignedLights(lights, byDevice)
	if len(unassigned) != 1 || unassigned[0].ID != "l3" {
		t.Fatalf("unassignedLights() = %v, want [l3]", unassigned)
	}
}

func TestZoneLights(t *testing.T) {
	lights := []huesdk.Light{
		{ID: "l1", Owner: huesdk.ResourceRef{RID: "dev1"}},
	}
	byDevice := map[string][]string{"dev1": {"zoneA", "zoneB"}}

	grouped := zoneLights(lights, byDevice)
	if len(grouped["zoneA"]) != 1 || len(grouped["zoneB"]) != 1 {
		t.Fatalf("zoneLights() = %v, want l1 in both zoneA and zoneB", grouped)
	}
}

func TestGroupedLightFor(t *testing.T) {
	groupedLights := []huesdk.GroupedLight{
		{ID: "gl1", Owner: huesdk.ResourceRef{RID: "room1"}},
	}

	gl, ok := groupedLightFor(groupedLights, "room1")
	if !ok || gl.ID != "gl1" {
		t.Fatalf("groupedLightFor(room1) = %+v, %v, want gl1, true", gl, ok)
	}

	if _, ok := groupedLightFor(groupedLights, "missing"); ok {
		t.Error("groupedLightFor(missing) ok = true, want false")
	}
}
