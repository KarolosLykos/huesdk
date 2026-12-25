package ui

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"charm.land/bubbles/v2/table"
	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"github.com/karoloslykos/huesdk"
)

// automationKind is which of the two automation resource types an
// Automations row came from: a behavior_instance (a configured run of a
// bridge script, e.g. "wake up" or "timer") or a smart_scene (a weekly
// schedule of scenes for one room/zone).
type automationKind int

const (
	automationBehavior automationKind = iota
	automationSmartScene
)

func (k automationKind) label() string {
	if k == automationSmartScene {
		return "Smart scene"
	}
	return "Automation"
}

// automationRow is one row of the Automations table.
type automationRow struct {
	kind   automationKind
	id     string
	name   string
	source string // the script it runs, or the room/zone it schedules
	state  string
	on     bool // enabled (behavior) / active (smart scene)
}

// scriptNames maps behavior script and formula IDs to their names --
// an automation stores only its script's ID.
func scriptNames(snap snapshot) map[string]string {
	names := make(map[string]string, len(snap.behaviorScripts)+len(snap.behaviorFormulas))
	for _, s := range snap.behaviorScripts {
		names[s.ID] = s.Metadata.Name
	}
	for _, f := range snap.behaviorFormulas {
		names[f.ID] = f.Metadata.Name
	}
	return names
}

func buildAutomationRows(snap snapshot) []automationRow {
	scripts := scriptNames(snap)
	owner := ownerNames(snap)

	rows := make([]automationRow, 0, len(snap.behaviorInstances)+len(snap.smartScenes))
	for _, b := range snap.behaviorInstances {
		script := scripts[b.ScriptID]
		state := "disabled"
		if b.Enabled {
			state = humanize(valueOr(b.Status, "enabled"))
		}
		rows = append(rows, automationRow{
			kind: automationBehavior, id: b.ID, name: valueOr(b.Metadata.Name, valueOr(script, "(unnamed)")),
			source: valueOr(script, "—"), state: state, on: b.Enabled,
		})
	}
	for _, s := range snap.smartScenes {
		rows = append(rows, automationRow{
			kind: automationSmartScene, id: s.ID, name: s.Metadata.Name,
			source: owner(s.Group), state: valueOr(s.State, "inactive"), on: s.State == "active",
		})
	}
	return rows
}

func automationTableRows(rows []automationRow) []table.Row {
	out := make([]table.Row, len(rows))
	for i, r := range rows {
		out[i] = table.Row{iconAutomation + " " + r.name, r.kind.label(), r.source, r.state}
	}
	return out
}

// -- mutations --

// automationUpdatedMsg reports a change to an automation: switching it
// on/off (on set) or renaming it (name set).
type automationUpdatedMsg struct {
	kind automationKind
	id   string
	on   *bool
	name string
	err  error
}

func toggleAutomationCmd(client *huesdk.Client, kind automationKind, id string, on bool) tea.Cmd {
	return func() tea.Msg {
		ctx := context.Background()
		var err error
		if kind == automationSmartScene {
			action := "deactivate"
			if on {
				action = "activate"
			}
			_, err = client.RecallSmartScene(ctx, id, huesdk.SmartSceneRecall{Action: action})
		} else {
			_, err = client.UpdateBehaviorInstance(ctx, id, huesdk.BehaviorInstanceUpdate{Enabled: &on})
		}
		return automationUpdatedMsg{kind: kind, id: id, on: &on, err: err}
	}
}

func renameAutomationCmd(client *huesdk.Client, kind automationKind, id, name string) tea.Cmd {
	return func() tea.Msg {
		ctx := context.Background()
		var err error
		if kind == automationSmartScene {
			_, err = client.UpdateSmartScene(ctx, id, huesdk.SmartSceneUpdate{Metadata: &huesdk.SceneMetadata{Name: name}})
		} else {
			_, err = client.UpdateBehaviorInstance(ctx, id, huesdk.BehaviorInstanceUpdate{Metadata: &huesdk.BehaviorInstanceMetadata{Name: name}})
		}
		return automationUpdatedMsg{kind: kind, id: id, name: name, err: err}
	}
}

// applyAutomationUpdate writes a successful automationUpdatedMsg into
// snap. A behavior instance's Status is the bridge's to report, so a
// local enable only clears a stale "disabled" status; the bridge's own
// event fills in the real one moments later.
func applyAutomationUpdate(snap *snapshot, msg automationUpdatedMsg) {
	if msg.err != nil {
		return
	}
	if msg.kind == automationSmartScene {
		snap.smartScenes = replaced(snap.smartScenes, func(s huesdk.SmartScene) bool { return s.ID == msg.id },
			func(s huesdk.SmartScene) huesdk.SmartScene {
				if msg.on != nil {
					s.State = "inactive"
					if *msg.on {
						s.State = "active"
					}
				}
				if msg.name != "" {
					s.Metadata.Name = msg.name
				}
				return s
			})
		return
	}
	snap.behaviorInstances = replaced(snap.behaviorInstances, func(b huesdk.BehaviorInstance) bool { return b.ID == msg.id },
		func(b huesdk.BehaviorInstance) huesdk.BehaviorInstance {
			if msg.on != nil {
				b.Enabled = *msg.on
				if b.Enabled && b.Status == "disabled" {
					b.Status = ""
				}
			}
			if msg.name != "" {
				b.Metadata.Name = msg.name
			}
			return b
		})
}

