package ui

import (
	"context"
	"fmt"
	"math"
	"strings"

	"github.com/charmbracelet/bubbles/table"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/karoloslykos/huesdk"
)

// sensorKind is which of huesdk's six sensor resource types a Sensors
// row came from. They're shown in one combined table, but they aren't
// uniform: only the first four have an Enabled flag (Button has none,
// Tamper has no Update method at all), and only Motion has a
// sensitivity setting.
type sensorKind int

const (
	sensorMotion sensorKind = iota
	sensorTemperature
	sensorLightLevel
	sensorContact
	sensorButton
	sensorTamper
)

func (k sensorKind) label() string {
	switch k {
	case sensorMotion:
		return "Motion"
	case sensorTemperature:
		return "Temperature"
	case sensorLightLevel:
		return "Light level"
	case sensorContact:
		return "Contact"
	case sensorButton:
		return "Button"
	case sensorTamper:
		return "Tamper"
	default:
		return ""
	}
}

// toggleable reports whether the kind has an Enabled flag the API lets
// you change.
func (k sensorKind) toggleable() bool {
	return k <= sensorContact
}

// sensorRow is one row of the Sensors table, flattened from whichever
// typed huesdk slice it came from.
type sensorRow struct {
	kind    sensorKind
	id      string
	name    string
	enabled bool // meaningful only if kind.toggleable()
	reading string
	changed string // timestamp of the reading, "" if never reported
}

// buildSensorRows flattens the snapshot's six sensor slices into one
// list, in a stable kind-then-bridge order. None of the sensor types
// carry a name of their own, so each row is named after its owning
// device.
func buildSensorRows(snap snapshot) []sensorRow {
	deviceName := make(map[string]string, len(snap.devices))
	for _, d := range snap.devices {
		deviceName[d.ID] = d.Metadata.Name
	}
	name := func(owner huesdk.ResourceRef) string {
		return valueOr(deviceName[owner.RID], owner.RID)
	}

	var rows []sensorRow
	for _, m := range snap.motions {
		r := sensorRow{kind: sensorMotion, id: m.ID, name: name(m.Owner), enabled: m.Enabled, reading: "—"}
		if rep := m.Motion.Report; rep != nil {
			r.reading, r.changed = "no motion", rep.Changed
			if rep.Motion {
				r.reading = "motion detected"
			}
		}
		rows = append(rows, r)
	}
	for _, t := range snap.temperatures {
		r := sensorRow{kind: sensorTemperature, id: t.ID, name: name(t.Owner), enabled: t.Enabled, reading: "—"}
		if rep := t.Temperature.Report; rep != nil {
			r.reading, r.changed = fmt.Sprintf("%.1f°C", rep.Temperature), rep.Changed
		}
		rows = append(rows, r)
	}
	for _, l := range snap.lightLevels {
		r := sensorRow{kind: sensorLightLevel, id: l.ID, name: name(l.Owner), enabled: l.Enabled, reading: "—"}
		if rep := l.Light.Report; rep != nil {
			r.reading, r.changed = formatLux(rep.LightLevel), rep.Changed
		}
		rows = append(rows, r)
	}
	for _, c := range snap.contacts {
		r := sensorRow{kind: sensorContact, id: c.ID, name: name(c.Owner), enabled: c.Enabled, reading: "—"}
		if rep := c.ContactReport; rep != nil {
			r.reading, r.changed = contactText(rep.State), rep.Changed
		}
		rows = append(rows, r)
	}
	for _, b := range snap.buttons {
		r := sensorRow{kind: sensorButton, id: b.ID, name: name(b.Owner), reading: "—"}
		if b.Metadata != nil && b.Metadata.ControlID > 0 {
			r.name = fmt.Sprintf("%s · %d", r.name, b.Metadata.ControlID)
		}
		if b.Button != nil && b.Button.Report != nil {
			r.reading, r.changed = humanize(b.Button.Report.Event), b.Button.Report.Updated
		}
		rows = append(rows, r)
	}
	for _, t := range snap.tampers {
		r := sensorRow{kind: sensorTamper, id: t.ID, name: name(t.Owner), reading: "—"}
		if rep, ok := latestTamperReport(t.TamperReports); ok {
			r.reading, r.changed = humanize(rep.State), rep.Changed
		}
		rows = append(rows, r)
	}
	return rows
}

