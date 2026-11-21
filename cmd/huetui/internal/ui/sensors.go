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

// sensorKind is which of huesdk's sensor resource types a Sensors row
// came from. They're shown in one combined table, but they aren't
// uniform: only some have an Enabled flag (Button has none, Tamper has
// no Update method at all), and only some have a sensitivity setting.
type sensorKind int

// New kinds go at the end: row order follows this order, and tests and
// muscle memory both rely on the original six staying where they are.
const (
	sensorMotion sensorKind = iota
	sensorTemperature
	sensorLightLevel
	sensorContact
	sensorButton
	sensorTamper
	sensorCameraMotion
	sensorGroupedMotion
	sensorGroupedLightLevel
	sensorBellButton
	sensorRotary
	// Hue Secure area-motion services: shown in the Security category,
	// not Sensors (see buildAreaMotionRows), but sharing sensorRow so the
	// same enable/sensitivity commands and detail page serve them.
	sensorSecurityArea
	sensorConvenienceArea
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
	case sensorCameraMotion:
		return "Camera"
	case sensorGroupedMotion:
		return "Room motion"
	case sensorGroupedLightLevel:
		return "Room light"
	case sensorBellButton:
		return "Doorbell"
	case sensorRotary:
		return "Dial"
	case sensorSecurityArea:
		return "Security"
	case sensorConvenienceArea:
		return "Convenience"
	default:
		return ""
	}
}

// toggleable reports whether the kind has an Enabled flag the API lets
// you change.
func (k sensorKind) toggleable() bool {
	switch k {
	case sensorMotion, sensorTemperature, sensorLightLevel, sensorContact,
		sensorCameraMotion, sensorGroupedMotion, sensorGroupedLightLevel,
		sensorSecurityArea, sensorConvenienceArea:
		return true
	default:
		return false
	}
}

// sensitivityState is the sensitivity sub-object every adjustable
// motion-type resource shares. huesdk declares it inline (an unnamed
// struct type) on each resource, and identical unnamed struct types are
// the same type in Go, so this alias is assignable to and from all of
// them.
type sensitivityState = struct {
	Sensitivity    int `json:"sensitivity"`
	SensitivityMax int `json:"sensitivity_max,omitempty"`
}

// withSensitivity returns a fresh copy of s at a new level, never
// mutating s itself (the same aliasing rule mergeLightEvent follows).
func withSensitivity(s *sensitivityState, level int) *sensitivityState {
	if s == nil {
		return nil
	}
	c := *s
	c.Sensitivity = level
	return &c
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

	// sensitivity is nil for kinds/resources without one.
	sensitivity *sensitivityState
}

func (r sensorRow) adjustable() bool {
	return r.sensitivity != nil && r.sensitivity.SensitivityMax > 0
}

// ownerNames resolves a sensor's owner -- a device for most kinds, a
// room, zone, or service group for the grouped ones -- to a display name, since no
// sensor type carries a name of its own.
func ownerNames(snap snapshot) func(huesdk.ResourceRef) string {
	names := make(map[string]string, len(snap.devices)+len(snap.rooms)+len(snap.zones))
	for _, d := range snap.devices {
		names[d.ID] = d.Metadata.Name
	}
	for _, r := range snap.rooms {
		names[r.ID] = r.Metadata.Name
	}
	for _, z := range snap.zones {
		names[z.ID] = z.Metadata.Name
	}
	for _, g := range snap.serviceGroups {
		names[g.ID] = g.Metadata.Name
	}
	return func(owner huesdk.ResourceRef) string {
		return valueOr(names[owner.RID], owner.RID)
	}
}

func motionText(detected bool) string {
	if detected {
		return "motion detected"
	}
	return "no motion"
}

