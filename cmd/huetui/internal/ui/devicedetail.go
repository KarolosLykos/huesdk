package ui

import (
	"context"
	"fmt"
	"strings"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"github.com/karoloslykos/huesdk"
)

// deviceField names one thing deviceDetailPage can change.
type deviceField string

const (
	fieldName       deviceField = "name"
	fieldSwitchMode deviceField = "switch mode"
	fieldOutputMode deviceField = "output mode"
	fieldChime      deviceField = "chime"
	fieldAlarm      deviceField = "alarm"
	fieldMute       deviceField = "mute"
)

// deviceUpdatedMsg reports a change made from deviceDetailPage: a
// rename, or a setting on one of the device's own services (svcID).
type deviceUpdatedMsg struct {
	deviceID string
	svcID    string
	field    deviceField
	value    string
	err      error
}

func renameDeviceCmd(client *huesdk.Client, id, name string) tea.Cmd {
	return func() tea.Msg {
		_, err := client.UpdateDevice(context.Background(), id, huesdk.DeviceUpdate{
			Metadata: &huesdk.DeviceMetadataUpdate{Name: name},
		})
		return deviceUpdatedMsg{deviceID: id, field: fieldName, value: name, err: err}
	}
}

func updateDeviceServiceCmd(client *huesdk.Client, deviceID, svcID string, field deviceField, value string) tea.Cmd {
	return func() tea.Msg {
		ctx := context.Background()
		var err error
		switch field {
		case fieldSwitchMode:
			_, err = client.UpdateSwitchInputConfiguration(ctx, svcID, huesdk.SwitchInputConfigurationUpdate{
				SwitchMode: &huesdk.SwitchModeUpdate{Mode: value},
			})
		case fieldOutputMode:
			_, err = client.UpdatePowerOutputConfiguration(ctx, svcID, huesdk.PowerOutputConfigurationUpdate{
				OutputMode: &huesdk.PowerOutputModeUpdate{Mode: value},
			})
		case fieldChime:
			_, err = client.UpdateSpeaker(ctx, svcID, huesdk.SpeakerUpdate{Chime: &huesdk.SpeakerSoundUpdate{Sound: value}})
		case fieldAlarm:
			_, err = client.UpdateSpeaker(ctx, svcID, huesdk.SpeakerUpdate{Alarm: &huesdk.SpeakerAlarmUpdate{Sound: value}})
		case fieldMute:
			_, err = client.UpdateSpeaker(ctx, svcID, huesdk.SpeakerUpdate{Mute: &huesdk.SpeakerMuteUpdate{Mute: value}})
		default:
			err = fmt.Errorf("unknown device setting %q", field)
		}
		return deviceUpdatedMsg{deviceID: deviceID, svcID: svcID, field: field, value: value, err: err}
	}
}

// applyDeviceUpdate writes a successful deviceUpdatedMsg into snap,
// replacing the changed resource with an updated copy rather than
// editing it through shared pointers. Speaker sounds and mute aren't
// tracked: the speaker resource doesn't report a mute state, and the
// bridge's event for a sound change carries the new status anyway.
func applyDeviceUpdate(snap *snapshot, msg deviceUpdatedMsg) {
	if msg.err != nil {
		return
	}
	switch msg.field {
	case fieldName:
		snap.devices = replaced(snap.devices, func(d huesdk.Device) bool { return d.ID == msg.deviceID },
			func(d huesdk.Device) huesdk.Device { d.Metadata.Name = msg.value; return d })
	case fieldSwitchMode:
		snap.switchInputs = replaced(snap.switchInputs, func(s huesdk.SwitchInputConfiguration) bool { return s.ID == msg.svcID },
			func(s huesdk.SwitchInputConfiguration) huesdk.SwitchInputConfiguration {
				if s.SwitchMode != nil {
					m := *s.SwitchMode
					m.Mode = msg.value
					s.SwitchMode = &m
				}
				return s
			})
	case fieldOutputMode:
		snap.powerOutputs = replaced(snap.powerOutputs, func(p huesdk.PowerOutputConfiguration) bool { return p.ID == msg.svcID },
			func(p huesdk.PowerOutputConfiguration) huesdk.PowerOutputConfiguration {
				if p.OutputMode != nil {
					m := *p.OutputMode
					m.Mode = msg.value
					p.OutputMode = &m
				}
				return p
			})
	}
}

// replaced returns a copy of items with every item match accepts
// swapped for change(item). Like without, it never writes into items'
// backing array, since pages may still hold the old slice.
func replaced[T any](items []T, match func(T) bool, change func(T) T) []T {
	out := make([]T, len(items))
	for i, it := range items {
		if match(it) {
			it = change(it)
		}
		out[i] = it
	}
	return out
}

