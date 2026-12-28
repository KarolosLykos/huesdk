package ui

import (
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/karoloslykos/huesdk"
)

func TestOwnChanges_EchoIsNotLoggedAsExternal(t *testing.T) {
	light := func(id string) huesdk.Light {
		return huesdk.Light{ID: id, Metadata: lightMeta(id), Owner: huesdk.ResourceRef{RID: "dev-" + id, RType: "device"}}
	}
	snap := snapshot{
		lights: []huesdk.Light{light("l1"), light("l2"), light("l3")},
		rooms: []huesdk.Room{{
			ID:       "r1",
			Children: []huesdk.ResourceRef{{RID: "dev-l1", RType: "device"}},
			Services: []huesdk.ResourceRef{{RID: "gl-room", RType: "grouped_light"}},
		}},
		zones: []huesdk.Zone{{
			ID:       "z1",
			Children: []huesdk.ResourceRef{{RID: "l2", RType: "light"}},
			Services: []huesdk.ResourceRef{{RID: "gl-zone", RType: "grouped_light"}},
		}},
		scenes: []huesdk.Scene{{ID: "s1", Actions: []huesdk.SceneAction{{
			Target: huesdk.ResourceRef{RID: "l1", RType: "light"},
			Action: huesdk.SceneActionState{
				On:               &huesdk.OnState{On: true},
				Dimming:          &huesdk.Dimming{Brightness: 40},
				ColorTemperature: &huesdk.LightColorTemperatureUpdate{Mirek: 366},
			},
		}}}},
	}
	toggle := func(c *huesdk.Client) tea.Cmd { return toggleLightCmd(c, "l1", true) }
	dim := func(c *huesdk.Client) tea.Cmd {
		return updateLightCmd(c, "l1", huesdk.LightUpdate{Dimming: &huesdk.Dimming{Brightness: 40}})
	}
	color := func(c *huesdk.Client) tea.Cmd {
		return updateLightCmd(c, "l1", huesdk.LightUpdate{Color: &huesdk.LightColorUpdate{XY: huesdk.XY{X: .7, Y: .3}}})
	}
	recall := func(c *huesdk.Client) tea.Cmd { return recallSceneCmd(c, "s1") }

	cases := []struct {
		name  string
		cmd   func(*huesdk.Client) tea.Cmd
		light string
		delta string
		want  int // external entries
	}{
		{"own toggle", toggle, "l1", `{"on":{"on":true}}`, 0},
		{"opposite state is someone else's", toggle, "l1", `{"on":{"on":false}}`, 1},
		{"another light", toggle, "l3", `{"on":{"on":true}}`, 1},
		{"another field in the same event", toggle, "l1", `{"on":{"on":true},"dimming":{"brightness":80}}`, 1},
		{"own brightness, rounded", dim, "l1", `{"dimming":{"brightness":40.32}}`, 0},
		{"different brightness", dim, "l1", `{"dimming":{"brightness":80}}`, 1},
		{"own color, moved into the gamut", color, "l1", `{"color":{"xy":{"x":0.68,"y":0.31}},"color_temperature":{"mirek":null,"mirek_valid":false}}`, 0},
		{"own room toggle", func(c *huesdk.Client) tea.Cmd { return toggleGroupCmd(c, "gl-room", true) }, "l1", `{"on":{"on":true}}`, 0},
		{"own zone toggle", func(c *huesdk.Client) tea.Cmd { return toggleGroupCmd(c, "gl-zone", true) }, "l2", `{"on":{"on":true}}`, 0},
		{"light outside the toggled room", func(c *huesdk.Client) tea.Cmd { return toggleGroupCmd(c, "gl-room", true) }, "l3", `{"on":{"on":true}}`, 1},
		{"own scene", recall, "l1", `{"on":{"on":true},"dimming":{"brightness":40},"color_temperature":{"mirek":366}}`, 0},
		{"light outside the scene", recall, "l3", `{"on":{"on":true}}`, 1},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			client, _ := newFakeBridge(t, map[string]string{})
			c.cmd(client)()
			ev := huesdk.Event{Data: []huesdk.ResourceEvent{{ID: c.light, RType: "light", Raw: []byte(c.delta)}}}
			if got := logEntriesForEvent(client, snap, ev); len(got) != c.want {
				t.Errorf("external entries = %+v, want %d", got, c.want)
			}
		})
	}
}

func TestOwnChanges_Expire(t *testing.T) {
	var o ownChangeLog
	on := huesdk.OnState{On: true}
	o.record(nil, "light", "l1", huesdk.LightUpdate{On: &on})
	o.changes[0].at = time.Now().Add(-ownChangeWindow - time.Second)
	if got := o.strip(nil, snapshot{}, "l1", huesdk.LightEvent{On: &on}); got.On == nil {
		t.Error("a change made long after huetui's own was taken for its echo")
	}
	if len(o.changes) != 0 {
		t.Errorf("%d expired changes kept", len(o.changes))
	}
}
