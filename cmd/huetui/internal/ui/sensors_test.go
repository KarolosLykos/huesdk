package ui

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
	"github.com/karoloslykos/huesdk"
)

var errTest = errors.New("boom")

// sensorSnapshot builds sensors by decoding JSON, since huesdk's sensor
// report fields are anonymous struct pointers that are awkward to write
// as Go literals.
func sensorSnapshot(t *testing.T) snapshot {
	t.Helper()
	snap := snapshot{devices: []huesdk.Device{
		{ID: "dev-motion", Metadata: huesdk.Metadata{Name: "Hallway sensor"}},
		{ID: "dev-switch", Metadata: huesdk.Metadata{Name: "Dimmer"}},
	}}
	decode := func(js string, v any) {
		if err := json.Unmarshal([]byte(js), v); err != nil {
			t.Fatal(err)
		}
	}
	decode(`[{"id":"m1","owner":{"rid":"dev-motion","rtype":"device"},"enabled":true,
		"motion":{"motion_report":{"changed":"2026-11-21T10:00:00Z","motion":true}},
		"sensitivity":{"sensitivity":2,"sensitivity_max":4}}]`, &snap.motions)
	decode(`[{"id":"t1","owner":{"rid":"dev-motion","rtype":"device"},"enabled":false,
		"temperature":{"temperature_report":{"changed":"x","temperature":21.46}}}]`, &snap.temperatures)
	decode(`[{"id":"ll1","owner":{"rid":"dev-motion","rtype":"device"},"enabled":true,
		"light":{"light_level_report":{"changed":"x","light_level":20001}}}]`, &snap.lightLevels)
	decode(`[{"id":"c1","owner":{"rid":"dev-gone","rtype":"device"},"enabled":true,
		"contact_report":{"changed":"x","state":"no_contact"}}]`, &snap.contacts)
	decode(`[{"id":"b1","owner":{"rid":"dev-switch","rtype":"device"},"metadata":{"control_id":1},
		"button":{"button_report":{"updated":"x","event":"short_release"}}}]`, &snap.buttons)
	decode(`[{"id":"tp1","owner":{"rid":"dev-motion","rtype":"device"},"tamper_reports":[
		{"changed":"2026-11-01T00:00:00Z","source":"battery_door","state":"tampered"},
		{"changed":"2026-11-02T00:00:00Z","source":"battery_door","state":"not_tampered"}]}]`, &snap.tampers)
	return snap
}

func TestBuildSensorRows(t *testing.T) {
	rows := buildSensorRows(sensorSnapshot(t))
	want := []struct {
		kind    sensorKind
		name    string
		reading string
		enabled string
	}{
		{sensorMotion, "Hallway sensor", "motion detected", "yes"},
		{sensorTemperature, "Hallway sensor", "21.5°C", "no"},
		{sensorLightLevel, "Hallway sensor", "100 lux", "yes"},
		{sensorContact, "dev-gone", "open", "yes"},
		{sensorButton, "Dimmer · 1", "short release", "—"},
		{sensorTamper, "Hallway sensor", "not tampered", "—"},
	}
	if len(rows) != len(want) {
		t.Fatalf("len(rows) = %d, want %d", len(rows), len(want))
	}
	for i, w := range want {
		r := rows[i]
		if r.kind != w.kind || r.name != w.name || r.reading != w.reading || enabledCell(r) != w.enabled {
			t.Errorf("rows[%d] = {%s %q %q %q}, want {%s %q %q %q}", i,
				r.kind.label(), r.name, r.reading, enabledCell(r), w.kind.label(), w.name, w.reading, w.enabled)
		}
	}
}

func TestBuildSensorRows_NilReports(t *testing.T) {
	snap := snapshot{motions: []huesdk.Motion{{ID: "m1"}}, buttons: []huesdk.Button{{ID: "b1"}}, tampers: []huesdk.Tamper{{ID: "t1"}}}
	for _, r := range buildSensorRows(snap) {
		if r.reading != "—" {
			t.Errorf("%s reading = %q, want — before any report", r.kind.label(), r.reading)
		}
	}
}

func TestFormatLux(t *testing.T) {
	tests := map[int]string{1: "1.0 lux", 10001: "10 lux", 30001: "1000 lux"}
	for level, want := range tests {
		if got := formatLux(level); got != want {
			t.Errorf("formatLux(%d) = %q, want %q", level, got, want)
		}
	}
}

func TestApplySensorUpdate(t *testing.T) {
	snap := sensorSnapshot(t)
	original := snap.motions[0].Sensitivity
	off, level := false, 4

	applySensorUpdate(&snap, sensorUpdatedMsg{kind: sensorMotion, id: "m1", enabled: &off})
	applySensorUpdate(&snap, sensorUpdatedMsg{kind: sensorMotion, id: "m1", sensitivity: &level})
	applySensorUpdate(&snap, sensorUpdatedMsg{kind: sensorTemperature, id: "t1", enabled: &off, err: errTest})

	if snap.motions[0].Enabled {
		t.Error("motion still enabled after a successful disable")
	}
	if snap.motions[0].Sensitivity.Sensitivity != 4 {
		t.Errorf("sensitivity = %d, want 4", snap.motions[0].Sensitivity.Sensitivity)
	}
	if original.Sensitivity != 2 {
		t.Error("applySensorUpdate mutated the original Sensitivity pointee instead of replacing it")
	}
	if snap.temperatures[0].Enabled {
		t.Error("a failed update was applied anyway")
	}
}

