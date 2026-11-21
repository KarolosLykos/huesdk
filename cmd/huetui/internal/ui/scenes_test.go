package ui

import (
	"encoding/json"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/karoloslykos/huesdk"
)

func decodeLights(t *testing.T, js string) []huesdk.Light {
	t.Helper()
	var lights []huesdk.Light
	if err := json.Unmarshal([]byte(js), &lights); err != nil {
		t.Fatal(err)
	}
	return lights
}

func TestCaptureSceneActions(t *testing.T) {
	lights := decodeLights(t, `[
		{"id":"ct","on":{"on":true},"dimming":{"brightness":40},
		 "color_temperature":{"mirek":300,"mirek_valid":true},"color":{"xy":{"x":0.1,"y":0.2}}},
		{"id":"xy","on":{"on":true},"dimming":{"brightness":80},
		 "color_temperature":{"mirek":null,"mirek_valid":false},"color":{"xy":{"x":0.3,"y":0.4}}},
		{"id":"plug","on":{"on":false}}
	]`)
	actions := captureSceneActions(lights)
	if len(actions) != 3 {
		t.Fatalf("len(actions) = %d, want 3", len(actions))
	}

	ct := actions[0]
	if ct.Target != (huesdk.ResourceRef{RID: "ct", RType: "light"}) {
		t.Errorf("target = %+v", ct.Target)
	}
	if ct.Action.ColorTemperature == nil || ct.Action.ColorTemperature.Mirek != 300 || ct.Action.Color != nil {
		t.Errorf("a light in color-temperature mode captured %+v", ct.Action)
	}
	if ct.Action.Dimming.Brightness != 40 || !ct.Action.On.On {
		t.Errorf("on/dimming = %+v / %+v", ct.Action.On, ct.Action.Dimming)
	}

	xy := actions[1]
	if xy.Action.Color == nil || xy.Action.Color.XY.X != 0.3 || xy.Action.ColorTemperature != nil {
		t.Errorf("a light in color mode captured %+v", xy.Action)
	}

	plug := actions[2]
	if plug.Action.On.On || plug.Action.Dimming != nil || plug.Action.Color != nil || plug.Action.ColorTemperature != nil {
		t.Errorf("an on/off-only light captured %+v", plug.Action)
	}

	if ct.Action.Dimming == lights[0].Dimming {
		t.Error("captured Dimming aliases the light's own pointer")
	}
}

func TestApplySceneUpdate(t *testing.T) {
	original := []huesdk.Scene{{ID: "s1", Metadata: huesdk.SceneMetadata{Name: "Old"}}}
	snap := snapshot{scenes: original}

	applySceneUpdate(&snap, sceneUpdatedMsg{id: "s1", name: "New"})
	if snap.scenes[0].Metadata.Name != "New" {
		t.Errorf("name = %q, want New", snap.scenes[0].Metadata.Name)
	}
	if original[0].Metadata.Name != "Old" {
		t.Error("applySceneUpdate mutated the old scenes slice in place")
	}

	actions := []huesdk.SceneAction{{Target: huesdk.ResourceRef{RID: "l1"}}}
	applySceneUpdate(&snap, sceneUpdatedMsg{id: "s1", actions: actions})
	if len(snap.scenes[0].Actions) != 1 || snap.scenes[0].Metadata.Name != "New" {
		t.Errorf("after recapture: %+v", snap.scenes[0])
	}

	applySceneUpdate(&snap, sceneUpdatedMsg{id: "s1", name: "Bad", err: errTest})
	if snap.scenes[0].Metadata.Name != "New" {
		t.Error("a failed update was applied")
	}
}

func TestSceneDetailPage_Rename(t *testing.T) {
	p := newSceneDetailPage(nil, huesdk.Scene{ID: "s1", Metadata: huesdk.SceneMetadata{Name: "Relax"}}, nil, nil)
	p.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("r")})
	if !p.renaming || p.nameInput.Value() != "Relax" {
		t.Fatalf("r didn't start renaming with the current name (renaming=%v, value=%q)", p.renaming, p.nameInput.Value())
	}
	typeString(p, " 2")
	_, cmd := p.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if cmd == nil || !p.busy {
		t.Fatal("enter didn't submit the rename")
	}

	p.Update(sceneUpdatedMsg{id: "s1", name: "Relax 2"})
	if p.Title() != "Scenes › Relax 2" || p.busy {
		t.Errorf("Title() = %q, busy = %v", p.Title(), p.busy)
	}
}

