package ui

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
	"github.com/karoloslykos/huesdk"
)

func securitySnapshot(t *testing.T) snapshot {
	t.Helper()
	snap := snapshot{
		devices: []huesdk.Device{{ID: "cam-dev1", Metadata: huesdk.Metadata{Name: "Front camera"}}, {ID: "cam-dev2", Metadata: huesdk.Metadata{Name: "Back camera"}}},
		rooms:   []huesdk.Room{{ID: "room1", Metadata: huesdk.Metadata{Name: "Garden"}}},
		zones:   []huesdk.Zone{{ID: "zone1", Metadata: huesdk.Metadata{Name: "Outside"}}},
	}
	decode := func(js string, v any) {
		if err := json.Unmarshal([]byte(js), v); err != nil {
			t.Fatal(err)
		}
	}
	decode(`[{"id":"area1","name":"Driveway","group":{"rid":"room1","rtype":"room"},"enabled":true,"health":"healthy",
		"participants":[{"resource":{"rid":"cand1","rtype":"motion_area_candidate"},"status":{"health":"healthy"}}],
		"services":[{"rid":"sec1","rtype":"security_area_motion"},{"rid":"conv1","rtype":"convenience_area_motion"}]}]`, &snap.motionAreas)
	decode(`[{"id":"cand1","owner":{"rid":"cam-dev1","rtype":"device"},"capabilities":[]},
		{"id":"cand2","owner":{"rid":"cam-dev2","rtype":"device"},"capabilities":[]}]`, &snap.motionCandidates)
	decode(`[{"id":"sec1","owner":{"rid":"area1","rtype":"motion_area_configuration"},"enabled":true,
		"motion":{"motion":true,"motion_valid":true},"sensitivity":{"sensitivity":2,"sensitivity_max":4}}]`, &snap.securityAreas)
	decode(`[{"id":"conv1","owner":{"rid":"area1","rtype":"motion_area_configuration"},"enabled":false,
		"motion":{"motion":false,"motion_valid":false}}]`, &snap.convenienceAreas)
	return snap
}

func TestBuildSecurityRows(t *testing.T) {
	snap := securitySnapshot(t)
	rows := buildSecurityRows(snap)
	if len(rows) != 3 || rows[0].area == nil || rows[1].service.kind != sensorSecurityArea || rows[2].service.kind != sensorConvenienceArea {
		t.Fatalf("rows = %+v", rows)
	}
	cells := securityTableRows(snap, rows)
	if cells[0][1] != "Area · Garden" || cells[1][2] != "motion detected" || cells[2][2] != "—" || cells[2][3] != "no" {
		t.Errorf("cells = %q", cells)
	}
	if rows[1].service.name != "Driveway" || !rows[1].service.adjustable() {
		t.Errorf("security service row = %+v", rows[1].service)
	}
}

func TestSecurityCategory_SpaceTogglesAreaOrService(t *testing.T) {
	client, fb := newFakeBridge(t, map[string]string{
		"PUT /clip/v2/resource/motion_area_configuration/area1": `[{"rid":"area1"}]`,
		"PUT /clip/v2/resource/convenience_area_motion/conv1":   `[{"rid":"conv1"}]`,
	})
	p := newCategoryPage(client, securitySnapshot(t), 110, 40)
	p.active = tabSecurity

	if msg := p.quickAction()().(motionAreaSavedMsg); msg.err != nil || *msg.update.Enabled {
		t.Errorf("area toggle = %+v", msg)
	}
	if fb.last(t).body != `{"enabled":false}` {
		t.Errorf("area body = %s", fb.last(t).body)
	}
	p.security.SetCursor(2)
	if msg := p.quickAction()().(sensorUpdatedMsg); msg.err != nil || !*msg.enabled {
		t.Errorf("service toggle = %+v", msg)
	}
}

