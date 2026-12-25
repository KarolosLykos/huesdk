package ui

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
	"github.com/karoloslykos/huesdk"
)

func entertainmentSnapshot(t *testing.T) snapshot {
	t.Helper()
	snap := snapshot{devices: []huesdk.Device{
		{ID: "d1", Metadata: huesdk.Metadata{Name: "Play left"}},
		{ID: "d2", Metadata: huesdk.Metadata{Name: "Play right"}},
		{ID: "d3", Metadata: huesdk.Metadata{Name: "Bridge"}},
	}}
	decode := func(js string, v any) {
		if err := json.Unmarshal([]byte(js), v); err != nil {
			t.Fatal(err)
		}
	}
	decode(`[
		{"id":"e1","owner":{"rid":"d1","rtype":"device"},"renderer":true},
		{"id":"e2","owner":{"rid":"d2","rtype":"device"},"renderer":true},
		{"id":"e3","owner":{"rid":"d3","rtype":"device"},"renderer":false,"proxy":true}
	]`, &snap.entertainments)
	decode(`[{"id":"cfg1","metadata":{"name":"TV"},"configuration_type":"screen","status":"inactive",
		"stream_proxy":{"mode":"auto"},"channels":[],
		"locations":{"service_locations":[{"service":{"rid":"e1","rtype":"entertainment"},"positions":[{"x":-0.5,"y":0.8,"z":0}]}]}}]`,
		&snap.entertainmentConfigs)
	return snap
}

func TestRenderers_OnlyPlaceableLights(t *testing.T) {
	rs := renderers(entertainmentSnapshot(t))
	if len(rs) != 2 || rs[0].name != "Play left" || rs[1].id != "e2" {
		t.Errorf("renderers = %+v", rs)
	}
}

func TestDefaultPositions(t *testing.T) {
	if p := defaultPositions(1); p[0].X != 0 {
		t.Errorf("one light = %+v, want centered", p)
	}
	p := defaultPositions(3)
	if p[0].X != -1 || p[1].X != 0 || p[2].X != 1 {
		t.Errorf("three lights = %+v, want -1, 0, 1", p)
	}
}

func TestLocationsFor_KeepsExistingPositions(t *testing.T) {
	existing := entertainmentSnapshot(t).entertainmentConfigs[0].Locations
	got := locationsFor([]string{"e1", "e2"}, existing)
	if len(got.ServiceLocations) != 2 {
		t.Fatalf("got %+v", got)
	}
	if p := got.ServiceLocations[0].Positions[0]; p.X != -0.5 || p.Y != 0.8 {
		t.Errorf("kept member lost its position: %+v", p)
	}
	if got.ServiceLocations[1].Service != (huesdk.ResourceRef{RID: "e2", RType: "entertainment"}) || got.ServiceLocations[1].Positions[0].X != 1 {
		t.Errorf("new member = %+v", got.ServiceLocations[1])
	}
	got.ServiceLocations[0].Positions[0].X = 9
	if existing.ServiceLocations[0].Positions[0].X != -0.5 {
		t.Error("locationsFor shares positions with the original")
	}
}

func TestEntertainmentCreate(t *testing.T) {
	client, fb := newFakeBridge(t, map[string]string{"POST /clip/v2/resource/entertainment_configuration": `[{"rid":"new"}]`})
	p := newEntertainmentCreatePage(client, renderers(entertainmentSnapshot(t)))
	typeString(p, "Music room")
	press(p, "enter", "right", "right", "enter") // type: music
	if cmd := press(p, "enter"); cmd != nil || !strings.Contains(p.message, "at least one light") {
		t.Fatal("creating with no lights should be refused")
	}
	press(p, "space", "down", "space")
	cmd := press(p, "enter")
	if cmd == nil {
		t.Fatal("create didn't send")
	}
	if msg := cmd().(entertainmentSavedMsg); msg.err != nil {
		t.Fatal(msg.err)
	}
	var body huesdk.EntertainmentConfigurationCreate
	if err := json.Unmarshal([]byte(fb.last(t).body), &body); err != nil {
		t.Fatal(err)
	}
	if body.Metadata.Name != "Music room" || body.ConfigurationType != "music" || len(body.Locations.ServiceLocations) != 2 {
		t.Errorf("create body = %s", fb.last(t).body)
	}
}

func TestEntertainmentDetail_TypeAndPosition(t *testing.T) {
	client, fb := newFakeBridge(t, map[string]string{"PUT /clip/v2/resource/entertainment_configuration/cfg1": `[{"rid":"cfg1"}]`})
	snap := entertainmentSnapshot(t)
	p := newEntertainmentDetailPage(client, snap, snap.entertainmentConfigs[0])

	cmd := press(p, "right")
	if msg := cmd().(entertainmentSavedMsg); msg.err != nil || msg.ctype != "monitor" {
		t.Fatalf("type change = %+v", msg)
	}
	if fb.last(t).body != `{"configuration_type":"monitor"}` {
		t.Errorf("type body = %s", fb.last(t).body)
	}
	p.busy = false

	press(p, "down", "enter") // edit Play left's position
	if p.mode != modePosition {
		t.Fatal("enter on a light didn't open its position")
	}
	press(p, "right", "right", "right", "right", "right", "right") // x -0.5 -> 0.1
	press(p, "down", "right", "right", "right")                    // y 0.8 -> 1.0 (clamped)
	cmd = press(p, "enter")
	msg := cmd().(entertainmentSavedMsg)
	if msg.err != nil || msg.locations == nil {
		t.Fatalf("position save = %+v", msg)
	}
	if pos := msg.locations.ServiceLocations[0].Positions[0]; pos.X != 0.1 || pos.Y != 1 {
		t.Errorf("saved position = %+v, want x 0.1 y 1", pos)
	}
	if snap.entertainmentConfigs[0].Locations.ServiceLocations[0].Positions[0].X != -0.5 {
		t.Error("editing a position wrote into the snapshot before saving")
	}
}

func TestEntertainmentDetail_EditMembers(t *testing.T) {
	snap := entertainmentSnapshot(t)
	p := newEntertainmentDetailPage(nil, snap, snap.entertainmentConfigs[0])
	press(p, "down", "down", "enter") // "Edit lights..."
	if p.mode != modeMembers || !p.picker.selected["e1"] {
		t.Fatal("member editor didn't open with current members selected")
	}
	press(p, "space") // deselect e1 -> none
	if cmd := press(p, "enter"); cmd != nil {
		t.Error("saving an area with no lights should be refused")
	}
	if !strings.Contains(ansi.Strip(p.View()), "needs at least one light") {
		t.Errorf("view = %s", p.View())
	}
}

func TestDashboard_EntertainmentSavedAndEvent(t *testing.T) {
	d := newDashboard(nil, "addr", entertainmentSnapshot(t), 110, 40)
	d.Update(entertainmentSavedMsg{id: "cfg1", name: "Living TV"})
	if d.snap.entertainmentConfigs[0].Metadata.Name != "Living TV" {
		t.Error("rename not applied")
	}
	if last := d.log.entries[len(d.log.entries)-1]; last.message != "renamed entertainment area TV to Living TV" {
		t.Errorf("log = %q", last.message)
	}
	mergeEntertainmentEvent(&d.snap, huesdk.ResourceEvent{ID: "cfg1", RType: "entertainment_configuration", Raw: []byte(`{"status":"active"}`)})
	if d.snap.entertainmentConfigs[0].Status != "active" {
		t.Error("status event not merged")
	}
}