func TestSceneDetailPage_RenameUnchangedIsNoop(t *testing.T) {
	p := newSceneDetailPage(nil, huesdk.Scene{ID: "s1", Metadata: huesdk.SceneMetadata{Name: "Relax"}}, nil, nil)
	p.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("r")})
	if _, cmd := p.Update(tea.KeyMsg{Type: tea.KeyEnter}); cmd != nil {
		t.Error("saving an unchanged name still sent a request")
	}
}

func TestSceneDetailPage_RecaptureUpdatesTargets(t *testing.T) {
	members := []huesdk.Light{{ID: "l1", Metadata: lightMeta("Lamp")}, {ID: "l2", Metadata: lightMeta("New strip")}}
	scene := huesdk.Scene{ID: "s1", Actions: []huesdk.SceneAction{{Target: huesdk.ResourceRef{RID: "l1"}}}}
	p := newSceneDetailPage(nil, scene, members, members)

	_, cmd := p.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("c")})
	if cmd == nil {
		t.Fatal("c didn't start a recapture")
	}
	p.Update(sceneUpdatedMsg{id: "s1", actions: captureSceneActions(members)})
	if !strings.Contains(p.View(), "New strip") || !strings.Contains(p.View(), "Targets (2)") {
		t.Errorf("targets not refreshed after recapture:\n%s", p.View())
	}
}

func TestSceneDetailPage_RecaptureWithoutMembers(t *testing.T) {
	p := newSceneDetailPage(nil, huesdk.Scene{ID: "s1"}, nil, nil)
	if _, cmd := p.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("c")}); cmd != nil {
		t.Error("recapture with an empty group sent a request")
	}
	if !strings.Contains(p.message, "no lights") {
		t.Errorf("message = %q", p.message)
	}
}

func TestSceneGroupChoices_SkipsEmptyGroups(t *testing.T) {
	snap := snapshot{
		rooms: []huesdk.Room{{ID: "r1", Metadata: huesdk.Metadata{Name: "Kitchen"}}, {ID: "r2", Metadata: huesdk.Metadata{Name: "Empty"}}},
		zones: []huesdk.Zone{{ID: "z1", Metadata: huesdk.Metadata{Name: "Downstairs"}}},
	}
	lamp := []huesdk.Light{{ID: "l1"}}
	got := sceneGroupChoices(snap, map[string][]huesdk.Light{"r1": lamp}, map[string][]huesdk.Light{"z1": lamp})
	if len(got) != 2 || got[0].ref.RType != "room" || got[1].ref != (huesdk.ResourceRef{RID: "z1", RType: "zone"}) {
		t.Errorf("choices = %+v", got)
	}
}

func TestSceneCreatePage_Flow(t *testing.T) {
	choices := []sceneGroupChoice{
		{ref: huesdk.ResourceRef{RID: "r1", RType: "room"}, label: "Kitchen", members: []huesdk.Light{{ID: "l1"}}},
		{ref: huesdk.ResourceRef{RID: "z1", RType: "zone"}, label: "Downstairs", members: []huesdk.Light{{ID: "l1"}, {ID: "l2"}}},
	}
	p := newSceneCreatePage(nil, choices)
	p.Update(tea.KeyMsg{Type: tea.KeyDown})
	p.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if p.step != 1 || !strings.Contains(p.View(), "Downstairs") {
		t.Fatalf("didn't move to naming for the chosen group:\n%s", p.View())
	}
	if _, cmd := p.Update(tea.KeyMsg{Type: tea.KeyEnter}); cmd != nil {
		t.Error("an empty name still submitted")
	}
	typeString(p, "Movie")
	if _, cmd := p.Update(tea.KeyMsg{Type: tea.KeyEnter}); cmd == nil || !p.saving {
		t.Error("enter with a name didn't submit")
	}
	if _, cmd := p.Update(sceneCreatedMsg{name: "Movie"}); cmd == nil {
		t.Error("a successful create didn't pop back")
	}
}

func TestDashboard_SceneUpdateLogsWithOldName(t *testing.T) {
	d := newDashboard(nil, "addr", snapshot{scenes: []huesdk.Scene{{ID: "s1", Metadata: huesdk.SceneMetadata{Name: "Relax"}}}}, 110, 38)
	d.Update(sceneUpdatedMsg{id: "s1", name: "Chill"})
	if last := d.log.entries[len(d.log.entries)-1]; last.message != "renamed scene Relax to Chill" {
		t.Errorf("log = %q", last.message)
	}
	if d.snap.scenes[0].Metadata.Name != "Chill" {
		t.Error("rename not applied to d.snap")
	}
}
