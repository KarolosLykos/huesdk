package ui

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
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
	} else if _, ok := pm.page.(*motionDetailPage); !ok {
		t.Errorf("enter on motion pushed %T, want *motionDetailPage", pm.page)
	}

	p.sensors.SetCursor(1) // temperature row
	if pm := p.openDetail()().(pushMsg); pm.page.(*infoPage) == nil {
		t.Error("enter on temperature should open the info view")
	}
}

func TestMotionDetailPage_AdjustClampsToRange(t *testing.T) {
	snap := sensorSnapshot(t)
	p := newMotionDetailPage(nil, snap.motions[0], "Hallway sensor")

	for range 5 {
		p.Update(tea.KeyMsg{Type: tea.KeyRight})
	}
	if got := p.motion.Sensitivity.Sensitivity; got != 4 {
		t.Errorf("sensitivity after 5× right = %d, want clamped to 4", got)
	}
	if cmd := p.adjust(true); cmd != nil {
		t.Error("adjust past the max still issued a request")
	}
	if !strings.Contains(p.View(), "4/4") {
		t.Errorf("View() missing sensitivity bar:\n%s", p.View())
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
