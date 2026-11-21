package ui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
	"github.com/karoloslykos/huesdk"
)

// unreachableReply is what a real bridge sent when a light it couldn't
// reach was toggled.
const unreachableReply = `RAW 207 {"errors":[{"description":"device (light) 0313c977 has communication issues, command (.on.on) may not have effect"}],"data":[{"rid":"l1","rtype":"light"}]}`

func TestToggleLightCmd_UnreachableIsAWarning(t *testing.T) {
	client, _ := newFakeBridge(t, map[string]string{"PUT /clip/v2/resource/light/l1": unreachableReply})
	msg := toggleLightCmd(client, "l1", true)().(lightToggledMsg)
	if msg.err != nil || !msg.unconfirmed {
		t.Fatalf("msg = %+v, want no error and unconfirmed", msg)
	}

	snap := snapshot{lights: []huesdk.Light{{ID: "l1", Metadata: lightMeta("Hue color spot 1")}}}
	d := newDashboard(nil, "addr", snap, 110, 40)
	d.sidebar.cursor = int(sidebarLights)
	d.syncCategoryFromSidebar()
	d.Update(msg)
	if last := d.log.entries[len(d.log.entries)-1]; last.message != "turned Hue color spot 1 on, but it didn't confirm -- it may be unreachable" {
		t.Errorf("log = %q", last.message)
	}
	if v := ansi.Strip(d.View()); !strings.Contains(v, "didn't confirm it -- it may be unreachable") {
		t.Errorf("category page doesn't show the warning:\n%s", v)
	}
}

func TestUpdateLightCmd_RealErrorsStillFail(t *testing.T) {
	client, _ := newFakeBridge(t, map[string]string{
		"PUT /clip/v2/resource/light/l1": `RAW 207 {"errors":[{"description":"invalid value for brightness"}],"data":[]}`,
	})
	dim := huesdk.Dimming{Brightness: 50}
	msg := updateLightCmd(client, "l1", huesdk.LightUpdate{Dimming: &dim})().(lightUpdatedMsg)
	if msg.err == nil || msg.unconfirmed {
		t.Errorf("msg = %+v, want a real error", msg)
	}
}

func TestLightDetail_ShowsUnconfirmed(t *testing.T) {
	p := newLightDetailPage(nil, colorLight(t))
	p.Update(lightUpdatedMsg{id: "l1", unconfirmed: true})
	if !strings.Contains(ansi.Strip(p.View()), "△ sent, but the light didn't confirm it") {
		t.Errorf("view =\n%s", ansi.Strip(p.View()))
	}
}