// mergeAutomationEvent folds a behavior_instance or smart_scene
// eventstream delta into snap.
func mergeAutomationEvent(snap *snapshot, res huesdk.ResourceEvent) {
	switch res.RType {
	case "behavior_instance":
		var delta struct {
			Enabled   *bool   `json:"enabled"`
			Status    *string `json:"status"`
			LastError *string `json:"last_error"`
		}
		if res.Decode(&delta) != nil {
			return
		}
		snap.behaviorInstances = replaced(snap.behaviorInstances, func(b huesdk.BehaviorInstance) bool { return b.ID == res.ID },
			func(b huesdk.BehaviorInstance) huesdk.BehaviorInstance {
				if delta.Enabled != nil {
					b.Enabled = *delta.Enabled
				}
				if delta.Status != nil {
					b.Status = *delta.Status
				}
				if delta.LastError != nil {
					b.LastError = *delta.LastError
				}
				return b
			})
	case "smart_scene":
		var delta struct {
			State *string `json:"state"`
		}
		if res.Decode(&delta) != nil || delta.State == nil {
			return
		}
		snap.smartScenes = replaced(snap.smartScenes, func(s huesdk.SmartScene) bool { return s.ID == res.ID },
			func(s huesdk.SmartScene) huesdk.SmartScene { s.State = *delta.State; return s })
	}
}

// -- info & detail --

func findBehavior(snap snapshot, id string) (huesdk.BehaviorInstance, bool) {
	for _, b := range snap.behaviorInstances {
		if b.ID == id {
			return b, true
		}
	}
	return huesdk.BehaviorInstance{}, false
}

func findSmartScene(snap snapshot, id string) (huesdk.SmartScene, bool) {
	for _, s := range snap.smartScenes {
		if s.ID == id {
			return s, true
		}
	}
	return huesdk.SmartScene{}, false
}

// automationFields is the detail shared by the info view and the detail
// page: everything worth knowing about an automation beyond its row.
func automationFields(snap snapshot, r automationRow) [][2]string {
	fields := [][2]string{{"Type", r.kind.label()}, {"State", r.state}}
	if r.kind == automationSmartScene {
		fields = append(fields, [2]string{"Room/zone", r.source})
		if s, ok := findSmartScene(snap, r.id); ok {
			for _, line := range scheduleSummary(snap, s.WeekTimeslots) {
				fields = append(fields, [2]string{"Schedule", line})
			}
		}
		return fields
	}
	fields = append(fields, [2]string{"Script", r.source})
	if b, ok := findBehavior(snap, r.id); ok {
		if b.LastError != "" {
			fields = append(fields, [2]string{"Last error", b.LastError})
		}
		fields = append(fields, [2]string{"Config", compactJSON(b.Configuration, 60)})
	}
	return fields
}

// compactJSON renders raw JSON on one line, cut to at most limit runes.
func compactJSON(raw json.RawMessage, limit int) string {
	if len(raw) == 0 {
		return "—"
	}
	var buf bytes.Buffer
	if json.Compact(&buf, raw) != nil {
		return "(invalid JSON)"
	}
	s := []rune(buf.String())
	if len(s) > limit {
		return string(s[:limit-1]) + "…"
	}
	return string(s)
}

var weekdayOrder = []string{"monday", "tuesday", "wednesday", "thursday", "friday", "saturday", "sunday"}

// scheduleSummary renders each day group as one line, e.g.
// "Mon-Fri: 07:00 Energize, sunset Relax".
func scheduleSummary(snap snapshot, groups []huesdk.SmartSceneDayTimeslots) []string {
	sceneName := make(map[string]string, len(snap.scenes))
	for _, s := range snap.scenes {
		sceneName[s.ID] = s.Metadata.Name
	}
	lines := make([]string, 0, len(groups))
	for _, g := range groups {
		slots := make([]string, len(g.Timeslots))
		for i, ts := range g.Timeslots {
			slots[i] = timePointText(ts.StartTime) + " " + valueOr(sceneName[ts.Target.RID], ts.Target.RID)
		}
		lines = append(lines, daysText(g.Recurrence)+": "+strings.Join(slots, ", "))
	}
	if len(lines) == 0 {
		lines = append(lines, "—")
	}
	return lines
}