// deviceSetting is one adjustable row on deviceDetailPage: a choice
// among values, shown at idx. Mode rows commit as soon as ←/→ moves;
// sound rows only pick, and enter sends the pick (it plays a sound, so
// scrolling past values shouldn't).
type deviceSetting struct {
	field         deviceField
	label         string
	svcID         string
	values        []string
	idx           int
	commitOnMove  bool
	commitOnEnter bool
}

func (s deviceSetting) current() string {
	if s.idx < 0 || s.idx >= len(s.values) {
		return "—"
	}
	return s.values[s.idx]
}

// deviceSettings lists everything adjustable on dev, from the services
// it owns that the snapshot knows about.
func deviceSettings(snap snapshot, devID string) []deviceSetting {
	var out []deviceSetting
	for _, s := range snap.switchInputs {
		if s.Owner.RID == devID && s.SwitchMode != nil && len(s.SwitchMode.ModeValues) > 0 {
			out = append(out, deviceSetting{field: fieldSwitchMode, label: "Switch mode", svcID: s.ID,
				values: s.SwitchMode.ModeValues, idx: indexOf(s.SwitchMode.ModeValues, s.SwitchMode.Mode), commitOnMove: true})
		}
	}
	for _, p := range snap.powerOutputs {
		if p.Owner.RID == devID && p.OutputMode != nil && len(p.OutputMode.ModeValues) > 0 {
			out = append(out, deviceSetting{field: fieldOutputMode, label: "Power output", svcID: p.ID,
				values: p.OutputMode.ModeValues, idx: indexOf(p.OutputMode.ModeValues, p.OutputMode.Mode), commitOnMove: true})
		}
	}
	for _, sp := range snap.speakers {
		if sp.Owner.RID != devID {
			continue
		}
		if values, cur := soundChoices(sp.Chime); len(values) > 0 {
			out = append(out, deviceSetting{field: fieldChime, label: "Chime", svcID: sp.ID, values: values, idx: max(0, indexOf(values, cur)), commitOnEnter: true})
		}
		if values, cur := soundChoices(sp.Alarm); len(values) > 0 {
			out = append(out, deviceSetting{field: fieldAlarm, label: "Alarm", svcID: sp.ID, values: values, idx: max(0, indexOf(values, cur)), commitOnEnter: true})
		}
		out = append(out, deviceSetting{field: fieldMute, label: "Sound", svcID: sp.ID, values: []string{"mute", "unmute"}, commitOnEnter: true})
	}
	return out
}

func soundChoices(s *huesdk.SpeakerSoundState) (values []string, current string) {
	if s == nil {
		return nil, ""
	}
	values = s.SoundValues
	if s.Status != nil {
		current = s.Status.Sound
		if len(values) == 0 {
			values = s.Status.SoundValues
		}
	}
	return values, current
}

func indexOf(values []string, v string) int {
	for i, x := range values {
		if x == v {
			return i
		}
	}
	return -1
}

// deviceDetailPage renames and identifies a device and adjusts the
// settings its own services expose: a wall switch module's input mode,
// a smart plug's power-on behavior, a Hue Secure siren/chime's sounds.
type deviceDetailPage struct {
	client   *huesdk.Client
	device   huesdk.Device
	settings []deviceSetting
	focus    int // 0 = identify, 1.. = settings[focus-1]

	renaming  bool
	nameInput textinput.Model

	busy    bool
	message string
}

func newDeviceDetailPage(client *huesdk.Client, dev huesdk.Device, snap snapshot) *deviceDetailPage {
	return &deviceDetailPage{client: client, device: dev, settings: deviceSettings(snap, dev.ID)}
}

func (p *deviceDetailPage) Title() string { return "Devices › " + p.device.Metadata.Name }

func (p *deviceDetailPage) Update(msg tea.Msg) (page, tea.Cmd) {
	switch msg := msg.(type) {
	case snapshotLoadedMsg:
		for _, d := range msg.snap.devices {
			if d.ID == p.device.ID {
				p.device = d
			}
		}
		fresh := deviceSettings(msg.snap, p.device.ID)
		// Keep an uncommitted sound pick rather than snapping it back.
		for i := range fresh {
			if i < len(p.settings) && fresh[i].commitOnEnter && p.settings[i].field == fresh[i].field {
				fresh[i].idx = p.settings[i].idx
			}
		}
		p.settings = fresh
		p.focus = min(p.focus, len(p.settings))
		return p, nil

	case deviceIdentifiedMsg:
		if msg.id == p.device.ID {
			p.busy = false
			p.message = resultText(msg.err, "identifying -- watch for the blink")
		}
		return p, nil

	case deviceUpdatedMsg:
		if msg.deviceID != p.device.ID {
			return p, nil
		}
		p.busy = false
		p.message = resultText(msg.err, "")
		if msg.err == nil && msg.field == fieldName {
			p.device.Metadata.Name = msg.value
		}
		return p, nil

	case tea.KeyPressMsg:
		if p.renaming {
			return p.handleRenameKey(msg)
		}
		return p.handleKey(msg)
	}
	return p, nil
}

