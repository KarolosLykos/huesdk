package ui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
	"github.com/karoloslykos/huesdk"
)

// unreachableReply is what a real bridge sent when a light it couldn't
// reach was toggled.
const unreachableReply = `RAW 207 {"errors":[{"description":"device (light) 0313c977 has communication issues, command (.on.on) may not have effect"}],"data":[{"rid":"l1","rtype":"light"}]}`

func TestToggleLightCmd_UnreachableIsAWarning(t *testing.T) {
	client, _ := newFakeBridge(t, map[string]string{"PUT /clip/v2/resource/light/l1": unreachableReply})
	msg := toggleLightCmd(client, "l1", true)().(lightToggledMsg)
	if msg.err != nil || !msg.unconfirmed {
		t.Fatalf("msg = %+v, want no error and unconfirmed", msg)
	}

	snap := snapshot{lights: []huesdk.Light{{ID: "l1", Metadata: lightMeta("Hue color spot 1")}}}
	d := newDashboard(nil, "addr", snap, 110, 40)
	d.sidebar.cursor = int(sidebarLights)
	d.syncCategoryFromSidebar()
	d.Update(msg)
	if last := d.log.entries[len(d.log.entries)-1]; last.message != "turned Hue color spot 1 on, but it didn't confirm -- it may be unreachable" {
		t.Errorf("log = %q", last.message)
	}
	if v := ansi.Strip(d.View()); !strings.Contains(v, "didn't confirm it -- it may be unreachable") {
		t.Errorf("category page doesn't show the warning:\n%s", v)
	}
}

func TestUpdateLightCmd_RealErrorsStillFail(t *testing.T) {
	client, _ := newFakeBridge(t, map[string]string{
		"PUT /clip/v2/resource/light/l1": `RAW 207 {"errors":[{"description":"invalid value for brightness"}],"data":[]}`,
	})
	dim := huesdk.Dimming{Brightness: 50}
	msg := updateLightCmd(client, "l1", huesdk.LightUpdate{Dimming: &dim})().(lightUpdatedMsg)
	if msg.err == nil || msg.unconfirmed {
		t.Errorf("msg = %+v, want a real error", msg)
	}
}

func TestLightDetail_ShowsUnconfirmed(t *testing.T) {
	p := newLightDetailPage(nil, colorLight(t))
	p.Update(lightUpdatedMsg{id: "l1", unconfirmed: true})
	if !strings.Contains(ansi.Strip(p.View()), "△ sent, but the light didn't confirm it") {
		t.Errorf("view =\n%s", ansi.Strip(p.View()))
	}
}

func reachSnapshot(t *testing.T) snapshot {
	t.Helper()
	snap := snapshot{
		devices: []huesdk.Device{{ID: "d1", Metadata: huesdk.Metadata{Name: "Spot device"}}, {ID: "d2", Metadata: huesdk.Metadata{Name: "Lamp device"}}},
		lights: []huesdk.Light{
			{ID: "l1", Owner: huesdk.ResourceRef{RID: "d1"}, Metadata: lightMeta("Hue color spot 1")},
			{ID: "l2", Owner: huesdk.ResourceRef{RID: "d2"}, Metadata: lightMeta("Lamp"), On: huesdk.OnState{On: true}},
		},
		rooms: []huesdk.Room{{ID: "r1", Metadata: huesdk.Metadata{Name: "Hall"},
			Children: []huesdk.ResourceRef{{RID: "d1", RType: "device"}, {RID: "d2", RType: "device"}}}},
		zigbeeConns: []huesdk.ZigbeeConnectivity{
			{ID: "z1", Owner: huesdk.ResourceRef{RID: "d1"}, Status: "connectivity_issue"},
			{ID: "z2", Owner: huesdk.ResourceRef{RID: "d2"}, Status: "connected"},
		},
	}
	return snap
}

func TestUnreachableDevices(t *testing.T) {
	got := unreachableDevices(reachSnapshot(t))
	if len(got) != 1 || !got["d1"] {
		t.Errorf("unreachableDevices = %v, want only d1", got)
	}
}

func TestUnreachableMarkedInTables(t *testing.T) {
	p := newCategoryPage(nil, reachSnapshot(t), 110, 40)
	rows := p.lights.Rows()
	if rows[0][2] != "△ unreachable" || rows[1][2] != "● on" {
		t.Errorf("light state cells = %q, %q", rows[0][2], rows[1][2])
	}
	if got := p.rooms.Rows()[0][3]; got != "2 (1△)" {
		t.Errorf("room light count = %q, want 2 (1△)", got)
	}

	p.active = tabRooms
	group := p.openDetail()().(pushMsg).page.(*groupDetailPage)
	if group.membersTbl.Rows()[0][1] != "△ unreachable" {
		t.Errorf("room detail member state = %q", group.membersTbl.Rows()[0][1])
	}
}

func TestLightDetail_ShowsUnreachable(t *testing.T) {
	p := newCategoryPage(nil, reachSnapshot(t), 110, 40)
	p.active = tabLights
	ld := p.openDetail()().(pushMsg).page.(*lightDetailPage)
	if !strings.Contains(ansi.Strip(ld.View()), "△ unreachable") {
		t.Errorf("light detail doesn't show it's unreachable:\n%s", ansi.Strip(ld.View()))
	}

	// When it comes back, a resync clears the warning.
	snap := reachSnapshot(t)
	snap.zigbeeConns[0].Status = "connected"
	ld.Update(snapshotLoadedMsg{snap: snap})
	if strings.Contains(ld.View(), "unreachable") {
		t.Error("warning still shown after the light came back")
	}
}

func TestZigbeeEvent_UpdatesAndLogs(t *testing.T) {
	d := newDashboard(nil, "addr", reachSnapshot(t), 110, 40)
	d.sidebar.cursor = int(sidebarLights)
	d.syncCategoryFromSidebar()

	d.Update(eventMsg{event: huesdk.Event{Data: []huesdk.ResourceEvent{
		{ID: "z1", RType: "zigbee_connectivity", Raw: []byte(`{"status":"connected"}`)},
	}}})
	if len(unreachableDevices(d.snap)) != 0 {
		t.Error("status event not merged")
	}
	if last := d.log.entries[len(d.log.entries)-1]; last.message != "Spot device is reachable again" {
		t.Errorf("log = %q", last.message)
	}
	if strings.Contains(d.View(), "unreachable") {
		t.Error("Lights table still marks the light unreachable after the event")
	}

	d.Update(eventMsg{event: huesdk.Event{Data: []huesdk.ResourceEvent{
		{ID: "z2", RType: "zigbee_connectivity", Raw: []byte(`{"status":"disconnected"}`)},
	}}})
	if last := d.log.entries[len(d.log.entries)-1]; last.message != "Lamp device became unreachable" {
		t.Errorf("log = %q", last.message)
	}
}
