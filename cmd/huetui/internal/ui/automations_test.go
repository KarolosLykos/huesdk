package ui

import (
	"encoding/json"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
	"github.com/karoloslykos/huesdk"
)

func automationSnapshot(t *testing.T) snapshot {
	t.Helper()
	snap := snapshot{
		rooms:  []huesdk.Room{{ID: "room1", Metadata: huesdk.Metadata{Name: "Bedroom"}}},
		scenes: []huesdk.Scene{{ID: "sc1", Metadata: huesdk.SceneMetadata{Name: "Energize"}}, {ID: "sc2", Metadata: huesdk.SceneMetadata{Name: "Relax"}}},
	}
	decode := func(js string, v any) {
		if err := json.Unmarshal([]byte(js), v); err != nil {
			t.Fatal(err)
		}
	}
	decode(`[{"id":"script-wake","metadata":{"name":"Wake up","category":"automation"}}]`, &snap.behaviorScripts)
	decode(`[
		{"id":"b1","script_id":"script-wake","enabled":true,"status":"running","configuration":{"when":{"time":"07:00"}},"metadata":{"name":"Weekday alarm"}},
		{"id":"b2","script_id":"script-unknown","enabled":false,"status":"disabled","configuration":{},"last_error":"bad config"}
	]`, &snap.behaviorInstances)
	decode(`[{"id":"ss1","metadata":{"name":"Natural light"},"group":{"rid":"room1","rtype":"room"},"state":"active",
		"week_timeslots":[{"recurrence":["monday","tuesday","wednesday","thursday","friday"],"timeslots":[
			{"start_time":{"kind":"time","time":{"hour":7,"minute":0}},"target":{"rid":"sc1","rtype":"scene"}},
			{"start_time":{"kind":"sunset"},"target":{"rid":"sc2","rtype":"scene"}}]}]}]`, &snap.smartScenes)
	return snap
}

func TestBuildAutomationRows(t *testing.T) {
	rows := buildAutomationRows(automationSnapshot(t))
	want := []automationRow{
		{automationBehavior, "b1", "Weekday alarm", "Wake up", "running", true},
		{automationBehavior, "b2", "(unnamed)", "—", "disabled", false},
		{automationSmartScene, "ss1", "Natural light", "Bedroom", "active", true},
	}
	if len(rows) != len(want) {
		t.Fatalf("len(rows) = %d", len(rows))
	}
	for i, w := range want {
		if rows[i] != w {
			t.Errorf("rows[%d] = %+v, want %+v", i, rows[i], w)
		}
	}
}

func TestDaysText(t *testing.T) {
	tests := []struct {
		days []string
		want string
	}{
		{[]string{"monday", "tuesday", "wednesday", "thursday", "friday"}, "Mon-Fri"},
		{weekdayOrder, "Every day"},
		{[]string{"saturday", "sunday"}, "Sat, Sun"},
		{[]string{"monday", "wednesday", "thursday", "friday", "sunday"}, "Mon, Wed-Fri, Sun"},
		{nil, "No days"},
	}
	for _, tt := range tests {
		if got := daysText(tt.days); got != tt.want {
			t.Errorf("daysText(%v) = %q, want %q", tt.days, got, tt.want)
		}
	}
}

func TestAutomationFields(t *testing.T) {
	snap := automationSnapshot(t)
	rows := buildAutomationRows(snap)
	smart := automationFields(snap, rows[2])
	if got := smart[len(smart)-1]; got != [2]string{"Schedule", "Mon-Fri: 07:00 Energize, sunset Relax"} {
		t.Errorf("schedule field = %v", got)
	}
	behavior := automationFields(snap, rows[1])
	joined := ""
	for _, f := range behavior {
		joined += f[0] + "=" + f[1] + ";"
	}
	if !strings.Contains(joined, "Last error=bad config") || !strings.Contains(joined, "Config={}") {
		t.Errorf("behavior fields = %s", joined)
	}
}

