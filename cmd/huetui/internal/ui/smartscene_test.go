package ui

import (
	"encoding/json"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/karoloslykos/huesdk"
)

// key builds the message for one key press, named as KeyPressMsg.String
// names it.
func key(s string) tea.KeyPressMsg {
	codes := map[string]rune{
		"enter": tea.KeyEnter, "esc": tea.KeyEscape, "tab": tea.KeyTab,
		"up": tea.KeyUp, "down": tea.KeyDown, "left": tea.KeyLeft, "right": tea.KeyRight,
	}
	if code, ok := codes[s]; ok {
		return tea.KeyPressMsg{Code: code}
	}
	if s == "space" {
		return tea.KeyPressMsg{Code: tea.KeySpace, Text: " "}
	}
	return tea.KeyPressMsg{Code: []rune(s)[0], Text: s}
}

func press(p page, keys ...string) tea.Cmd {
	var cmd tea.Cmd
	for _, k := range keys {
		_, cmd = p.Update(key(k))
	}
	return cmd
}

func TestValidateSchedule(t *testing.T) {
	slot := huesdk.SmartSceneTimeslot{StartTime: clockPoint(480)}
	tests := []struct {
		name     string
		schedule []huesdk.SmartSceneDayTimeslots
		wantErr  string
	}{
		{"empty", nil, "at least one set"},
		{"no days", []huesdk.SmartSceneDayTimeslots{{Timeslots: []huesdk.SmartSceneTimeslot{slot}}}, "no days"},
		{"no slots", []huesdk.SmartSceneDayTimeslots{{Recurrence: []string{"monday"}}}, "no start times"},
		{"overlap", []huesdk.SmartSceneDayTimeslots{
			{Recurrence: []string{"monday"}, Timeslots: []huesdk.SmartSceneTimeslot{slot}},
			{Recurrence: []string{"monday", "sunday"}, Timeslots: []huesdk.SmartSceneTimeslot{slot}},
		}, "Mon is in more than one set"},
		{"ok", []huesdk.SmartSceneDayTimeslots{{Recurrence: []string{"monday"}, Timeslots: []huesdk.SmartSceneTimeslot{slot}}}, ""},
	}
	for _, tt := range tests {
		err := validateSchedule(tt.schedule)
		if (err == nil) != (tt.wantErr == "") || (err != nil && !strings.Contains(err.Error(), tt.wantErr)) {
			t.Errorf("%s: err = %v, want %q", tt.name, err, tt.wantErr)
		}
	}
}

func TestCopySchedule_IsDeep(t *testing.T) {
	orig := automationSnapshot(t).smartScenes[0].WeekTimeslots
	cp := copySchedule(orig)
	cp[0].Recurrence[0] = "sunday"
	cp[0].Timeslots[0].StartTime.Time.Hour = 9
	if orig[0].Recurrence[0] != "monday" || orig[0].Timeslots[0].StartTime.Time.Hour != 7 {
		t.Error("copySchedule shares memory with the original")
	}
}

func editorFor(t *testing.T, client *huesdk.Client, id string) *scheduleEditorPage {
	snap := automationSnapshot(t)
	snap.scenes[0].Group = huesdk.ResourceRef{RID: "room1", RType: "room"}
	snap.scenes[1].Group = huesdk.ResourceRef{RID: "room1", RType: "room"}
	var schedule []huesdk.SmartSceneDayTimeslots
	if id != "" {
		schedule = snap.smartScenes[0].WeekTimeslots
	}
	return newScheduleEditorPage(client, id, "Natural light", huesdk.ResourceRef{RID: "room1", RType: "room"}, "Bedroom", snap.scenes, schedule)
}

func TestScheduleEditor_BuildAndCreate(t *testing.T) {
	client, fb := newFakeBridge(t, map[string]string{"POST /clip/v2/resource/smart_scene": `[{"rid":"new"}]`})
	p := editorFor(t, client, "")

	// A new schedule starts as one set of every day with no times.
	if cmd := press(p, "s"); cmd != nil || !strings.Contains(p.message, "no start times") {
		t.Fatalf("saving an empty set should fail validation, message = %q", p.message)
	}

	// Drop Sat/Sun from the set: day cursor to Saturday, toggle, then Sunday.
	press(p, "right", "right", "right", "right", "right", "space", "right", "space")
	// "+ add a start time" -> slot editor opens on a new 08:00 slot.
	press(p, "down", "enter")
	if p.editing == nil {
		t.Fatal("adding a start time didn't open the slot editor")
	}
	press(p, "right", "right", "down", "right", "enter") // 08:30, second scene
	ts := p.schedule[0].Timeslots[0]
	if timePointText(ts.StartTime) != "08:30" || ts.Target.RID != "sc2" {
		t.Errorf("slot = %s → %s, want 08:30 → sc2", timePointText(ts.StartTime), ts.Target.RID)
	}
	if got := daysText(p.schedule[0].Recurrence); got != "Mon-Fri" {
		t.Errorf("days = %s", got)
	}

	cmd := press(p, "s")
	if cmd == nil {
		t.Fatalf("save didn't send; message = %q", p.message)
	}
	msg := cmd().(smartSceneSavedMsg)
	if msg.err != nil {
		t.Fatal(msg.err)
	}
	var body huesdk.SmartSceneCreate
	if err := json.Unmarshal([]byte(fb.last(t).body), &body); err != nil {
		t.Fatal(err)
	}
	if body.Metadata.Name != "Natural light" || body.Group.RID != "room1" || len(body.WeekTimeslots) != 1 ||
		body.WeekTimeslots[0].Timeslots[0].StartTime.Time.Minute != 30 {
		t.Errorf("create body = %s", fb.last(t).body)
	}
}

