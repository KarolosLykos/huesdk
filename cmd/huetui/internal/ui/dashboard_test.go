package ui

import (
	"strings"
	"testing"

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
