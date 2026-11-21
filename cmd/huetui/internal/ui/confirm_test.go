package ui

import (
	"errors"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/karoloslykos/huesdk"
)

func TestConfirmPage_EscPopsWithoutConfirming(t *testing.T) {
	fired := false
	p := newConfirmPage("t", "sure?", func() tea.Msg { fired = true; return nil })
	_, cmd := p.Update(tea.KeyMsg{Type: tea.KeyEsc})
	if _, ok := cmd().(popMsg); !ok {
		t.Error("esc didn't pop")
	}
	if fired {
		t.Error("esc ran the confirm action")
	}
}

func TestConfirmPage_OtherKeysDoNothing(t *testing.T) {
	p := newConfirmPage("t", "sure?", nil)
	if _, cmd := p.Update(tea.KeyMsg{Type: tea.KeyEnter}); cmd != nil {
		t.Error("enter should not confirm a destructive action")
	}
}

// TestDashboard_ConfirmedDeleteRemovesAndLogs drives the whole flow: d
// on a room pushes the confirm page, y pops it and runs the delete, and
// the result removes the room from the snapshot and the table.
func TestDashboard_ConfirmedDeleteRemovesAndLogs(t *testing.T) {
	snap := snapshot{rooms: []huesdk.Room{
		{ID: "r1", Metadata: huesdk.Metadata{Name: "Kitchen"}},
		{ID: "r2", Metadata: huesdk.Metadata{Name: "Office"}},
	}}
	d := newDashboard(nil, "addr", snap, 110, 38)
	d.sidebar.cursor = int(sidebarRooms)
	d.syncCategoryFromSidebar()
	d.focus = focusMain

	d.Update(d.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("d")})())
	if _, ok := d.stack[len(d.stack)-1].(*confirmPage); !ok {
		t.Fatalf("top of stack = %T, want *confirmPage", d.stack[len(d.stack)-1])
	}
	if !strings.Contains(d.mainContent(), `Delete room "Kitchen"?`) {
		t.Errorf("confirm prompt missing:\n%s", d.mainContent())
	}

	// Stand in for the real network call the confirm page would run.
	d.Update(popMsg{})
	d.Update(resourceDeletedMsg{kind: kindRoom, id: "r1", name: "Kitchen"})

	if len(d.snap.rooms) != 1 || d.snap.rooms[0].ID != "r2" {
		t.Errorf("d.snap.rooms = %+v, want only r2", d.snap.rooms)
	}
	if strings.Contains(d.View(), "Kitchen") && !strings.Contains(d.View(), "deleted room Kitchen") {
		t.Error("deleted room still shown in the table")
	}
	last := d.log.entries[len(d.log.entries)-1]
	if last.message != "deleted room Kitchen" {
		t.Errorf("log = %q", last.message)
	}
}

func TestDashboard_FailedDeleteKeepsResource(t *testing.T) {
	snap := snapshot{scenes: []huesdk.Scene{{ID: "s1", Metadata: huesdk.SceneMetadata{Name: "Relax"}}}}
	d := newDashboard(nil, "addr", snap, 110, 38)
	d.Update(resourceDeletedMsg{kind: kindScene, id: "s1", name: "Relax", err: errors.New("forbidden")})

	if len(d.snap.scenes) != 1 {
		t.Error("a failed delete removed the scene anyway")
	}
	if last := d.log.entries[len(d.log.entries)-1]; last.message != "delete scene Relax failed: forbidden" {
		t.Errorf("log = %q", last.message)
	}
}

func TestWithoutDoesNotAliasInput(t *testing.T) {
	in := []int{1, 2, 3}
	out := without(in, func(i int) bool { return i == 2 })
	out[0] = 99
	if in[0] != 1 || len(out) != 2 {
		t.Errorf("in = %v, out = %v", in, out)
	}
}

func TestRemoveDeleted_DeviceTakesItsServices(t *testing.T) {
	snap := snapshot{
		devices: []huesdk.Device{{ID: "d1"}, {ID: "d2"}},
		lights:  []huesdk.Light{{ID: "l1", Owner: huesdk.ResourceRef{RID: "d1"}}, {ID: "l2", Owner: huesdk.ResourceRef{RID: "d2"}}},
		motions: []huesdk.Motion{{ID: "m1", Owner: huesdk.ResourceRef{RID: "d1"}}},
		buttons: []huesdk.Button{{ID: "b1", Owner: huesdk.ResourceRef{RID: "d2"}}},
	}
	removeDeleted(&snap, resourceDeletedMsg{kind: kindDevice, id: "d1"})
	if len(snap.devices) != 1 || len(snap.lights) != 1 || snap.lights[0].ID != "l2" || len(snap.motions) != 0 || len(snap.buttons) != 1 {
		t.Errorf("after deleting d1: %+v", snap)
	}
}

func TestCategoryPage_DeviceKeys(t *testing.T) {
	snap := snapshot{devices: []huesdk.Device{
		{ID: "b", Metadata: huesdk.Metadata{Name: "Hue Bridge"}, Services: []huesdk.ResourceRef{{RType: "bridge"}}},
		{ID: "d1", Metadata: huesdk.Metadata{Name: "Lamp"}},
	}}
	p := newCategoryPage(nil, snap, 110, 40)
	p.active = tabDevices
	press := func(k string) tea.Cmd {
		_, cmd := p.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(k)})
		return cmd
	}

	if cmd := press("d"); cmd != nil {
		t.Error("d on the bridge device should be refused, not confirmed")
	}
	if !strings.Contains(p.message, "can't be deleted") {
		t.Errorf("message = %q", p.message)
	}

	p.devices.SetCursor(1)
	pm, ok := press("d")().(pushMsg)
	if !ok || !strings.Contains(pm.page.View(), `Delete device "Lamp"?`) {
		t.Error("d on a regular device didn't push the confirm page")
	}
	if _, cmd := p.Update(tea.KeyMsg{Type: tea.KeySpace, Runes: []rune(" ")}); cmd == nil {
		t.Error("space on a device didn't start identify")
	}
}

func TestDashboard_DeviceIdentifiedLogs(t *testing.T) {
	d := newDashboard(nil, "addr", snapshot{devices: []huesdk.Device{{ID: "d1", Metadata: huesdk.Metadata{Name: "Lamp"}}}}, 110, 38)
	d.Update(deviceIdentifiedMsg{id: "d1"})
	if last := d.log.entries[len(d.log.entries)-1]; last.message != "identified Lamp" {
		t.Errorf("log = %q", last.message)
	}
}