// formatLux converts a light_level sensor's logarithmic raw value
// (10000*log10(lux) + 1, per the API) back to lux.
func formatLux(level int) string {
	lux := math.Pow(10, float64(level-1)/10000)
	if lux < 10 {
		return fmt.Sprintf("%.1f lux", lux)
	}
	return fmt.Sprintf("%.0f lux", lux)
}

func contactText(state string) string {
	switch state {
	case "contact":
		return "closed"
	case "no_contact":
		return "open"
	default:
		return valueOr(state, "—")
	}
}

// humanize turns an API enum like "short_release" into "short release".
func humanize(s string) string {
	return strings.ReplaceAll(valueOr(s, "—"), "_", " ")
}

// latestTamperReport picks the most recent of a tamper resource's
// reports. Changed is an RFC 3339 timestamp, so string order is time
// order.
func latestTamperReport(reports []huesdk.TamperReport) (huesdk.TamperReport, bool) {
	if len(reports) == 0 {
		return huesdk.TamperReport{}, false
	}
	latest := reports[0]
	for _, r := range reports[1:] {
		if r.Changed > latest.Changed {
			latest = r
		}
	}
	return latest, true
}

func enabledCell(r sensorRow) string {
	if !r.kind.toggleable() {
		return "—"
	}
	if r.enabled {
		return "yes"
	}
	return "no"
}

func sensorTableRows(rows []sensorRow) []table.Row {
	out := make([]table.Row, len(rows))
	for i, r := range rows {
		out[i] = table.Row{iconSensor + " " + r.name, r.kind.label(), r.reading, enabledCell(r)}
	}
	return out
}

// -- mutations --

// sensorUpdatedMsg reports the result of changing a sensor's Enabled
// flag or (Motion only) its sensitivity. Exactly one of enabled/
// sensitivity is set, naming what was changed.
type sensorUpdatedMsg struct {
	kind        sensorKind
	id          string
	enabled     *bool
	sensitivity *int
	err         error
}

func setSensorEnabledCmd(client *huesdk.Client, kind sensorKind, id string, enabled bool) tea.Cmd {
	return func() tea.Msg {
		ctx := context.Background()
		var err error
		switch kind {
		case sensorMotion:
			_, err = client.UpdateMotionSensor(ctx, id, huesdk.MotionUpdate{Enabled: &enabled})
		case sensorTemperature:
			_, err = client.UpdateTemperatureSensor(ctx, id, huesdk.EnabledUpdate{Enabled: &enabled})
		case sensorLightLevel:
			_, err = client.UpdateLightLevelSensor(ctx, id, huesdk.EnabledUpdate{Enabled: &enabled})
		case sensorContact:
			_, err = client.UpdateContactSensor(ctx, id, huesdk.EnabledUpdate{Enabled: &enabled})
		default:
			err = fmt.Errorf("%s sensors can't be enabled or disabled", strings.ToLower(kind.label()))
		}
		return sensorUpdatedMsg{kind: kind, id: id, enabled: &enabled, err: err}
	}
}

func setMotionSensitivityCmd(client *huesdk.Client, id string, sensitivity int) tea.Cmd {
	return func() tea.Msg {
		_, err := client.UpdateMotionSensor(context.Background(), id, huesdk.MotionUpdate{
			Sensitivity: &huesdk.MotionSensitivityUpdate{Sensitivity: sensitivity},
		})
		return sensorUpdatedMsg{kind: sensorMotion, id: id, sensitivity: &sensitivity, err: err}
	}
}

