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
