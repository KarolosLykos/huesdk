package ui

import (
	"encoding/json"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/karoloslykos/huesdk"
)

// TestPaste_ReachesTheFieldBeingTypedIn guards every page with a text
// field: pasted text arrives as a tea.PasteMsg, not as key presses, so a
// page that doesn't expose its field through activeInput would silently
// ignore it.
func TestPaste_ReachesTheFieldBeingTypedIn(t *testing.T) {
	snap := snapshot{}
	pages := map[string]page{
		"scene rename":         &sceneDetailPage{renaming: true},
		"group create":         &groupCreatePage{},
		"scene create":         &sceneCreatePage{step: 1},
		"motion area create":   &motionAreaCreatePage{},
		"motion area rename":   &motionAreaDetailPage{renaming: true},
		"device rename":        &deviceDetailPage{renaming: true},
		"automation rename":    &automationDetailPage{renaming: true},
		"automation create":    &automationCreatePage{step: 1},
		"smart scene create":   &smartSceneCreatePage{step: 1},
		"location":             &geolocationPage{},
		"geofence rename":      &geofencePage{renaming: true},
		"service group name":   &serviceGroupPage{naming: true},
		"entertainment create": &entertainmentCreatePage{},
		"entertainment rename": &entertainmentDetailPage{mode: modeRename},
	}
	for name, p := range pages {
		t.Run(name, func(t *testing.T) {
			tp, ok := p.(typingPage)
			if !ok || tp.activeInput() == nil {
				t.Fatal("no active text field")
			}
			*tp.activeInput() = newNameInput("", "")
			tp.activeInput().Focus()

			d := newDashboard(nil, "192.168.1.23", snap, 118, 41)
			d.stack = append(d.stack, p)
			d.Update(tea.PasteMsg{Content: "enter"}) // also a key name; must stay text
			if got := tp.activeInput().Value(); got != "enter" {
				t.Errorf("field = %q after pasting, want %q", got, "enter")
			}
		})
	}
}

func TestPaste_IgnoredOutsideTextFields(t *testing.T) {
	d := newDashboard(nil, "192.168.1.23", snapshot{}, 118, 41)
	if cmd := d.Update(tea.PasteMsg{Content: "q"}); cmd != nil {
		t.Error("pasting on the dashboard ran a command, as if q had been pressed")
	}
	d.stack = append(d.stack, &sceneDetailPage{})
	if cmd := d.Update(tea.PasteMsg{Content: "d"}); cmd != nil {
		t.Error("pasting on a page with no text field ran a command")
	}
}

func TestPaste_LoginAddress(t *testing.T) {
	next, _ := New().Update(bridgeNotFoundMsg{})
	next, _ = next.Update(tea.PasteMsg{Content: "192.168.1.10"})
	if got := next.(Model).addrInput.Value(); got != "192.168.1.10" {
		t.Errorf("address = %q after pasting", got)
	}
}

func TestConfigEditor_PasteAndStartsAtTheTop(t *testing.T) {
	config := json.RawMessage(`{"first":1,"list":[1,2,3,4,5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20]}`)
	p := newConfigEditorPage(huesdk.New("127.0.0.1:1"), "a1", "", "Timer", "timer", nil, config)
	p.Update(tea.WindowSizeMsg{Width: 90, Height: 24})
	if !strings.Contains(p.View(), `"first"`) {
		t.Errorf("editor doesn't open at the top:\n%s", p.View())
	}
	p.Update(tea.PasteMsg{Content: "pasted"})
	if !strings.HasPrefix(p.editor.Value(), "pasted{") {
		t.Errorf("editor = %.30q after pasting", p.editor.Value())
	}
}