// applySensorUpdate writes a successful sensorUpdatedMsg into snap in
// place, so the change survives the next snapshotLoadedMsg resync
// rather than flickering back until the bridge's own event arrives.
// Sensitivity gets a fresh struct rather than mutating the existing
// pointee, the same aliasing rule mergeLightEvent follows.
func applySensorUpdate(snap *snapshot, msg sensorUpdatedMsg) {
	if msg.err != nil {
		return
	}
	switch msg.kind {
	case sensorMotion:
		for i := range snap.motions {
			m := &snap.motions[i]
			if m.ID != msg.id {
				continue
			}
			if msg.enabled != nil {
				m.Enabled = *msg.enabled
			}
			if msg.sensitivity != nil && m.Sensitivity != nil {
				s := *m.Sensitivity
				s.Sensitivity = *msg.sensitivity
				m.Sensitivity = &s
			}
		}
	case sensorTemperature:
		for i := range snap.temperatures {
			if snap.temperatures[i].ID == msg.id && msg.enabled != nil {
				snap.temperatures[i].Enabled = *msg.enabled
			}
		}
	case sensorLightLevel:
		for i := range snap.lightLevels {
			if snap.lightLevels[i].ID == msg.id && msg.enabled != nil {
				snap.lightLevels[i].Enabled = *msg.enabled
			}
		}
	case sensorContact:
		for i := range snap.contacts {
			if snap.contacts[i].ID == msg.id && msg.enabled != nil {
				snap.contacts[i].Enabled = *msg.enabled
			}
		}
	}
}

// -- motion detail: Enabled + sensitivity --

// motionDetailPage is the one sensor with something to adjust beyond
// Enabled: ←/→ steps sensitivity through 0..SensitivityMax, committing
// each step immediately, the same as lightDetailPage's brightness.
type motionDetailPage struct {
	client *huesdk.Client
	motion huesdk.Motion
	name   string

	busy    bool
	message string
}

func newMotionDetailPage(client *huesdk.Client, motion huesdk.Motion, name string) *motionDetailPage {
	return &motionDetailPage{client: client, motion: motion, name: name}
}

func (p *motionDetailPage) Title() string { return "Sensors › " + p.name }

func (p *motionDetailPage) Update(msg tea.Msg) (page, tea.Cmd) {
	switch msg := msg.(type) {
	case snapshotLoadedMsg:
		for _, m := range msg.snap.motions {
			if m.ID == p.motion.ID {
				p.motion = m
			}
		}
		return p, nil

	case sensorUpdatedMsg:
		if msg.id != p.motion.ID {
			return p, nil
		}
		p.busy = false
		if msg.err != nil {
			p.message = errorStyle.Render("update failed: " + msg.err.Error())
		}
		return p, nil

	case tea.KeyMsg:
		switch msg.String() {
		case "esc":
			return p, pop
		case " ":
			if p.busy {
				return p, nil
			}
			p.busy = true
			p.message = ""
			return p, setSensorEnabledCmd(p.client, sensorMotion, p.motion.ID, !p.motion.Enabled)
		case "left", "right":
			return p, p.adjust(msg.String() == "right")
		}
	}
	return p, nil
}

func (p *motionDetailPage) adjust(increase bool) tea.Cmd {
	s := p.motion.Sensitivity
	if s == nil {
		return nil
	}
	next := s.Sensitivity - 1
	if increase {
		next = s.Sensitivity + 1
	}
	next = max(0, min(next, s.SensitivityMax))
	if next == s.Sensitivity {
		return nil
	}
	updated := *s
	updated.Sensitivity = next
	p.motion.Sensitivity = &updated
	p.message = ""
	return setMotionSensitivityCmd(p.client, p.motion.ID, next)
}

func (p *motionDetailPage) View() string {
	var b strings.Builder
	enabled := "no"
	if p.motion.Enabled {
		enabled = "yes"
	}
	reading := "—"
	if rep := p.motion.Motion.Report; rep != nil {
		reading = "no motion"
		if rep.Motion {
			reading = "motion detected"
		}
	}
	fmt.Fprintf(&b, "%-13s%s\n", "Enabled:", enabled)
	fmt.Fprintf(&b, "%-13s%s\n", "Reading:", reading)
	if s := p.motion.Sensitivity; s != nil && s.SensitivityMax > 0 {
		fmt.Fprintf(&b, "%-13s%s\n", "Sensitivity:", sensitivityBar(s.Sensitivity, s.SensitivityMax))
	} else {
		fmt.Fprintf(&b, "%-13s%s\n", "Sensitivity:", "not adjustable")
	}

	if p.message != "" {
		fmt.Fprintf(&b, "\n%s\n", p.message)
	}

	help := "space toggle enabled · esc back"
	if p.motion.Sensitivity != nil && p.motion.Sensitivity.SensitivityMax > 0 {
		help = "←/→ sensitivity · " + help
	}
	b.WriteString("\n" + helpStyle.Render(help))
	return b.String()
}