func timePointText(tp huesdk.SmartSceneTimePoint) string {
	if tp.Kind == "sunset" || tp.Time == nil {
		return "sunset"
	}
	return fmt.Sprintf("%02d:%02d", tp.Time.Hour, tp.Time.Minute)
}

// daysText abbreviates a weekday list, collapsing consecutive runs:
// [monday..friday] → "Mon-Fri", every day → "Every day".
func daysText(days []string) string {
	set := map[string]bool{}
	for _, d := range days {
		set[d] = true
	}
	if len(set) == 7 {
		return "Every day"
	}
	var parts []string
	for i := 0; i < len(weekdayOrder); i++ {
		if !set[weekdayOrder[i]] {
			continue
		}
		j := i
		for j+1 < len(weekdayOrder) && set[weekdayOrder[j+1]] {
			j++
		}
		part := dayAbbrev(weekdayOrder[i])
		if j-i >= 2 {
			part += "-" + dayAbbrev(weekdayOrder[j])
		} else if j == i+1 {
			part += ", " + dayAbbrev(weekdayOrder[j])
		}
		parts = append(parts, part)
		i = j
	}
	if len(parts) == 0 {
		return "No days"
	}
	return strings.Join(parts, ", ")
}

func dayAbbrev(day string) string {
	if len(day) < 3 {
		return day
	}
	return strings.ToUpper(day[:1]) + day[1:3]
}

func openAutomationInfo(snap snapshot, r automationRow) tea.Cmd {
	fields := append([][2]string{{"ID", r.id}}, automationFields(snap, r)...)
	return push(&infoPage{title: "Automations › " + r.name + " (info)", fields: fields})
}

// automationDetailPage shows one automation and switches it on/off or
// renames it. Like sensorDetailPage it holds only the row's identity and
// rebuilds from every snapshot it's handed.
type automationDetailPage struct {
	client *huesdk.Client
	snap   snapshot
	row    automationRow

	renaming  bool
	nameInput textinput.Model

	busy    bool
	message string
}

func newAutomationDetailPage(client *huesdk.Client, snap snapshot, row automationRow) *automationDetailPage {
	return &automationDetailPage{client: client, snap: snap, row: row}
}

func (p *automationDetailPage) Title() string { return "Automations › " + p.row.name }

func (p *automationDetailPage) Update(msg tea.Msg) (page, tea.Cmd) {
	switch msg := msg.(type) {
	case snapshotLoadedMsg:
		p.snap = msg.snap
		for _, r := range buildAutomationRows(msg.snap) {
			if r.kind == p.row.kind && r.id == p.row.id {
				p.row = r
			}
		}
		return p, nil

	case automationUpdatedMsg:
		if msg.id == p.row.id {
			p.busy = false
			p.message = resultText(msg.err, "")
		}
		return p, nil

	case tea.KeyPressMsg:
		if p.renaming {
			return p.handleRenameKey(msg)
		}
		switch msg.String() {
		case "esc":
			return p, pop
		case "space":
			if p.busy {
				return p, nil
			}
			p.busy, p.message = true, ""
			return p, toggleAutomationCmd(p.client, p.row.kind, p.row.id, !p.row.on)
		case "e":
			if p.row.kind == automationSmartScene {
				return p, openScheduleEditor(p.client, p.snap, p.row.id)
			}
			return p, openConfigEditor(p.client, p.snap, p.row.id)
		case "r":
			p.renaming = true
			p.message = ""
			p.nameInput = newNameInput("Name", p.row.name)
			p.nameInput.CursorEnd()
			p.nameInput.Focus()
			return p, textinput.Blink
		}
	}
	return p, nil
}

func (p *automationDetailPage) handleRenameKey(msg tea.KeyPressMsg) (page, tea.Cmd) {
	switch msg.String() {
	case "esc":
		p.renaming = false
		return p, nil
	case "enter":
		name := strings.TrimSpace(p.nameInput.Value())
		p.renaming = false
		if name == "" || name == p.row.name {
			return p, nil
		}
		p.busy = true
		return p, renameAutomationCmd(p.client, p.row.kind, p.row.id, name)
	}
	var cmd tea.Cmd
	p.nameInput, cmd = p.nameInput.Update(msg)
	return p, cmd
}

func (p *automationDetailPage) activeInput() *textinput.Model {
	if p.renaming {
		return &p.nameInput
	}
	return nil
}

func (p *automationDetailPage) View() string {
	var b strings.Builder
	if p.renaming {
		b.WriteString("Name:  " + p.nameInput.View() + "\n\n")
	}
	for _, f := range automationFields(p.snap, p.row) {
		fmt.Fprintf(&b, "%-12s%s\n", f[0]+":", f[1])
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

func (p *automationDetailPage) helpLine() string {
	if p.row.kind == automationSmartScene {
		return "space start/stop · e edit schedule · r rename · esc back"
	}
	return "space enable/disable · e edit configuration · r rename · esc back"
}
