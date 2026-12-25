package ui

import (
	"testing"

	"github.com/karoloslykos/huesdk"
)

func typeString(p page, s string) {
	for _, r := range s {
		p.Update(key(string(r)))
	}
}

func TestGroupCreatePage_ChildrenDedupesByDevice(t *testing.T) {
	lights := []huesdk.Light{
		{ID: "l1", Owner: huesdk.ResourceRef{RID: "dev1"}, Metadata: lightMeta("Strip A")},
		{ID: "l2", Owner: huesdk.ResourceRef{RID: "dev1"}, Metadata: lightMeta("Strip B")},
		{ID: "l3", Owner: huesdk.ResourceRef{RID: "dev2"}, Metadata: lightMeta("Lamp")},
	}
	p := newGroupCreatePage(nil, groupZone, lights)
	typeString(p, "Upstairs")
	p.Update(key("enter"))
	for range lights {
		p.Update(key("space"))
		p.Update(key("down"))
	}

	got := p.children()
	if len(got) != 2 || got[0].RID != "dev1" || got[1].RID != "dev2" || got[0].RType != "device" {
		t.Errorf("children() = %+v, want dev1 and dev2 once each", got)
	}
	if p.Title() != "Zones › New zone" {
		t.Errorf("Title() = %q", p.Title())
	}
}

func TestGroupCreatePage_SubmitNeedsSelection(t *testing.T) {
	p := newGroupCreatePage(nil, groupRoom, []huesdk.Light{{ID: "l1", Owner: huesdk.ResourceRef{RID: "d"}}})
	typeString(p, "Den")
	p.Update(key("enter"))
	if _, cmd := p.Update(key("enter")); cmd != nil || p.saving {
		t.Error("submitting with nothing selected should not start a create")
	}
}

func TestCategoryPage_NewZoneOffersEveryLight(t *testing.T) {
	snap := snapshot{
		lights: []huesdk.Light{
			{ID: "l1", Owner: huesdk.ResourceRef{RID: "d1"}},
			{ID: "l2", Owner: huesdk.ResourceRef{RID: "d2"}},
		},
		rooms: []huesdk.Room{{ID: "r1", Children: []huesdk.ResourceRef{{RID: "d1", RType: "device"}}}},
	}
	p := newCategoryPage(nil, snap, 110, 40)

	for _, tc := range []struct {
		tab  tabKind
		want int
	}{{tabRooms, 1}, {tabZones, 2}} {
		p.active = tc.tab
		_, cmd := p.Update(key("n"))
		gp := cmd().(pushMsg).page.(*groupCreatePage)
		if len(gp.candidates) != tc.want {
			t.Errorf("%s: %d candidates, want %d", tc.tab.label(), len(gp.candidates), tc.want)
		}
	}
}

func TestDashboard_GroupCreatedRefetchesOnSuccessOnly(t *testing.T) {
	d := newDashboard(nil, "addr", snapshot{}, 110, 38)
	if cmd := d.Update(groupCreatedMsg{kind: groupZone, name: "Upstairs", err: errTest}); cmd != nil {
		t.Error("a failed create should not trigger a refetch")
	}
	if cmd := d.Update(groupCreatedMsg{kind: groupZone, name: "Upstairs"}); cmd == nil {
		t.Error("a successful create should trigger a refetch")
	}
	if last := d.log.entries[len(d.log.entries)-1]; last.message != "created zone Upstairs" {
		t.Errorf("log = %q", last.message)
	}
}