func TestSecurityCategory_EnterOnServiceOpensSensitivity(t *testing.T) {
	p := newCategoryPage(nil, securitySnapshot(t), 110, 40)
	p.active = tabSecurity
	p.security.SetCursor(1)
	d, ok := p.openDetail()().(pushMsg).page.(*sensorDetailPage)
	if !ok || d.Title() != "Security › Driveway" {
		t.Fatalf("enter on the security service = %T", p.openDetail()().(pushMsg).page)
	}
	// It must rebuild from the area-motion rows, not the Sensors ones.
	snap := securitySnapshot(t)
	snap.securityAreas[0].Enabled = false
	d.Update(snapshotLoadedMsg{snap: snap})
	if d.row.enabled {
		t.Error("security detail page didn't follow the snapshot")
	}
}

func TestMotionAreaCreate(t *testing.T) {
	client, fb := newFakeBridge(t, map[string]string{"POST /clip/v2/resource/motion_area_configuration": `[{"rid":"new"}]`})
	p := newMotionAreaCreatePage(client, securitySnapshot(t))
	typeString(p, "Patio")
	press(p, "enter", "down", "enter") // zone: Outside
	if cmd := press(p, "enter"); cmd != nil {
		t.Error("creating with no cameras should be refused")
	}
	press(p, "down", "space")
	cmd := press(p, "enter")
	if cmd == nil {
		t.Fatal("create didn't send")
	}
	if msg := cmd().(motionAreaSavedMsg); msg.err != nil {
		t.Fatal(msg.err)
	}
	var body huesdk.MotionAreaConfigurationCreate
	if err := json.Unmarshal([]byte(fb.last(t).body), &body); err != nil {
		t.Fatal(err)
	}
	if body.Name != "Patio" || body.Group.RID != "zone1" || len(body.Participants) != 1 ||
		body.Participants[0].Resource.RID != "cand2" || body.Enabled == nil || !*body.Enabled {
		t.Errorf("create body = %s", fb.last(t).body)
	}
}

func TestMotionAreaDetail(t *testing.T) {
	client, fb := newFakeBridge(t, map[string]string{"PUT /clip/v2/resource/motion_area_configuration/area1": `[{"rid":"area1"}]`})
	snap := securitySnapshot(t)
	p := newMotionAreaDetailPage(client, snap, snap.motionAreas[0])
	if v := ansi.Strip(p.View()); !strings.Contains(v, "Front camera") || !strings.Contains(v, "< Garden >") {
		t.Errorf("view =\n%s", v)
	}

	msg := press(p, "right")().(motionAreaSavedMsg)
	if msg.err != nil || msg.update.Group.RID != "zone1" {
		t.Errorf("room change = %+v", msg)
	}
	p.busy = false

	press(p, "down", "enter")
	if !p.picking || !p.cameras.selected["cand1"] || p.cameras.selected["cand2"] {
		t.Fatalf("camera picker didn't preselect the current camera: %+v", p.cameras.selected)
	}
	press(p, "down", "space")
	if msg := press(p, "enter")().(motionAreaSavedMsg); msg.err != nil || len(msg.update.Participants) != 2 {
		t.Errorf("participants save = %+v", msg)
	}
	if !strings.Contains(fb.last(t).body, `"participants"`) {
		t.Errorf("participants not sent: %s", fb.last(t).body)
	}
}

func TestDashboard_MotionAreaSaved(t *testing.T) {
	d := newDashboard(nil, "addr", securitySnapshot(t), 110, 40)
	name := "Gate"
	d.Update(motionAreaSavedMsg{id: "area1", update: huesdk.MotionAreaConfigurationUpdate{Name: &name}})
	if d.snap.motionAreas[0].Name != "Gate" {
		t.Error("rename not applied")
	}
	if last := d.log.entries[len(d.log.entries)-1]; last.message != "renamed motion area Driveway to Gate" {
		t.Errorf("log = %q", last.message)
	}
	d.Update(sensorUpdatedMsg{kind: sensorSecurityArea, id: "sec1", enabled: new(bool)})
	if last := d.log.entries[len(d.log.entries)-1]; last.message != "disabled Gate (security)" {
		t.Errorf("log = %q", last.message)
	}
}
