package ui

import (
	"encoding/json"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
	"github.com/karoloslykos/huesdk"
)

func deviceSnapshot(t *testing.T) snapshot {
	t.Helper()
	snap := snapshot{devices: []huesdk.Device{
		{ID: "plug", Metadata: huesdk.Metadata{Name: "Plug"}, Services: []huesdk.ResourceRef{{RID: "z1", RType: "zigbee_connectivity"}}},
		{ID: "siren", Metadata: huesdk.Metadata{Name: "Siren"}},
	}}
	decode := func(js string, v any) {
		if err := json.Unmarshal([]byte(js), v); err != nil {
			t.Fatal(err)
		}
	}
	decode(`[{"id":"po1","owner":{"rid":"plug","rtype":"device"},
		"output_mode":{"mode":"controllable","mode_values":["controllable","always_on"]}}]`, &snap.powerOutputs)
	decode(`[{"id":"sp1","owner":{"rid":"siren","rtype":"device"},
		"chime":{"sound_values":["bleep","ding_dong"],"status":{"sound":"ding_dong"}},
		"alarm":{"sound_values":["alarm"]}}]`, &snap.speakers)
	decode(`[{"id":"z1","owner":{"rid":"plug","rtype":"device"},"status":"connected","mac_address":"00:11"}]`, &snap.zigbeeConns)
	return snap
}

func TestDeviceSettings(t *testing.T) {
	snap := deviceSnapshot(t)
	plug := deviceSettings(snap, "plug")
	if len(plug) != 1 || plug[0].field != fieldOutputMode || plug[0].current() != "controllable" || !plug[0].commitOnMove {
		t.Errorf("plug settings = %+v", plug)
	}
	siren := deviceSettings(snap, "siren")
	if len(siren) != 3 || siren[0].field != fieldChime || siren[0].current() != "ding_dong" || siren[2].field != fieldMute {
		t.Errorf("siren settings = %+v", siren)
	}
}

func TestDeviceDetailPage_ModeCommitsOnMove(t *testing.T) {
	client, fb := newFakeBridge(t, map[string]string{
		"PUT /clip/v2/resource/power_output_configuration/po1": `[{"rid":"po1"}]`,
	})
	snap := deviceSnapshot(t)
	p := newDeviceDetailPage(client, snap.devices[0], snap)
	p.Update(tea.KeyMsg{Type: tea.KeyDown})
	_, cmd := p.Update(tea.KeyMsg{Type: tea.KeyRight})
	if cmd == nil {
		t.Fatal("←/→ on a mode row didn't send")
	}
	msg := cmd().(deviceUpdatedMsg)
	if msg.err != nil || msg.value != "always_on" {
		t.Fatalf("msg = %+v", msg)
	}
	if req := fb.last(t); req.body != `{"output_mode":{"mode":"always_on"}}` {
		t.Errorf("body = %s", req.body)
	}

	applyDeviceUpdate(&snap, msg)
	if snap.powerOutputs[0].OutputMode.Mode != "always_on" {
		t.Error("mode change not applied to the snapshot")
	}
}

func TestDeviceDetailPage_SoundPicksWithoutSending(t *testing.T) {
	snap := deviceSnapshot(t)
	p := newDeviceDetailPage(nil, snap.devices[1], snap)
	p.Update(tea.KeyMsg{Type: tea.KeyDown})
	if _, cmd := p.Update(tea.KeyMsg{Type: tea.KeyRight}); cmd != nil {
		t.Error("scrolling chime sounds sent a request; only enter should")
	}
	if p.settings[0].current() != "bleep" {
		t.Errorf("chime pick = %q", p.settings[0].current())
	}
	// A resync (e.g. from an unrelated event) must keep the pick.
	p.Update(snapshotLoadedMsg{snap: snap})
	if p.settings[0].current() != "bleep" {
		t.Error("a resync reset the uncommitted pick")
	}
	if _, cmd := p.Update(tea.KeyMsg{Type: tea.KeyEnter}); cmd == nil {
		t.Error("enter on a sound row didn't send")
	}
}

func TestDeviceDetailPage_Rename(t *testing.T) {
	snap := deviceSnapshot(t)
	p := newDeviceDetailPage(nil, snap.devices[0], snap)
	p.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("r")})
	typeString(p, " 2")
	if _, cmd := p.Update(tea.KeyMsg{Type: tea.KeyEnter}); cmd == nil {
		t.Fatal("rename didn't submit")
	}

	d := newDashboard(nil, "addr", snap, 110, 38)
	d.Update(deviceUpdatedMsg{deviceID: "plug", field: fieldName, value: "Plug 2"})
	if d.snap.devices[0].Metadata.Name != "Plug 2" || snap.devices[0].Metadata.Name != "Plug" {
		t.Error("rename should replace d.snap's device without touching the old slice")
	}
	if last := d.log.entries[len(d.log.entries)-1]; last.message != "renamed device Plug to Plug 2" {
		t.Errorf("log = %q", last.message)
	}
}

func TestDeviceDetailPage_View(t *testing.T) {
	snap := deviceSnapshot(t)
	v := ansi.Strip(newDeviceDetailPage(nil, snap.devices[1], snap).View())
	for _, want := range []string{"Identify:", "Chime:", "< ding dong >", "Alarm:", "Sound:"} {
		if !strings.Contains(v, want) {
			t.Errorf("View() missing %q:\n%s", want, v)
		}
	}
}

func TestOpenDeviceInfo_ShowsZigbee(t *testing.T) {
	snap := deviceSnapshot(t)
	page := openDeviceInfo(nil, snap.devices[0], snap)().(pushMsg).page
	if !strings.Contains(page.View(), "connected (00:11)") {
		t.Errorf("device info missing Zigbee status:\n%s", page.View())
	}
}