func TestMergeSensorEvent(t *testing.T) {
	snap := sensorSnapshot(t)
	mergeSensorEvent(&snap, huesdk.ResourceEvent{ID: "m1", RType: "motion",
		Raw: []byte(`{"enabled":false,"motion":{"motion_report":{"changed":"later","motion":false}}}`)})
	mergeSensorEvent(&snap, huesdk.ResourceEvent{ID: "t1", RType: "temperature",
		Raw: []byte(`{"temperature":{"temperature_report":{"changed":"later","temperature":19}}}`)})
	mergeSensorEvent(&snap, huesdk.ResourceEvent{ID: "b1", RType: "button",
		Raw: []byte(`{"button":{"button_report":{"updated":"later","event":"long_press"}}}`)})

	m := snap.motions[0]
	if m.Enabled || m.Motion.Report.Motion || m.Sensitivity == nil {
		t.Errorf("motion after merge = enabled %v, motion %v, sensitivity %v", m.Enabled, m.Motion.Report.Motion, m.Sensitivity)
	}
	if snap.temperatures[0].Temperature.Report.Temperature != 19 {
		t.Error("temperature report not merged")
	}
	if snap.temperatures[0].Enabled {
		t.Error("a delta without \"enabled\" changed Enabled")
	}
	if snap.buttons[0].Button.Report.Event != "long_press" {
		t.Error("button report not merged")
	}
}

func TestCategoryPage_SensorQuickActionSkipsReadOnlyKinds(t *testing.T) {
	p := newCategoryPage(nil, sensorSnapshot(t), 110, 40)
	p.active = tabSensors

	if cmd := p.quickAction(); cmd == nil {
		t.Error("space on a motion row returned no command")
	}
	p.sensors.SetCursor(4) // button row
	if cmd := p.quickAction(); cmd != nil {
		t.Error("space on a button row returned a command; buttons have no Enabled flag")
	}
}

func TestCategoryPage_EnterOnMotionOpensDetail(t *testing.T) {
	p := newCategoryPage(nil, sensorSnapshot(t), 110, 40)
	p.active = tabSensors

	msg := p.openDetail()()
	if pm, ok := msg.(pushMsg); !ok {
		t.Fatalf("enter on motion = %T, want pushMsg", msg)
	} else if _, ok := pm.page.(*sensorDetailPage); !ok {
		t.Errorf("enter on motion pushed %T, want *sensorDetailPage", pm.page)
	}

	p.sensors.SetCursor(1) // temperature row
	if pm := p.openDetail()().(pushMsg); pm.page.(*infoPage) == nil {
		t.Error("enter on temperature should open the info view")
	}
}

func TestSensorDetailPage_AdjustClampsToRange(t *testing.T) {
	p := newSensorDetailPage(nil, buildSensorRows(sensorSnapshot(t))[0])

	for range 5 {
		p.Update(tea.KeyMsg{Type: tea.KeyRight})
	}
	if got := p.row.sensitivity.Sensitivity; got != 4 {
		t.Errorf("sensitivity after 5× right = %d, want clamped to 4", got)
	}
	if cmd := p.adjust(true); cmd != nil {
		t.Error("adjust past the max still issued a request")
	}
	if !strings.Contains(ansi.Strip(p.View()), "4/4") {
		t.Errorf("View() missing sensitivity bar:\n%s", p.View())
	}
}

func TestSensorDetailPage_FollowsSnapshot(t *testing.T) {
	snap := sensorSnapshot(t)
	p := newSensorDetailPage(nil, buildSensorRows(snap)[0])
	snap.motions[0].Enabled = false
	p.Update(snapshotLoadedMsg{snap: snap})
	if p.row.enabled {
		t.Error("detail page didn't pick up the new snapshot")
	}
}

