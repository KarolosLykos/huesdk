package ui

import (
	"strings"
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
		{ID: "l2", Owner: huesdk.ResourceRef{RID: "dev2"}},
	}
	zones := []huesdk.Zone{
		{ID: "lights", Children: []huesdk.ResourceRef{{RID: "l1", RType: "light"}, {RID: "l2", RType: "light"}}},
		{ID: "device", Children: []huesdk.ResourceRef{{RID: "dev1", RType: "device"}}},
		{ID: "both", Children: []huesdk.ResourceRef{{RID: "l1", RType: "light"}, {RID: "dev1", RType: "device"}}},
		{ID: "empty"},
	}

	grouped := zoneLights(lights, zones)
	for zone, want := range map[string]int{"lights": 2, "device": 1, "both": 1, "empty": 0} {
		if got := len(grouped[zone]); got != want {
			t.Errorf("zone %q has %d lights, want %d", zone, got, want)
		}
	}
}

// TestZoneMembersReachEveryScreen checks the places that show or use a
// zone's lights, with its members listed as lights, like a real bridge.
func TestZoneMembersReachEveryScreen(t *testing.T) {
	snap := snapshot{
		lights: []huesdk.Light{
			{ID: "l1", Metadata: lightMeta("Sofa"), Owner: huesdk.ResourceRef{RID: "d1", RType: "device"}},
			{ID: "l2", Metadata: lightMeta("Shelf"), Owner: huesdk.ResourceRef{RID: "d2", RType: "device"}},
		},
		zones: []huesdk.Zone{{
			ID: "z1", Metadata: huesdk.Metadata{Name: "Downstairs"},
			Children: []huesdk.ResourceRef{{RID: "l1", RType: "light"}, {RID: "l2", RType: "light"}},
		}},
	}
	d := newDashboard(nil, "192.168.1.23", snap, 110, 38)
	d.sidebar.cursor = int(sidebarZones)
	d.syncCategoryFromSidebar()
	cat := d.stack[0].(*categoryPage)

	if row := cat.zones.Rows()[0]; row[len(row)-1] != "2" {
		t.Errorf("zones table row = %q, want 2 lights in the last column", row)
	}
	if choices := sceneGroupChoices(cat.snap, cat.roomMembers, cat.zoneMembers); len(choices) != 1 || len(choices[0].members) != 2 {
		t.Errorf("scene group choices = %+v, want Downstairs with 2 lights", choices)
	}

	d.focus = focusMain
	if cmd := d.Update(key("enter")); cmd != nil {
		d.Update(cmd())
	}
	if out := d.View(); !strings.Contains(out, "Sofa") || !strings.Contains(out, "Shelf") {
		t.Errorf("zone page doesn't list its lights:\n%s", out)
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