func sensitivityBar(level, maxLevel int) string {
	filled := max(0, min(level, maxLevel))
	return strings.Repeat("█", filled) + strings.Repeat("░", maxLevel-filled) + fmt.Sprintf(" %d/%d", level, maxLevel)
}

// openSensorInfo is the read-only view every sensor kind gets via "i"
// (and via enter, for every kind but Motion).
func openSensorInfo(r sensorRow) tea.Cmd {
	fields := [][2]string{
		{"ID", r.id},
		{"Type", r.kind.label()},
		{"Device", r.name},
		{"Reading", r.reading},
		{"Changed", valueOr(r.changed, "—")},
	}
	if r.kind.toggleable() {
		fields = append(fields, [2]string{"Enabled", enabledCell(r)})
	}
	return push(&infoPage{title: "Sensors › " + r.name + " (info)", fields: fields})
}

// -- eventstream merges --

// mergeSensorEvent folds one sensor resource's eventstream delta into
// snap. Each delta is decoded into a zero value of the sensor's own
// huesdk type -- the report sub-structs are all pointers, so "present
// in the delta" is just "non-nil after decoding" -- plus a separate
// pointer-typed probe for Enabled, which is a plain bool on the
// resource types and so can't distinguish "false" from "absent".
func mergeSensorEvent(snap *snapshot, res huesdk.ResourceEvent) {
	var probe struct {
		Enabled *bool `json:"enabled"`
	}
	_ = res.Decode(&probe)

	switch res.RType {
	case "motion":
		var delta huesdk.Motion
		if res.Decode(&delta) != nil {
			return
		}
		for i := range snap.motions {
			if snap.motions[i].ID == res.ID {
				if delta.Motion.Report != nil {
					snap.motions[i].Motion.Report = delta.Motion.Report
				}
				if delta.Sensitivity != nil {
					snap.motions[i].Sensitivity = delta.Sensitivity
				}
				if probe.Enabled != nil {
					snap.motions[i].Enabled = *probe.Enabled
				}
			}
		}
	case "temperature":
		var delta huesdk.Temperature
		if res.Decode(&delta) != nil {
			return
		}
		for i := range snap.temperatures {
			if snap.temperatures[i].ID == res.ID {
				if delta.Temperature.Report != nil {
					snap.temperatures[i].Temperature.Report = delta.Temperature.Report
				}
				if probe.Enabled != nil {
					snap.temperatures[i].Enabled = *probe.Enabled
				}
			}
		}
	case "light_level":
		var delta huesdk.LightLevel
		if res.Decode(&delta) != nil {
			return
		}
		for i := range snap.lightLevels {
			if snap.lightLevels[i].ID == res.ID {
				if delta.Light.Report != nil {
					snap.lightLevels[i].Light.Report = delta.Light.Report
				}
				if probe.Enabled != nil {
					snap.lightLevels[i].Enabled = *probe.Enabled
				}
			}
		}
	case "contact":
		var delta huesdk.Contact
		if res.Decode(&delta) != nil {
			return
		}
		for i := range snap.contacts {
			if snap.contacts[i].ID == res.ID {
				if delta.ContactReport != nil {
					snap.contacts[i].ContactReport = delta.ContactReport
				}
				if probe.Enabled != nil {
					snap.contacts[i].Enabled = *probe.Enabled
				}
			}
		}
	case "button":
		var delta huesdk.Button
		if res.Decode(&delta) != nil || delta.Button == nil || delta.Button.Report == nil {
			return
		}
		for i := range snap.buttons {
			b := &snap.buttons[i]
			if b.ID != res.ID {
				continue
			}
			if b.Button == nil {
				b.Button = delta.Button
				continue
			}
			state := *b.Button
			state.Report = delta.Button.Report
			b.Button = &state
		}
	case "tamper":
		var delta huesdk.Tamper
		if res.Decode(&delta) != nil || delta.TamperReports == nil {
			return
		}
		for i := range snap.tampers {
			if snap.tampers[i].ID == res.ID {
				snap.tampers[i].TamperReports = delta.TamperReports
			}
		}
	}
}
