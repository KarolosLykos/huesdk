package ui

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
	"github.com/karoloslykos/huesdk"
)

func scriptSnapshot(t *testing.T) snapshot {
	snap := automationSnapshot(t)
	max1 := 1
	snap.behaviorScripts = append(snap.behaviorScripts, huesdk.BehaviorScript{
		ID: "script-timer", Metadata: huesdk.BehaviorScriptMetadata{Name: "Timer", Category: "automation"},
		Description: "Turns lights off after a delay", MaxNumberInstances: &max1,
		ConfigurationSchema: json.RawMessage(`{"type":"object","properties":{"duration":{"type":"integer"}}}`),
	})
	snap.behaviorInstances = append(snap.behaviorInstances, huesdk.BehaviorInstance{ID: "b3", ScriptID: "script-timer"})
	return snap
}

func TestAutomationScripts_CountsUsage(t *testing.T) {
	scripts := automationScripts(scriptSnapshot(t))
	if len(scripts) != 2 || scripts[0].used != 1 || scripts[1].used != 1 || !scripts[1].full() || scripts[0].full() {
		t.Errorf("scripts = %+v", scripts)
	}
}

func TestAutomationCreatePage_BlocksFullScript(t *testing.T) {
	p := newAutomationCreatePage(nil, automationScripts(scriptSnapshot(t)))
	press(p, "down", "enter")
	if p.step != 0 || !strings.Contains(p.message, "maximum of 1") {
		t.Errorf("a script at its instance limit shouldn't be pickable (step=%d, message=%q)", p.step, p.message)
	}
	press(p, "up", "enter")
	if p.step != 1 || p.nameInput.Value() != "Wake up" {
		t.Errorf("picking Wake up: step=%d name=%q", p.step, p.nameInput.Value())
	}
	if cmd := press(p, "enter"); cmd == nil {
		t.Error("naming didn't hand off to the configuration editor")
	}
}

// TestConfigEditor_CreateThroughDashboard drives the editor the way a
// user would: through the dashboard, so global-key handling is in play
// (typing "r" and "q" into the JSON must reach the editor).
func TestConfigEditor_CreateThroughDashboard(t *testing.T) {
	client, fb := newFakeBridge(t, map[string]string{"POST /clip/v2/resource/behavior_instance": `[{"rid":"new"}]`})
	d := newDashboard(client, "addr", scriptSnapshot(t), 110, 40)
	p := newConfigEditorPage(client, "", "script-wake", "Morning", "Wake up", nil, nil)
	d.Update(pushMsg{page: p})

	// Replace "{}" with a real configuration.
	press(p, "ctrl+a")
	p.editor.SetValue("")
	for _, r := range `{"where": "bedroom", "quiet": true}` {
		d.Update(key(string(r)))
	}
	if !strings.Contains(p.editor.Value(), `"where": "bedroom"`) {
		t.Fatalf("typed config = %q", p.editor.Value())
	}

	cmd := d.Update(key("ctrl+s"))
	if cmd == nil {
		t.Fatalf("ctrl+s didn't save; message = %q", p.message)
	}
	msg := cmd().(automationSavedMsg)
	if msg.err != nil {
		t.Fatal(msg.err)
	}
	var body huesdk.BehaviorInstanceCreate
	if err := json.Unmarshal([]byte(fb.last(t).body), &body); err != nil {
		t.Fatal(err)
	}
	if body.ScriptID != "script-wake" || !body.Enabled || body.Metadata.Name != "Morning" ||
		string(body.Configuration) != `{"where":"bedroom","quiet":true}` {
		t.Errorf("create body = %s", fb.last(t).body)
	}
}

func TestConfigEditor_RejectsInvalidJSON(t *testing.T) {
	p := newConfigEditorPage(nil, "b1", "script-wake", "Weekday alarm", "Wake up", nil, json.RawMessage(`{"a":1}`))
	p.editor.SetValue(`{"a":`)
	if cmd := press(p, "ctrl+s"); cmd != nil || !strings.Contains(p.message, "not valid JSON") {
		t.Errorf("invalid JSON was saved (message %q)", p.message)
	}
}

func TestConfigEditor_SchemaToggle(t *testing.T) {
	snap := scriptSnapshot(t)
	p := newConfigEditorPage(nil, "b3", "script-timer", "Timer", "Timer", snap.behaviorScripts[1].ConfigurationSchema, nil)
	press(p, "tab")
	v := ansi.Strip(p.View())
	if !strings.Contains(v, `"duration"`) || !strings.Contains(v, "tab back to editing") {
		t.Errorf("schema view =\n%s", v)
	}
}

func TestOpenConfigEditor_PrefillsCurrentConfig(t *testing.T) {
	pm := openConfigEditor(nil, automationSnapshot(t), "b1")().(pushMsg)
	p := pm.page.(*configEditorPage)
	if !strings.Contains(p.editor.Value(), `"time": "07:00"`) || p.id != "b1" {
		t.Errorf("editor value = %q", p.editor.Value())
	}
}

func TestDashboard_AutomationSaved(t *testing.T) {
	d := newDashboard(nil, "addr", automationSnapshot(t), 110, 40)
	d.Update(automationSavedMsg{id: "b1", name: "Weekday alarm", config: json.RawMessage(`{"x":1}`)})
	if string(d.snap.behaviorInstances[0].Configuration) != `{"x":1}` {
		t.Error("edited configuration not applied")
	}
	if last := d.log.entries[len(d.log.entries)-1]; last.message != "updated the configuration of automation Weekday alarm" {
		t.Errorf("log = %q", last.message)
	}
}

func TestAutomationsNew_OffersBothKinds(t *testing.T) {
	d := newDashboard(nil, "addr", automationSnapshot(t), 110, 40)
	d.sidebar.cursor = int(sidebarAutomations)
	d.syncCategoryFromSidebar()
	d.focus = focusMain
	d.Update(d.Update(key("n"))())
	cp, ok := d.stack[len(d.stack)-1].(*choicePage)
	if !ok || len(cp.choices) != 2 {
		t.Fatalf("n pushed %T", d.stack[len(d.stack)-1])
	}
}