func TestScheduleEditor_EditSunsetAndDelete(t *testing.T) {
	p := editorFor(t, nil, "ss1")
	// rows: days, 07:00, sunset, +add, +set
	press(p, "down", "enter", "space", "enter") // 07:00 -> sunset
	if p.schedule[0].Timeslots[0].StartTime.Kind != "sunset" {
		t.Error("space in the slot editor didn't switch to sunset")
	}
	press(p, "down", "d") // remove the original sunset slot
	if len(p.schedule[0].Timeslots) != 1 {
		t.Errorf("timeslots = %d, want 1 after delete", len(p.schedule[0].Timeslots))
	}
	press(p, "down", "down", "enter") // + add another set of days
	if len(p.schedule) != 2 {
		t.Fatalf("sets = %d, want 2", len(p.schedule))
	}
	if !strings.Contains(ansi.Strip(p.View()), "+ add another set of days") {
		t.Error("View() lost the add-set row")
	}
}

func TestScheduleEditor_EscInSlotCancels(t *testing.T) {
	p := editorFor(t, nil, "ss1")
	press(p, "down", "enter", "right", "right", "esc")
	if p.editing != nil || timePointText(p.schedule[0].Timeslots[0].StartTime) != "07:00" {
		t.Error("esc in the slot editor should discard the change")
	}
}

func TestSmartSceneCreatePage_HandsOffToEditor(t *testing.T) {
	snap := automationSnapshot(t)
	snap.scenes[0].Group = huesdk.ResourceRef{RID: "room1", RType: "room"}
	groups := smartSceneGroups(snap)
	if len(groups) != 1 || len(groups[0].scenes) != 1 {
		t.Fatalf("groups = %+v", groups)
	}
	p := newSmartSceneCreatePage(nil, groups)
	press(p, "enter")
	typeString(p, "Evening")
	if cmd := press(p, "enter"); cmd == nil {
		t.Error("naming didn't hand off to the editor")
	}
}

func TestDashboard_SmartSceneSaved(t *testing.T) {
	d := newDashboard(nil, "addr", automationSnapshot(t), 110, 40)
	schedule := []huesdk.SmartSceneDayTimeslots{{Recurrence: []string{"sunday"}}}
	d.Update(smartSceneSavedMsg{id: "ss1", name: "Natural light", schedule: schedule})
	if d.snap.smartScenes[0].WeekTimeslots[0].Recurrence[0] != "sunday" {
		t.Error("edited schedule not applied")
	}
	if cmd := d.Update(smartSceneSavedMsg{name: "New"}); cmd == nil {
		t.Error("a create should trigger a refetch")
	}
	if last := d.log.entries[len(d.log.entries)-1]; last.message != "created smart scene New" {
		t.Errorf("log = %q", last.message)
	}
}

func TestScrollWindow(t *testing.T) {
	tests := []struct{ n, focus, budget, start, end int }{
		{5, 0, 0, 0, 5},
		{5, 4, 10, 0, 5},
		{10, 0, 4, 0, 4},
		{10, 5, 4, 3, 7},
		{10, 9, 4, 6, 10},
	}
	for _, tt := range tests {
		if s, e := scrollWindow(tt.n, tt.focus, tt.budget); s != tt.start || e != tt.end {
			t.Errorf("scrollWindow(%d, %d, %d) = %d, %d, want %d, %d", tt.n, tt.focus, tt.budget, s, e, tt.start, tt.end)
		}
	}
}

// TestScheduleEditor_FocusedRowVisibleAtMinimumSize: the editor's list
// is taller than the pane at the minimum terminal size, so it scrolls --
// the focused row and the help line must both stay on screen.
func TestScheduleEditor_FocusedRowVisibleAtMinimumSize(t *testing.T) {
	d := newDashboard(nil, "addr", snapshot{}, minDashboardWidth, minDashboardHeight)
	p := editorFor(t, nil, "ss1")
	d.Update(pushMsg{page: p})
	press(p, "down", "down", "down", "down") // "+ add another set of days"
	out := ansi.Strip(d.View())
	for _, want := range []string{"▸ + add another set of days", "s save"} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q at minimum size:\n%s", want, out)
		}
	}
}