// resultText is "" or ok on success, and an error line on failure.
func resultText(err error, ok string) string {
	if err != nil {
		return errorStyle.Render("failed: " + err.Error())
	}
	if ok == "" {
		return ""
	}
	return okStyle.Render(ok)
}

func (p *deviceDetailPage) handleKey(msg tea.KeyPressMsg) (page, tea.Cmd) {
	switch msg.String() {
	case "esc":
		return p, pop
	case "up", "k":
		if p.focus > 0 {
			p.focus--
		}
		return p, nil
	case "down", "j":
		if p.focus < len(p.settings) {
			p.focus++
		}
		return p, nil
	case "r":
		p.renaming = true
		p.message = ""
		p.nameInput = newNameInput("Device name", p.device.Metadata.Name)
		p.nameInput.CursorEnd()
		p.nameInput.Focus()
		return p, textinput.Blink
	}

	if p.busy {
		return p, nil
	}
	if p.focus == 0 {
		if msg.String() == "space" || msg.String() == "enter" {
			p.busy, p.message = true, ""
			return p, identifyDeviceCmd(p.client, p.device.ID)
		}
		return p, nil
	}

	s := &p.settings[p.focus-1]
	switch msg.String() {
	case "left", "right":
		n := len(s.values)
		step := 1
		if msg.String() == "left" {
			step = n - 1
		}
		s.idx = (max(s.idx, 0) + step) % n
		if s.commitOnMove {
			p.busy, p.message = true, ""
			return p, updateDeviceServiceCmd(p.client, p.device.ID, s.svcID, s.field, s.current())
		}
	case "enter", "space":
		if s.commitOnEnter && s.idx >= 0 {
			p.busy, p.message = true, ""
			return p, updateDeviceServiceCmd(p.client, p.device.ID, s.svcID, s.field, s.current())
		}
	}
	return p, nil
}

func (p *deviceDetailPage) handleRenameKey(msg tea.KeyPressMsg) (page, tea.Cmd) {
	switch msg.String() {
	case "esc":
		p.renaming = false
		return p, nil
	case "enter":
		name := strings.TrimSpace(p.nameInput.Value())
		p.renaming = false
		if name == "" || name == p.device.Metadata.Name {
			return p, nil
		}
		p.busy = true
		return p, renameDeviceCmd(p.client, p.device.ID, name)
	}
	var cmd tea.Cmd
	p.nameInput, cmd = p.nameInput.Update(msg)
	return p, cmd
}

func (p *deviceDetailPage) activeInput() *textinput.Model {
	if p.renaming {
		return &p.nameInput
	}
	return nil
}

func (p *deviceDetailPage) View() string {
	var b strings.Builder
	if p.renaming {
		b.WriteString("Name:  " + p.nameInput.View() + "\n\n")
	}
	fmt.Fprintf(&b, "  %-14s%s\n", "Product:", deviceModel(p.device))
	b.WriteString("\n")

	marker := func(i int) string {
		if i == p.focus && !p.renaming {
			return "▸ "
		}
		return "  "
	}
	fmt.Fprintf(&b, "%s%-14s%s\n", marker(0), "Identify:", "press enter to blink")
	for i, s := range p.settings {
		value := humanize(s.current())
		if len(s.values) > 1 {
			value = "< " + value + " >"
		}
		fmt.Fprintf(&b, "%s%-14s%s\n", marker(i+1), s.label+":", value)
	}
	if len(p.settings) == 0 {
		b.WriteString(helpStyle.Render("  nothing else to configure on this device") + "\n")
	}

	if p.busy {
		b.WriteString("\nsending...\n")
	}
	if p.message != "" {
		fmt.Fprintf(&b, "\n%s\n", p.message)
	}

	help := p.helpLine()
	if p.renaming {
		help = "enter save · esc cancel"
	}
	b.WriteString("\n" + helpStyle.Render(help))
	return b.String()
}

func (p *deviceDetailPage) helpLine() string {
	parts := []string{"↑/↓ move"}
	if p.focus > 0 {
		s := p.settings[p.focus-1]
		switch {
		case s.commitOnMove:
			parts = append(parts, "←/→ change")
		case s.field == fieldMute:
			parts = append(parts, "←/→ choose · enter apply")
		default:
			parts = append(parts, "←/→ choose · enter play")
		}
	} else {
		parts = append(parts, "enter identify")
	}
	return strings.Join(append(parts, "r rename", "esc back"), " · ")
}
