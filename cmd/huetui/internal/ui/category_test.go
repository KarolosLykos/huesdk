package ui

import (
	"strings"
	"testing"

	"github.com/karoloslykos/huesdk"
)

func TestSidebarItemsMapToMatchingTabs(t *testing.T) {
	for item := sidebarRooms; item < sidebarCount; item++ {
		if got := item.toTabKind().label(); got != item.label() {
			t.Errorf("sidebar %q maps to tab %q", item.label(), got)
		}
	}
	if int(sidebarCount-sidebarRooms) != int(tabCount) {
		t.Errorf("sidebar has %d resource items, tabKind has %d", sidebarCount-sidebarRooms, tabCount)
	}
}

func TestDevicesTableRows(t *testing.T) {
	snap := snapshot{
		rooms: []huesdk.Room{{ID: "r1", Metadata: huesdk.Metadata{Name: "Kitchen"},
			Children: []huesdk.ResourceRef{{RID: "d1", RType: "device"}}}},
		devices: []huesdk.Device{
			{ID: "d1", Metadata: huesdk.Metadata{Name: "Lamp"},
				ProductData: huesdk.ProductData{ProductName: "Hue color lamp", ModelID: "LCA001", SoftwareVersion: "1.104.2"}},
			{ID: "d2", Metadata: huesdk.Metadata{Name: "Switch"},
				ProductData: huesdk.ProductData{ModelID: "RWL022"}},
		},
	}
	p := newCategoryPage(nil, snap, 110, 30)
	rows := p.devices.Rows()
	if len(rows) != 2 {
		t.Fatalf("len(rows) = %d, want 2", len(rows))
	}
	if rows[0][1] != "Hue color lamp" || rows[0][2] != "Kitchen" || rows[0][3] != "1.104.2" {
		t.Errorf("rows[0] = %q", rows[0])
	}
	if rows[1][1] != "RWL022" || rows[1][2] != "—" || rows[1][3] != "—" {
		t.Errorf("rows[1] = %q", rows[1])
	}

	p.active = tabDevices
	if !strings.Contains(p.View(), "Hue color lamp") {
		t.Error("Devices tab View() doesn't show the device table")
	}
}