func TestExtraSensorKinds(t *testing.T) {
	snap := sensorSnapshot(t)
	snap.rooms = []huesdk.Room{{ID: "room1", Metadata: huesdk.Metadata{Name: "Hall"}}}
	decode := func(js string, v any) {
		if err := json.Unmarshal([]byte(js), v); err != nil {
			t.Fatal(err)
		}
	}
	decode(`[{"id":"cam1","owner":{"rid":"dev-motion","rtype":"device"},"enabled":true,
		"motion":{"motion_report":{"changed":"x","motion":false}},"sensitivity":{"sensitivity":1,"sensitivity_max":3}}]`, &snap.cameraMotions)
	decode(`[{"id":"gm1","owner":{"rid":"room1","rtype":"room"},"enabled":true,
		"motion":{"motion":true,"motion_valid":true}}]`, &snap.groupedMotions)
	decode(`[{"id":"gl1","owner":{"rid":"room1","rtype":"room"},"enabled":false,
		"light":{"light_level":10001,"light_level_valid":true}}]`, &snap.groupedLightLevels)
	decode(`[{"id":"bell1","owner":{"rid":"dev-switch","rtype":"device"},"metadata":{"control_id":1},
		"button":{"button_report":{"updated":"x","event":"short_release"}}}]`, &snap.bellButtons)
	decode(`[{"id":"dial1","owner":{"rid":"dev-switch","rtype":"device"},
		"relative_rotary":{"rotary_report":{"updated":"x","action":"start","rotation":{"direction":"counter_clock_wise","steps":3,"duration":400}}}}]`, &snap.relativeRotaries)

	rows := buildSensorRows(snap)[6:]
	want := []struct {
		kind              sensorKind
		name, reading, en string
		adjustable        bool
	}{
		{sensorCameraMotion, "Hallway sensor", "no motion", "yes", true},
		{sensorGroupedMotion, "Hall", "motion detected", "yes", false},
		{sensorGroupedLightLevel, "Hall", "10 lux", "no", false},
		{sensorBellButton, "Dimmer", "short release", "—", false},
		{sensorRotary, "Dimmer", "↺ 3 steps", "—", false},
	}
	if len(rows) != len(want) {
		t.Fatalf("got %d extra rows, want %d", len(rows), len(want))
	}
	for i, w := range want {
		r := rows[i]
		if r.kind != w.kind || r.name != w.name || r.reading != w.reading || enabledCell(r) != w.en || r.adjustable() != w.adjustable {
			t.Errorf("row %d = {%s %q %q %q %v}, want %+v", i, r.kind.label(), r.name, r.reading, enabledCell(r), r.adjustable(), w)
		}
	}

	off := false
	applySensorUpdate(&snap, sensorUpdatedMsg{kind: sensorGroupedMotion, id: "gm1", enabled: &off})
	level := 3
	applySensorUpdate(&snap, sensorUpdatedMsg{kind: sensorCameraMotion, id: "cam1", sensitivity: &level})
	if snap.groupedMotions[0].Enabled || snap.cameraMotions[0].Sensitivity.Sensitivity != 3 {
		t.Error("updates to the extra kinds weren't applied")
	}
}

func TestFetchExtras_ToleratesMissingTypes(t *testing.T) {
	client, _ := newFakeBridge(t, map[string]string{
		"GET /clip/v2/resource/grouped_motion": `[{"id":"gm1","enabled":true}]`,
	})
	var snap snapshot
	fetchExtras(context.Background(), client, &snap)

	if len(snap.groupedMotions) != 1 {
		t.Errorf("groupedMotions = %+v, want the one the bridge returned", snap.groupedMotions)
	}
	if _, ok := snap.unavailable["camera_motion"]; !ok {
		t.Error("a 404 for camera_motion wasn't recorded as unavailable")
	}
	if _, ok := snap.unavailable["grouped_motion"]; ok {
		t.Error("grouped_motion marked unavailable despite succeeding")
	}
}

func TestSetSensitivityCmd_SendsToTheRightEndpoint(t *testing.T) {
	client, fb := newFakeBridge(t, map[string]string{
		"PUT /clip/v2/resource/camera_motion/cam1": `[{"rid":"cam1","rtype":"camera_motion"}]`,
	})
	msg := setSensitivityCmd(client, sensorCameraMotion, "cam1", 2)().(sensorUpdatedMsg)
	if msg.err != nil {
		t.Fatal(msg.err)
	}
	if req := fb.last(t); req.body != `{"sensitivity":{"sensitivity":2}}` {
		t.Errorf("body = %s", req.body)
	}
}

func TestDashboard_SensorUpdatedAppliesAndLogs(t *testing.T) {
	d := newDashboard(nil, "addr", sensorSnapshot(t), 110, 38)
	off := false
	d.Update(sensorUpdatedMsg{kind: sensorMotion, id: "m1", enabled: &off})

	if d.snap.motions[0].Enabled {
		t.Error("dashboard didn't apply the sensor update to d.snap")
	}
	last := d.log.entries[len(d.log.entries)-1]
	if last.message != "disabled Hallway sensor (motion)" {
		t.Errorf("log = %q", last.message)
	}
}

func TestSensors_UnavailableNoteKeepsHelpVisible(t *testing.T) {
	snap := sensorSnapshot(t)
	snap.unavailable = map[string]error{"camera_motion": errTest}
	d := newDashboard(nil, "addr", snap, minDashboardWidth, minDashboardHeight)
	d.sidebar.cursor = int(sidebarSensors)
	d.syncCategoryFromSidebar()

	out := ansi.Strip(d.View())
	for _, want := range []string{"couldn't load from this bridge: camera motion", "space enable/disable"} {
		if !strings.Contains(out, want) {
			t.Errorf("view at minimum size is missing %q", want)
		}
	}
}