// buildSensorRows flattens the snapshot's sensor slices into one list,
// in sensorKind order, then bridge order within a kind.
func buildSensorRows(snap snapshot) []sensorRow {
	name := ownerNames(snap)

	var rows []sensorRow
	for _, m := range snap.motions {
		r := sensorRow{kind: sensorMotion, id: m.ID, name: name(m.Owner), enabled: m.Enabled, reading: "—", sensitivity: m.Sensitivity}
		if rep := m.Motion.Report; rep != nil {
			r.reading, r.changed = motionText(rep.Motion), rep.Changed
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
	for _, c := range snap.cameraMotions {
		r := sensorRow{kind: sensorCameraMotion, id: c.ID, name: name(c.Owner), enabled: c.Enabled, reading: "—", sensitivity: c.Sensitivity}
		if rep := c.Motion.Report; rep != nil {
			r.reading, r.changed = motionText(rep.Motion), rep.Changed
		}
		rows = append(rows, r)
	}
	for _, g := range snap.groupedMotions {
		r := sensorRow{kind: sensorGroupedMotion, id: g.ID, name: name(g.Owner), enabled: g.Enabled, reading: "—"}
		if rep := g.Motion.Report; rep != nil {
			r.reading, r.changed = motionText(rep.Motion), rep.Changed
		} else if g.Motion.MotionValid {
			r.reading = motionText(g.Motion.Motion)
		}
		rows = append(rows, r)
	}
	for _, g := range snap.groupedLightLevels {
		r := sensorRow{kind: sensorGroupedLightLevel, id: g.ID, name: name(g.Owner), enabled: g.Enabled, reading: "—"}
		if rep := g.Light.Report; rep != nil {
			r.reading, r.changed = formatLux(rep.LightLevel), rep.Changed
		} else if g.Light.LightLevelValid {
			r.reading = formatLux(g.Light.LightLevel)
		}
		rows = append(rows, r)
	}
	for _, b := range snap.bellButtons {
		r := sensorRow{kind: sensorBellButton, id: b.ID, name: name(b.Owner), reading: "—"}
		if b.Button != nil && b.Button.Report != nil {
			r.reading, r.changed = humanize(b.Button.Report.Event), b.Button.Report.Updated
		}
		rows = append(rows, r)
	}
	for _, d := range snap.relativeRotaries {
		r := sensorRow{kind: sensorRotary, id: d.ID, name: name(d.Owner), reading: "—"}
		if rep := d.RelativeRotary.Report; rep != nil {
			r.reading, r.changed = rotationText(rep.Rotation), rep.Updated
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

// rotationText summarizes a dial turn, e.g. "↻ 3 steps".
func rotationText(r huesdk.RelativeRotaryRotation) string {
	arrow := "↻"
	if r.Direction == "counter_clock_wise" {
		arrow = "↺"
	}
	return fmt.Sprintf("%s %s", arrow, plural(r.Steps, "step"))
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
	return yesNo(r.enabled)
}

func yesNo(b bool) string {
	if b {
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
// flag or its sensitivity. Exactly one of enabled/sensitivity is set,
// naming what was changed.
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
		on := huesdk.EnabledUpdate{Enabled: &enabled}
		var err error
		switch kind {
		case sensorMotion:
			_, err = client.UpdateMotionSensor(ctx, id, huesdk.MotionUpdate{Enabled: &enabled})
		case sensorTemperature:
			_, err = client.UpdateTemperatureSensor(ctx, id, on)
		case sensorLightLevel:
			_, err = client.UpdateLightLevelSensor(ctx, id, on)
		case sensorContact:
			_, err = client.UpdateContactSensor(ctx, id, on)
		case sensorCameraMotion:
			_, err = client.UpdateCameraMotion(ctx, id, huesdk.CameraMotionUpdate{Enabled: &enabled})
		case sensorGroupedMotion:
			_, err = client.UpdateGroupedMotion(ctx, id, on)
		case sensorGroupedLightLevel:
			_, err = client.UpdateGroupedLightLevel(ctx, id, on)
		case sensorSecurityArea:
			_, err = client.UpdateSecurityAreaMotion(ctx, id, huesdk.SecurityAreaMotionUpdate{Enabled: &enabled})
		case sensorConvenienceArea:
			_, err = client.UpdateConvenienceAreaMotion(ctx, id, huesdk.ConvenienceAreaMotionUpdate{Enabled: &enabled})
		default:
			err = fmt.Errorf("%s sensors can't be enabled or disabled", strings.ToLower(kind.label()))
		}
		return sensorUpdatedMsg{kind: kind, id: id, enabled: &enabled, err: err}
	}
}

func setSensitivityCmd(client *huesdk.Client, kind sensorKind, id string, level int) tea.Cmd {
	return func() tea.Msg {
		ctx := context.Background()
		upd := &huesdk.MotionSensitivityUpdate{Sensitivity: level}
		var err error
		switch kind {
		case sensorMotion:
			_, err = client.UpdateMotionSensor(ctx, id, huesdk.MotionUpdate{Sensitivity: upd})
		case sensorCameraMotion:
			_, err = client.UpdateCameraMotion(ctx, id, huesdk.CameraMotionUpdate{Sensitivity: upd})
		case sensorSecurityArea:
			_, err = client.UpdateSecurityAreaMotion(ctx, id, huesdk.SecurityAreaMotionUpdate{Sensitivity: upd})
		case sensorConvenienceArea:
			_, err = client.UpdateConvenienceAreaMotion(ctx, id, huesdk.ConvenienceAreaMotionUpdate{Sensitivity: upd})
		default:
			err = fmt.Errorf("%s sensors have no sensitivity setting", strings.ToLower(kind.label()))
		}
		return sensorUpdatedMsg{kind: kind, id: id, sensitivity: &level, err: err}
	}
}

// applySensorUpdate writes a successful sensorUpdatedMsg into snap in
// place, so the change survives the next snapshotLoadedMsg resync
// rather than flickering back until the bridge's own event arrives.
func applySensorUpdate(snap *snapshot, msg sensorUpdatedMsg) {
	if msg.err != nil {
		return
	}
	setEnabled := func(match bool, enabled *bool) {
		if match && msg.enabled != nil {
			*enabled = *msg.enabled
		}
	}
	switch msg.kind {
	case sensorMotion:
		for i := range snap.motions {
			m := &snap.motions[i]
			setEnabled(m.ID == msg.id, &m.Enabled)
			if m.ID == msg.id && msg.sensitivity != nil {
				m.Sensitivity = withSensitivity(m.Sensitivity, *msg.sensitivity)
			}
		}
	case sensorCameraMotion:
		for i := range snap.cameraMotions {
			c := &snap.cameraMotions[i]
			setEnabled(c.ID == msg.id, &c.Enabled)
			if c.ID == msg.id && msg.sensitivity != nil {
				c.Sensitivity = withSensitivity(c.Sensitivity, *msg.sensitivity)
			}
		}
	case sensorSecurityArea:
		for i := range snap.securityAreas {
			s := &snap.securityAreas[i]
			setEnabled(s.ID == msg.id, &s.Enabled)
			if s.ID == msg.id && msg.sensitivity != nil {
				s.Sensitivity = withSensitivity(s.Sensitivity, *msg.sensitivity)
			}
		}
	case sensorConvenienceArea:
		for i := range snap.convenienceAreas {
			c := &snap.convenienceAreas[i]
			setEnabled(c.ID == msg.id, &c.Enabled)
			if c.ID == msg.id && msg.sensitivity != nil {
				c.Sensitivity = withSensitivity(c.Sensitivity, *msg.sensitivity)
			}
		}
	case sensorTemperature:
		for i := range snap.temperatures {
			setEnabled(snap.temperatures[i].ID == msg.id, &snap.temperatures[i].Enabled)
		}
	case sensorLightLevel:
		for i := range snap.lightLevels {
			setEnabled(snap.lightLevels[i].ID == msg.id, &snap.lightLevels[i].Enabled)
		}
	case sensorContact:
		for i := range snap.contacts {
			setEnabled(snap.contacts[i].ID == msg.id, &snap.contacts[i].Enabled)
		}
	case sensorGroupedMotion:
		for i := range snap.groupedMotions {
			setEnabled(snap.groupedMotions[i].ID == msg.id, &snap.groupedMotions[i].Enabled)
		}
	case sensorGroupedLightLevel:
		for i := range snap.groupedLightLevels {
			setEnabled(snap.groupedLightLevels[i].ID == msg.id, &snap.groupedLightLevels[i].Enabled)
		}
	}
}

// -- sensor detail: Enabled + sensitivity --

// sensorDetailPage serves every sensor with something to adjust beyond
// Enabled -- motion sensors and cameras today. It holds only the row's
// identity and rebuilds the row from each snapshot it's handed, so it
// never shows stale state. ←/→ steps sensitivity through
// 0..SensitivityMax, committing each step immediately, the same as
// lightDetailPage's brightness.
type sensorDetailPage struct {
	client  *huesdk.Client
	row     sensorRow
	section string                     // title prefix: the category it was opened from
	rows    func(snapshot) []sensorRow // rebuilds the category's rows from a snapshot

	busy    bool
	message string
}

func newSensorDetailPage(client *huesdk.Client, row sensorRow) *sensorDetailPage {
	return &sensorDetailPage{client: client, row: row, section: "Sensors", rows: buildSensorRows}
}

func (p *sensorDetailPage) Title() string { return p.section + " › " + p.row.name }

func (p *sensorDetailPage) Update(msg tea.Msg) (page, tea.Cmd) {
	switch msg := msg.(type) {
	case snapshotLoadedMsg:
		for _, r := range p.rows(msg.snap) {
			if r.kind == p.row.kind && r.id == p.row.id {
				p.row = r
			}
		}
		return p, nil

	case sensorUpdatedMsg:
		if msg.id != p.row.id {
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
			if p.busy || !p.row.kind.toggleable() {
				return p, nil
			}
			p.busy = true
			p.message = ""
			return p, setSensorEnabledCmd(p.client, p.row.kind, p.row.id, !p.row.enabled)
		case "left", "right":
			return p, p.adjust(msg.String() == "right")
		}
	}
	return p, nil
}

func (p *sensorDetailPage) adjust(increase bool) tea.Cmd {
	if !p.row.adjustable() {
		return nil
	}
	s := p.row.sensitivity
	next := s.Sensitivity - 1
	if increase {
		next = s.Sensitivity + 1
	}
	next = max(0, min(next, s.SensitivityMax))
	if next == s.Sensitivity {
		return nil
	}
	p.row.sensitivity = withSensitivity(s, next)
	p.message = ""
	return setSensitivityCmd(p.client, p.row.kind, p.row.id, next)
}

func (p *sensorDetailPage) View() string {
	var b strings.Builder
	fmt.Fprintf(&b, "%-13s%s\n", "Type:", p.row.kind.label())
	if p.row.kind.toggleable() {
		fmt.Fprintf(&b, "%-13s%s\n", "Enabled:", yesNo(p.row.enabled))
	}
	fmt.Fprintf(&b, "%-13s%s\n", "Reading:", p.row.reading)
	if p.row.adjustable() {
		fmt.Fprintf(&b, "%-13s%s\n", "Sensitivity:", sensitivityBar(p.row.sensitivity.Sensitivity, p.row.sensitivity.SensitivityMax))
	} else {
		fmt.Fprintf(&b, "%-13s%s\n", "Sensitivity:", "not adjustable")
	}

	if p.message != "" {
		fmt.Fprintf(&b, "\n%s\n", p.message)
	}

	var help []string
	if p.row.adjustable() {
		help = append(help, "←/→ sensitivity")
	}
	if p.row.kind.toggleable() {
		help = append(help, "space toggle enabled")
	}
	help = append(help, "esc back")
	b.WriteString("\n" + helpStyle.Render(strings.Join(help, " · ")))
	return b.String()
}

// openSensorInfo is the read-only view every sensor kind gets via "i"
// (and via enter, for kinds with nothing to adjust).
func openSensorInfo(r sensorRow) tea.Cmd {
	fields := [][2]string{
		{"ID", r.id},
		{"Type", r.kind.label()},
		{"Owner", r.name},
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
	setEnabled := func(enabled *bool) {
		if probe.Enabled != nil {
			*enabled = *probe.Enabled
		}
	}

	switch res.RType {
	case "motion":
		var delta huesdk.Motion
		if res.Decode(&delta) != nil {
			return
		}
		for i := range snap.motions {
			if m := &snap.motions[i]; m.ID == res.ID {
				if delta.Motion.Report != nil {
					m.Motion.Report = delta.Motion.Report
				}
				if delta.Sensitivity != nil {
					m.Sensitivity = delta.Sensitivity
				}
				setEnabled(&m.Enabled)
			}
		}
	case "security_area_motion":
		var delta huesdk.SecurityAreaMotion
		if res.Decode(&delta) != nil {
			return
		}
		for i := range snap.securityAreas {
			if s := &snap.securityAreas[i]; s.ID == res.ID {
				if delta.Motion.Report != nil {
					s.Motion.Report = delta.Motion.Report
				}
				if delta.Sensitivity != nil {
					s.Sensitivity = delta.Sensitivity
				}
				setEnabled(&s.Enabled)
			}
		}
	case "convenience_area_motion":
		var delta huesdk.ConvenienceAreaMotion
		if res.Decode(&delta) != nil {
			return
		}
		for i := range snap.convenienceAreas {
			if c := &snap.convenienceAreas[i]; c.ID == res.ID {
				if delta.Motion.Report != nil {
					c.Motion.Report = delta.Motion.Report
				}
				if delta.Sensitivity != nil {
					c.Sensitivity = delta.Sensitivity
				}
				setEnabled(&c.Enabled)
			}
		}
	case "camera_motion":
		var delta huesdk.CameraMotion
		if res.Decode(&delta) != nil {
			return
		}
		for i := range snap.cameraMotions {
			if c := &snap.cameraMotions[i]; c.ID == res.ID {
				if delta.Motion.Report != nil {
					c.Motion.Report = delta.Motion.Report
				}
				if delta.Sensitivity != nil {
					c.Sensitivity = delta.Sensitivity
				}
				setEnabled(&c.Enabled)
			}
		}
	case "temperature":
		var delta huesdk.Temperature
		if res.Decode(&delta) != nil {
			return
		}
		for i := range snap.temperatures {
			if t := &snap.temperatures[i]; t.ID == res.ID {
				if delta.Temperature.Report != nil {
					t.Temperature.Report = delta.Temperature.Report
				}
				setEnabled(&t.Enabled)
			}
		}
	case "light_level":
		var delta huesdk.LightLevel
		if res.Decode(&delta) != nil {
			return
		}
		for i := range snap.lightLevels {
			if l := &snap.lightLevels[i]; l.ID == res.ID {
				if delta.Light.Report != nil {
					l.Light.Report = delta.Light.Report
				}
				setEnabled(&l.Enabled)
			}
		}
	case "contact":
		var delta huesdk.Contact
		if res.Decode(&delta) != nil {
			return
		}
		for i := range snap.contacts {
			if c := &snap.contacts[i]; c.ID == res.ID {
				if delta.ContactReport != nil {
					c.ContactReport = delta.ContactReport
				}
				setEnabled(&c.Enabled)
			}
		}
	case "grouped_motion":
		var delta huesdk.GroupedMotion
		if res.Decode(&delta) != nil {
			return
		}
		for i := range snap.groupedMotions {
			if g := &snap.groupedMotions[i]; g.ID == res.ID {
				if delta.Motion.Report != nil {
					g.Motion.Report = delta.Motion.Report
				}
				setEnabled(&g.Enabled)
			}
		}
	case "grouped_light_level":
		var delta huesdk.GroupedLightLevel
		if res.Decode(&delta) != nil {
			return
		}
		for i := range snap.groupedLightLevels {
			if g := &snap.groupedLightLevels[i]; g.ID == res.ID {
				if delta.Light.Report != nil {
					g.Light.Report = delta.Light.Report
				}
				setEnabled(&g.Enabled)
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
	case "bell_button":
		var delta huesdk.BellButton
		if res.Decode(&delta) != nil || delta.Button == nil || delta.Button.Report == nil {
			return
		}
		for i := range snap.bellButtons {
			b := &snap.bellButtons[i]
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
	case "relative_rotary":
		var delta huesdk.RelativeRotary
		if res.Decode(&delta) != nil || delta.RelativeRotary.Report == nil {
			return
		}
		for i := range snap.relativeRotaries {
			if snap.relativeRotaries[i].ID == res.ID {
				snap.relativeRotaries[i].RelativeRotary.Report = delta.RelativeRotary.Report
			}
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
