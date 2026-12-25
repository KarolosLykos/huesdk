package ui

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
	"github.com/karoloslykos/huesdk"
)

func systemSnapshot(t *testing.T) snapshot {
	t.Helper()
	snap := snapshot{devices: []huesdk.Device{
		{ID: "bridge-dev", Metadata: huesdk.Metadata{Name: "Hue Bridge"}, Services: []huesdk.ResourceRef{{RID: "b1", RType: "bridge"}, {RID: "zb", RType: "zigbee_connectivity"}}},
		{ID: "sensor-dev", Metadata: huesdk.Metadata{Name: "Hall sensor"}},
	}}
	decode := func(js string, v any) {
		if err := json.Unmarshal([]byte(js), v); err != nil {
			t.Fatal(err)
		}
	}
	decode(`[{"id":"geo","is_configured":true,"sun_today":{"sunset_time":"16:45:00","day_type":"normal_day"}}]`, &snap.geolocations)
	decode(`[{"id":"hk","status":"unpaired"}]`, &snap.homekits)
	decode(`[{"id":"mt","max_fabrics":5,"has_qr_code":true}]`, &snap.matters)
	decode(`[{"id":"fab1","status":"paired","fabric_data":{"label":"Google Home","vendor_id":24582}}]`, &snap.matterFabrics)
	decode(`[{"id":"zb","owner":{"rid":"bridge-dev","rtype":"device"},"status":"connected","channel":{"value":"channel_25"}},
		{"id":"other","owner":{"rid":"sensor-dev","rtype":"device"},"status":"connected"}]`, &snap.zigbeeConns)
	decode(`[{"id":"gf1","name":"Alex's phone"}]`, &snap.geofenceClients)
	decode(`[{"id":"sg1","metadata":{"name":"Hallway"},"children":[{"rid":"m1","rtype":"motion"}],"services":[]}]`, &snap.serviceGroups)
	decode(`[{"id":"m1","owner":{"rid":"sensor-dev","rtype":"device"},"enabled":true,"motion":{}}]`, &snap.motions)
	decode(`[{"id":"ll1","owner":{"rid":"sensor-dev","rtype":"device"},"enabled":true,"light":{}}]`, &snap.lightLevels)
	return snap
}

func TestBuildSystemRows(t *testing.T) {
	rows := buildSystemRows(systemSnapshot(t))
	got := make([]string, len(rows))
	for i, r := range rows {
		got[i] = r.kind.label() + "=" + strings.TrimSpace(r.name) + "|" + r.status
	}
	want := []string{
		"Location=Bridge location|set, sunset 16:45:00",
		"HomeKit=HomeKit|unpaired",
		"Matter=Matter|1 fabric of 5",
		"Matter fabric=↳ Google Home|paired",
		"Zigbee=Zigbee network|connected, channel 25",
		"Geofence client=Alex's phone|—",
		"Service group=Hallway|1 member",
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("rows =\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

func TestParseCoordinate(t *testing.T) {
	if v, err := parseCoordinate(" 52.37 ", 90); err != nil || v != 52.37 {
		t.Errorf("parseCoordinate(52.37) = %v, %v", v, err)
	}
	if _, err := parseCoordinate("91", 90); err == nil {
		t.Error("latitude 91 accepted")
	}
	if _, err := parseCoordinate("north", 90); err == nil {
		t.Error("non-number accepted")
	}
}

func TestGeolocationPage(t *testing.T) {
	client, fb := newFakeBridge(t, map[string]string{"PUT /clip/v2/resource/geolocation/geo": `[{"rid":"geo"}]`})
	p := newGeolocationPage(client, "geo")
	typeString(p, "52.37")
	if cmd := press(p, "enter"); cmd != nil || !strings.Contains(p.message, "longitude") {
		t.Errorf("missing longitude accepted (message %q)", p.message)
	}
	press(p, "down")
	typeString(p, "4.9")
	cmd := press(p, "enter")
	if cmd == nil {
		t.Fatalf("save didn't send: %q", p.message)
	}
	if msg := cmd().(systemSavedMsg); msg.err != nil {
		t.Fatal(msg.err)
	}
	if fb.last(t).body != `{"longitude":4.9,"latitude":52.37}` {
		t.Errorf("body = %s", fb.last(t).body)
	}
}

func TestGeofencePage(t *testing.T) {
	client, fb := newFakeBridge(t, map[string]string{
		"POST /clip/v2/resource/geofence_client":    `[{"rid":"new"}]`,
		"PUT /clip/v2/resource/geofence_client/gf1": `[{"rid":"gf1"}]`,
	})
	create := newGeofencePage(client, "", "")
	typeString(create, "Sam's phone")
	if msg := press(create, "enter")().(systemSavedMsg); msg.err != nil || msg.name != "Sam's phone" {
		t.Errorf("create = %+v", msg)
	}

	edit := newGeofencePage(client, "gf1", "Alex's phone")
	msg := press(edit, "a")().(systemSavedMsg)
	if msg.err != nil || msg.atHome == nil || *msg.atHome {
		t.Errorf("away = %+v", msg)
	}
	if fb.last(t).body != `{"is_at_home":false}` {
		t.Errorf("body = %s", fb.last(t).body)
	}
}

func TestServiceGroupPage_Edit(t *testing.T) {
	client, fb := newFakeBridge(t, map[string]string{"PUT /clip/v2/resource/service_group/sg1": `[{"rid":"sg1"}]`})
	snap := systemSnapshot(t)
	p := newServiceGroupPage(client, snap, &snap.serviceGroups[0])
	if !p.selected["m1"] || len(p.options) != 2 {
		t.Fatalf("options = %+v selected = %v", p.options, p.selected)
	}
	press(p, "down", "space")
	msg := press(p, "enter")().(systemSavedMsg)
	if msg.err != nil || len(msg.children) != 2 {
		t.Errorf("save = %+v", msg)
	}
	if !strings.Contains(fb.last(t).body, `{"rid":"ll1","rtype":"light_level"}`) {
		t.Errorf("body = %s", fb.last(t).body)
	}

	d := newDashboard(nil, "addr", snap, 110, 40)
	d.Update(msg)
	if len(d.snap.serviceGroups[0].Children) != 2 {
		t.Error("membership change not applied")
	}
	if last := d.log.entries[len(d.log.entries)-1]; last.message != "updated service group Hallway" {
		t.Errorf("log = %q", last.message)
	}
}

func TestSystemCategory_EnterAndDelete(t *testing.T) {
	p := newCategoryPage(nil, systemSnapshot(t), 110, 40)
	p.active = tabSystem
	for i, want := range map[int]string{0: "*ui.geolocationPage", 1: "*ui.infoPage", 5: "*ui.geofencePage", 6: "*ui.serviceGroupPage"} {
		p.system.SetCursor(i)
		got := typeName(p.openDetail()().(pushMsg).page)
		if got != want {
			t.Errorf("enter on row %d pushed %s, want %s", i, got, want)
		}
	}
	p.system.SetCursor(1) // HomeKit: not deletable
	if cmd := p.confirmDeleteSelected(); cmd != nil {
		t.Error("HomeKit offered a delete")
	}
	p.system.SetCursor(5)
	if pm := p.confirmDeleteSelected()().(pushMsg); !strings.Contains(ansi.Strip(pm.page.View()), `geofence client "Alex's phone"`) {
		t.Errorf("confirm = %q", pm.page.View())
	}
}
