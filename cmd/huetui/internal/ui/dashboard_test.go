package ui

import (
	"errors"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/karoloslykos/huesdk"
)

// TestDashboardSidebarReachesLog guards against a bug that shipped
// twice: lipgloss.JoinHorizontal pads a shorter block with blank space
// but does not extend that block's own border to match the taller one,
// so without padding both boxes' *content* to the same row count first
// (see padToRows in dashboard.go), the sidebar's border closes early --
// visually, it stops "reaching" the log pane -- whenever the main pane
// happens to render short (e.g. the Bridge overview, as opposed to a
// full table). This checks it across both shapes.
func TestDashboardSidebarReachesLog(t *testing.T) {
	snap := snapshot{
		lights: []huesdk.Light{{ID: "l1", Metadata: lightMeta("Lamp"), On: huesdk.OnState{On: true}}},
		rooms:  []huesdk.Room{{ID: "r1", Metadata: huesdk.Metadata{Name: "Living Room"}}},
	}
	d := newDashboard(nil, "192.168.1.23", snap, 110, 38)

	for _, item := range []sidebarItem{sidebarBridge, sidebarLights} {
		d.sidebar.cursor = int(item)
		d.syncCategoryFromSidebar()

		out := d.View()
		found := false
		for _, line := range strings.Split(out, "\n") {
			// The sidebar+main row is the only place two boxes sit side
			// by side, so a line with exactly two "╰" corners is where
			// both bottom borders close -- which must be the same line.
			if strings.Count(line, "╰") == 2 {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("[%s] sidebar and main bottom borders don't close on the same line:\n%s", item.label(), out)
		}
	}
}

// TestDashboard_EventMsgUpdatesSnapshotLogsAndRedrawsStack guards the
// Phase B eventstream wiring end to end: an incoming eventMsg must merge
// into d.snap, produce a log entry, and reach stack[0] (categoryPage) so
// its own table redraws -- not just update data nothing re-renders.
func TestDashboard_EventMsgUpdatesSnapshotLogsAndRedrawsStack(t *testing.T) {
	snap := snapshot{lights: []huesdk.Light{{ID: "l1", Metadata: lightMeta("Lamp"), On: huesdk.OnState{On: false}}}}
	d := newDashboard(nil, "192.168.1.23", snap, 110, 38)
	d.sidebar.cursor = int(sidebarLights)
	d.syncCategoryFromSidebar()

	ev := huesdk.Event{Data: []huesdk.ResourceEvent{
		{ID: "l1", RType: "light", Raw: []byte(`{"on":{"on":true}}`)},
	}}
	d.Update(eventMsg{event: ev})

	if !d.snap.lights[0].On.On {
		t.Error("d.snap.lights[0].On.On = false, want true after the event merged in")
	}

	found := false
	for _, e := range d.log.entries {
		if e.source == "external" && e.message == "Lamp turned on externally" {
			found = true
		}
	}
	if !found {
		t.Errorf("d.log.entries = %+v, want a \"Lamp turned on externally\" entry", d.log.entries)
	}

	if !strings.Contains(d.View(), "● on") {
		t.Error("expected the Lights table to show Lamp as on after the event, but it didn't redraw")
	}
}

// TestDashboard_EventStreamErrMsgLogsReconnect guards the "no silent
// failure" requirement for a dropped eventstream connection: it must
// show up in the activity log, not just retry quietly.
func TestDashboard_EventStreamErrMsgLogsReconnect(t *testing.T) {
	d := newDashboard(nil, "192.168.1.23", snapshot{}, 110, 38)
	d.Update(eventStreamErrMsg{err: errors.New("eventstream closed by bridge")})

	if len(d.log.entries) != 1 || d.log.entries[0].source != "external" {
		t.Errorf("d.log.entries = %+v, want one external entry", d.log.entries)
	}
}

// TestMergeLightEvent_GivesChangedFieldsFreshPointers guards against a
// subtle aliasing bug: merging must never mutate an existing Dimming/
// Color/ColorTemperature pointee in place, since some other copy of the
// same Light (e.g. a pushed lightDetailPage's own field) could share that
// pointer and would otherwise change out from under it unexpectedly.
func TestMergeLightEvent_GivesChangedFieldsFreshPointers(t *testing.T) {
	originalDimming := &huesdk.Dimming{Brightness: 10}
	l := huesdk.Light{ID: "l1", Dimming: originalDimming}

	mergeLightEvent(&l, huesdk.LightEvent{Dimming: &huesdk.Dimming{Brightness: 90}})

	if l.Dimming == originalDimming {
		t.Error("mergeLightEvent reused the existing *Dimming pointer instead of replacing it")
	}
	if originalDimming.Brightness != 10 {
		t.Errorf("originalDimming.Brightness = %v, want unchanged at 10 (a shared copy got mutated)", originalDimming.Brightness)
	}
	if l.Dimming.Brightness != 90 {
		t.Errorf("l.Dimming.Brightness = %v, want 90", l.Dimming.Brightness)
	}
}

// TestSidebarFitsAtMinimumHeight guards minDashboardHeight against the
// sidebar outgrowing it: every entry must still be visible at the
// smallest size the dashboard agrees to draw at.
func TestSidebarFitsAtMinimumHeight(t *testing.T) {
	d := newDashboard(nil, "addr", snapshot{}, minDashboardWidth, minDashboardHeight)
	out := d.View()
	for i := sidebarItem(0); i < sidebarCount; i++ {
		if !strings.Contains(out, i.label()) {
			t.Errorf("sidebar entry %q not visible at %dx%d", i.label(), minDashboardWidth, minDashboardHeight)
		}
	}
}

func TestKeepLastLine(t *testing.T) {
	if got := keepLastLine("a\nb\nc\nhelp", 3); got != "a\nb\nhelp" {
		t.Errorf("keepLastLine = %q", got)
	}
	if got := keepLastLine("a\nhelp", 3); got != "a\nhelp" {
		t.Errorf("keepLastLine on short content = %q", got)
	}
}

// TestDetailPageHelpVisibleAtMinimumSize guards keepLastLine's purpose:
// a light detail page is taller than the main pane at the minimum
// terminal size, and its help line must still show.
func TestDetailPageHelpVisibleAtMinimumSize(t *testing.T) {
	light := colorLight(t)
	d := newDashboard(nil, "addr", snapshot{lights: []huesdk.Light{light}}, minDashboardWidth, minDashboardHeight)
	d.Update(pushMsg{page: newLightDetailPage(nil, light)})
	if !strings.Contains(d.View(), "esc back") {
		t.Errorf("help line cut off at %dx%d:\n%s", minDashboardWidth, minDashboardHeight, d.View())
	}
}

// TestSidebarLabelsFitOnOneLine guards sidebarOuterWidth: a label that
// wraps breaks the sidebar box's alignment with the main pane.
func TestSidebarLabelsFitOnOneLine(t *testing.T) {
	inner := sidebarOuterWidth - 6
	for i := sidebarItem(0); i < sidebarCount; i++ {
		if w := len([]rune("▸ " + i.icon() + " " + i.label())); w > inner {
			t.Errorf("sidebar entry %q is %d wide, sidebar fits %d", i.label(), w, inner)
		}
	}
}

// TestDashboard_PushedPagesGetGlobalKeys guards against the dashboard
// swallowing "r" (refresh) and "q" (quit) while a page is pushed: those
// must reach the page, which may be a text field being typed into.
func TestDashboard_PushedPagesGetGlobalKeys(t *testing.T) {
	d := newDashboard(nil, "addr", snapshot{}, 110, 40)
	p := newGroupCreatePage(nil, groupRoom, nil)
	d.Update(pushMsg{page: p})
	for _, r := range "Bedroom quiet" {
		d.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
	}
	if got := p.nameInput.Value(); got != "Bedroom quiet" {
		t.Errorf("typed name = %q, want \"Bedroom quiet\"", got)
	}
}

// TestDashboard_BridgeInfoFromSidebarCloses: "i" on the Bridge row opens
// bridge info while the sidebar has focus; esc must then close it rather
// than going to the sidebar.
func TestDashboard_BridgeInfoFromSidebarCloses(t *testing.T) {
	d := newDashboard(nil, "addr", snapshot{}, 110, 40)
	d.Update(pushMsg{page: &infoPage{title: "Bridge (info)"}})
	if d.focus != focusSidebar || len(d.stack) != 2 {
		t.Fatalf("setup: focus=%v stack=%d", d.focus, len(d.stack))
	}
	d.Update(d.Update(tea.KeyMsg{Type: tea.KeyEsc})())
	if len(d.stack) != 1 {
		t.Errorf("esc left %d pages on the stack, want 1", len(d.stack))
	}
}

// TestHelpLinesFitAtMinimumWidth keeps every category's help line short
// enough to show whole at the smallest width the dashboard draws at
// (truncateLines would cut it otherwise, losing keys off the end).
func TestHelpLinesFitAtMinimumWidth(t *testing.T) {
	inner := minDashboardWidth - sidebarOuterWidth - frameOverhead
	p := newCategoryPage(nil, snapshot{}, 110, 40)
	for k := tabKind(0); k < tabCount; k++ {
		p.active = k
		if w := len([]rune(p.helpLine())); w > inner {
			t.Errorf("%s help line is %d wide, main pane fits %d: %q", k.label(), w, inner, p.helpLine())
		}
	}
}

// TestDashboard_LongLinesDontBreakLayout: a line wider than the main
// pane must be cut, not wrapped -- wrapping makes the pane taller than
// the sidebar and misaligns the two boxes.
func TestDashboard_LongLinesDontBreakLayout(t *testing.T) {
	d := newDashboard(nil, "addr", snapshot{}, minDashboardWidth, minDashboardHeight)
	d.Update(pushMsg{page: &infoPage{title: "x", fields: [][2]string{{"Long", strings.Repeat("abcdefghij", 20)}}}})
	found := false
	for _, line := range strings.Split(d.View(), "\n") {
		if strings.Count(line, "╰") == 2 {
			found = true
		}
	}
	if !found {
		t.Errorf("a long line broke the sidebar/main alignment:\n%s", d.View())
	}
}

func TestBridgeOverviewFitsAtMinimumSize(t *testing.T) {
	d := newDashboard(nil, "addr", automationSnapshot(t), minDashboardWidth, minDashboardHeight)
	out := d.View()
	for _, want := range []string{"Scenes", "Entertainment", "Automations   3    (2 on)", "i  bridge info"} {
		if !strings.Contains(out, want) {
			t.Errorf("overview at minimum size is missing %q:\n%s", want, out)
		}
	}
}

// TestCategoryMessageVisible guards the room a category page leaves
// under its table for a status message: a full table used to push the
// message out of the pane, so "toggle failed" and the like never showed.
func TestCategoryMessageVisible(t *testing.T) {
	for _, h := range []int{minDashboardHeight, 40} {
		d := newDashboard(nil, "addr", snapshot{}, minDashboardWidth, h)
		d.sidebar.cursor = int(sidebarLights)
		d.syncCategoryFromSidebar()
		d.Update(lightToggledMsg{id: "x", err: errors.New("boom")})
		out := d.View()
		if !strings.Contains(out, "toggle failed: boom") || !strings.Contains(out, "space toggle") {
			t.Errorf("height %d: message or help missing:\n%s", h, out)
		}
	}
}