func TestToggleAutomationCmd(t *testing.T) {
	client, fb := newFakeBridge(t, map[string]string{
		"PUT /clip/v2/resource/smart_scene/ss1":      `[{"rid":"ss1"}]`,
		"PUT /clip/v2/resource/behavior_instance/b2": `[{"rid":"b2"}]`,
	})
	if msg := toggleAutomationCmd(client, automationSmartScene, "ss1", false)().(automationUpdatedMsg); msg.err != nil {
		t.Fatal(msg.err)
	}
	if req := fb.last(t); req.body != `{"recall":{"action":"deactivate"}}` {
		t.Errorf("smart scene body = %s", req.body)
	}
	if msg := toggleAutomationCmd(client, automationBehavior, "b2", true)().(automationUpdatedMsg); msg.err != nil {
		t.Fatal(msg.err)
	}
	if req := fb.last(t); req.body != `{"enabled":true}` {
		t.Errorf("behavior body = %s", req.body)
	}
}

func TestApplyAutomationUpdate(t *testing.T) {
	snap := automationSnapshot(t)
	old := snap.behaviorInstances
	on := true
	applyAutomationUpdate(&snap, automationUpdatedMsg{kind: automationBehavior, id: "b2", on: &on})
	if !snap.behaviorInstances[1].Enabled || snap.behaviorInstances[1].Status != "" {
		t.Errorf("after enable: %+v", snap.behaviorInstances[1])
	}
	if old[1].Enabled {
		t.Error("applyAutomationUpdate wrote into the old slice")
	}
	applyAutomationUpdate(&snap, automationUpdatedMsg{kind: automationSmartScene, id: "ss1", name: "Daylight"})
	if snap.smartScenes[0].Metadata.Name != "Daylight" || snap.smartScenes[0].State != "active" {
		t.Errorf("after rename: %+v", snap.smartScenes[0])
	}
}

func TestMergeAutomationEvent(t *testing.T) {
	snap := automationSnapshot(t)
	mergeAutomationEvent(&snap, huesdk.ResourceEvent{ID: "b1", RType: "behavior_instance", Raw: []byte(`{"status":"errored","last_error":"boom"}`)})
	mergeAutomationEvent(&snap, huesdk.ResourceEvent{ID: "ss1", RType: "smart_scene", Raw: []byte(`{"state":"inactive"}`)})
	if b := snap.behaviorInstances[0]; b.Status != "errored" || b.LastError != "boom" || !b.Enabled {
		t.Errorf("behavior after event: %+v", b)
	}
	if snap.smartScenes[0].State != "inactive" {
		t.Error("smart scene state not merged")
	}
}

func TestAutomationsCategory_KeysAndDelete(t *testing.T) {
	d := newDashboard(nil, "addr", automationSnapshot(t), 110, 40)
	d.sidebar.cursor = int(sidebarAutomations)
	d.syncCategoryFromSidebar()
	d.focus = focusMain
	cat := d.stack[0].(*categoryPage)

	cat.automations.SetCursor(2)
	pm := d.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("d")})().(pushMsg)
	if !strings.Contains(pm.page.View(), `Delete smart scene "Natural light"?`) {
		t.Errorf("confirm prompt = %q", pm.page.View())
	}
	d.Update(resourceDeletedMsg{kind: kindSmartScene, id: "ss1", name: "Natural light"})
	if len(d.snap.smartScenes) != 0 || len(cat.autoRows) != 2 {
		t.Error("deleted smart scene still present")
	}

	d.Update(automationUpdatedMsg{kind: automationBehavior, id: "b1", on: new(bool)})
	if last := d.log.entries[len(d.log.entries)-1]; last.message != "disabled automation Weekday alarm" {
		t.Errorf("log = %q", last.message)
	}
}

func TestAutomationDetailPage(t *testing.T) {
	snap := automationSnapshot(t)
	p := newAutomationDetailPage(nil, snap, buildAutomationRows(snap)[2])
	v := ansi.Strip(p.View())
	if !strings.Contains(v, "Mon-Fri: 07:00 Energize") || !strings.Contains(v, "space start/stop") {
		t.Errorf("View() =\n%s", v)
	}
	p.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("r")})
	typeString(p, "!")
	if _, cmd := p.Update(tea.KeyMsg{Type: tea.KeyEnter}); cmd == nil {
		t.Error("rename didn't submit")
	}
}
