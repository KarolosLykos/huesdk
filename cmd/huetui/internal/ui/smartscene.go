package ui

import (
	"context"
	"fmt"
	"strings"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/karoloslykos/huesdk"
)

// smartSceneSavedMsg reports a smart scene create (id == "") or a
// schedule edit.
type smartSceneSavedMsg struct {
	id       string
	name     string
	schedule []huesdk.SmartSceneDayTimeslots
	err      error
}

func saveSmartSceneCmd(client *huesdk.Client, id, name string, group huesdk.ResourceRef, schedule []huesdk.SmartSceneDayTimeslots) tea.Cmd {
	return func() tea.Msg {
		ctx := context.Background()
		var err error
		if id == "" {
			_, err = client.CreateSmartScene(ctx, huesdk.SmartSceneCreate{
				Metadata: huesdk.SceneMetadata{Name: name}, Group: group, WeekTimeslots: schedule,
			})
		} else {
			_, err = client.UpdateSmartScene(ctx, id, huesdk.SmartSceneUpdate{WeekTimeslots: schedule})
		}
		return smartSceneSavedMsg{id: id, name: name, schedule: schedule, err: err}
	}
}

func applySmartSceneSaved(snap *snapshot, msg smartSceneSavedMsg) {
	if msg.err != nil || msg.id == "" {
		return
	}
	snap.smartScenes = replaced(snap.smartScenes, func(s huesdk.SmartScene) bool { return s.ID == msg.id },
		func(s huesdk.SmartScene) huesdk.SmartScene { s.WeekTimeslots = msg.schedule; return s })
}

// copySchedule deep-copies a schedule, so editing it never reaches back
// into the snapshot's smart scene through shared slices or pointers.
func copySchedule(in []huesdk.SmartSceneDayTimeslots) []huesdk.SmartSceneDayTimeslots {
	out := make([]huesdk.SmartSceneDayTimeslots, len(in))
	for i, g := range in {
		out[i].Recurrence = append([]string(nil), g.Recurrence...)
		out[i].Timeslots = make([]huesdk.SmartSceneTimeslot, len(g.Timeslots))
		for j, ts := range g.Timeslots {
			if ts.StartTime.Time != nil {
				t := *ts.StartTime.Time
				ts.StartTime.Time = &t
			}
			out[i].Timeslots[j] = ts
		}
	}
	return out
}

// validateSchedule checks what the bridge would otherwise reject with a
// less helpful error: at least one set of days, each with at least one
// day and one start time, and no day in two sets.
func validateSchedule(schedule []huesdk.SmartSceneDayTimeslots) error {
	if len(schedule) == 0 {
		return fmt.Errorf("add at least one set of days")
	}
	seen := map[string]bool{}
	for i, g := range schedule {
		if len(g.Recurrence) == 0 {
			return fmt.Errorf("set %d has no days selected", i+1)
		}
		if len(g.Timeslots) == 0 {
			return fmt.Errorf("set %d (%s) has no start times", i+1, daysText(g.Recurrence))
		}
		for _, d := range g.Recurrence {
			if seen[d] {
				return fmt.Errorf("%s is in more than one set", dayAbbrev(d))
			}
			seen[d] = true
		}
	}
	return nil
}

// -- schedule editor --

// editorRowKind is what one line of the schedule editor is.
type editorRowKind int

const (
	rowDays editorRowKind = iota
	rowSlot
	rowAddSlot
	rowAddGroup
)

type editorRow struct {
	kind  editorRowKind
	group int
	slot  int
}

// slotDraft is the timeslot being edited in the editor's slot mode.
type slotDraft struct {
	sunset   bool
	minutes  int // since midnight, for a "time" start
	sceneIdx int
	focus    int // 0 = start, 1 = scene
}

// scheduleEditorPage edits a smart scene's weekly schedule: sets of
// weekdays, each with a list of start times (a clock time or sunset)
// and the scene to switch to then. It's used both to create a smart
// scene (id == "") and to edit one; nothing is sent until "s".
type scheduleEditorPage struct {
	client   *huesdk.Client
	id       string
	name     string
	group    huesdk.ResourceRef
	groupLbl string
	scenes   []huesdk.Scene // the scenes a timeslot can pick: the group's own

	schedule []huesdk.SmartSceneDayTimeslots
	focus    int
	dayCur   int

	editing *slotDraft
	editRow editorRow
	height  int

	saving  bool
	message string
}

func newScheduleEditorPage(client *huesdk.Client, id, name string, group huesdk.ResourceRef, groupLbl string, scenes []huesdk.Scene, schedule []huesdk.SmartSceneDayTimeslots) *scheduleEditorPage {
	p := &scheduleEditorPage{
		client: client, id: id, name: name, group: group, groupLbl: groupLbl,
		scenes: scenes, schedule: copySchedule(schedule),
	}
	if len(p.schedule) == 0 {
		p.schedule = []huesdk.SmartSceneDayTimeslots{{Recurrence: append([]string(nil), weekdayOrder...)}}
	}
	return p
}

func (p *scheduleEditorPage) Title() string {
	if p.id == "" {
		return "Automations › New smart scene"
	}
	return "Automations › " + p.name + " › Schedule"
}

func (p *scheduleEditorPage) rows() []editorRow {
	var rows []editorRow
	for gi, g := range p.schedule {
		rows = append(rows, editorRow{kind: rowDays, group: gi})
		for si := range g.Timeslots {
			rows = append(rows, editorRow{kind: rowSlot, group: gi, slot: si})
		}
		rows = append(rows, editorRow{kind: rowAddSlot, group: gi})
	}
	return append(rows, editorRow{kind: rowAddGroup})
}

func (p *scheduleEditorPage) Update(msg tea.Msg) (page, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		p.height = msg.Height
		return p, nil

	case smartSceneSavedMsg:
		p.saving = false
		if msg.err != nil {
			p.message = errorStyle.Render("save failed: " + msg.err.Error())
			return p, nil
		}
		return p, pop

	case tea.KeyPressMsg:
		if p.saving {
			return p, nil
		}
		if p.editing != nil {
			return p.handleSlotKey(msg)
		}
		return p.handleKey(msg)
	}
	return p, nil
}

func (p *scheduleEditorPage) handleKey(msg tea.KeyPressMsg) (page, tea.Cmd) {
	rows := p.rows()
	p.focus = min(p.focus, len(rows)-1)
	row := rows[p.focus]

	switch msg.String() {
	case "esc":
		return p, pop
	case "up", "k":
		if p.focus > 0 {
			p.focus--
		}
		return p, nil
	case "down", "j":
		if p.focus < len(rows)-1 {
			p.focus++
		}
		return p, nil
	case "s":
		if err := validateSchedule(p.schedule); err != nil {
			p.message = errorStyle.Render(err.Error())
			return p, nil
		}
		p.saving, p.message = true, ""
		return p, saveSmartSceneCmd(p.client, p.id, p.name, p.group, copySchedule(p.schedule))
	}
	p.message = ""

	switch row.kind {
	case rowDays:
		g := &p.schedule[row.group]
		switch msg.String() {
		case "left", "h":
			p.dayCur = (p.dayCur + 6) % 7
		case "right", "l":
			p.dayCur = (p.dayCur + 1) % 7
		case "space":
			g.Recurrence = toggleDay(g.Recurrence, weekdayOrder[p.dayCur])
		case "d":
			p.schedule = append(p.schedule[:row.group:row.group], p.schedule[row.group+1:]...)
		}
	case rowSlot:
		switch msg.String() {
		case "enter":
			p.startEditing(row)
		case "d":
			g := &p.schedule[row.group]
			g.Timeslots = append(g.Timeslots[:row.slot:row.slot], g.Timeslots[row.slot+1:]...)
		}
	case rowAddSlot:
		if msg.String() == "enter" {
			if len(p.scenes) == 0 {
				p.message = errorStyle.Render("this room/zone has no scenes to schedule")
				return p, nil
			}
			g := &p.schedule[row.group]
			g.Timeslots = append(g.Timeslots, p.newSlot(g.Timeslots))
			p.startEditing(editorRow{kind: rowSlot, group: row.group, slot: len(g.Timeslots) - 1})
			p.focus++ // the new slot now sits where "+ add time" was
		}
	case rowAddGroup:
		if msg.String() == "enter" {
			p.schedule = append(p.schedule, huesdk.SmartSceneDayTimeslots{})
		}
	}
	return p, nil
}

// newSlot proposes a timeslot an hour after the set's last clock time
// (or 08:00), showing the first scene.
func (p *scheduleEditorPage) newSlot(existing []huesdk.SmartSceneTimeslot) huesdk.SmartSceneTimeslot {
	minutes := 8 * 60
	for _, ts := range existing {
		if ts.StartTime.Kind == "time" && ts.StartTime.Time != nil {
			minutes = min(ts.StartTime.Time.Hour*60+ts.StartTime.Time.Minute+60, 23*60+45)
		}
	}
	return huesdk.SmartSceneTimeslot{
		StartTime: clockPoint(minutes),
		Target:    huesdk.ResourceRef{RID: p.scenes[0].ID, RType: "scene"},
	}
}

func clockPoint(minutes int) huesdk.SmartSceneTimePoint {
	return huesdk.SmartSceneTimePoint{Kind: "time", Time: &huesdk.SmartSceneClockTime{Hour: minutes / 60, Minute: minutes % 60}}
}

func toggleDay(days []string, day string) []string {
	set := map[string]bool{}
	for _, d := range days {
		set[d] = true
	}
	set[day] = !set[day]
	out := []string{}
	for _, d := range weekdayOrder {
		if set[d] {
			out = append(out, d)
		}
	}
	return out
}

func (p *scheduleEditorPage) startEditing(row editorRow) {
	ts := p.schedule[row.group].Timeslots[row.slot]
	d := &slotDraft{sunset: ts.StartTime.Kind == "sunset", minutes: 8 * 60}
	if ts.StartTime.Time != nil {
		d.minutes = ts.StartTime.Time.Hour*60 + ts.StartTime.Time.Minute
	}
	for i, s := range p.scenes {
		if s.ID == ts.Target.RID {
			d.sceneIdx = i
		}
	}
	p.editing, p.editRow = d, row
}

const slotStepMinutes = 15

func (p *scheduleEditorPage) handleSlotKey(msg tea.KeyPressMsg) (page, tea.Cmd) {
	d := p.editing
	switch msg.String() {
	case "esc":
		p.editing = nil
	case "up", "k", "down", "j":
		d.focus = 1 - d.focus
	case "space":
		if d.focus == 0 {
			d.sunset = !d.sunset
		}
	case "left", "right":
		step := 1
		if msg.String() == "left" {
			step = -1
		}
		if d.focus == 0 && !d.sunset {
			d.minutes = (d.minutes + step*slotStepMinutes + 24*60) % (24 * 60)
		} else if d.focus == 1 && len(p.scenes) > 0 {
			d.sceneIdx = (d.sceneIdx + step + len(p.scenes)) % len(p.scenes)
		}
	case "enter":
		ts := &p.schedule[p.editRow.group].Timeslots[p.editRow.slot]
		if d.sunset {
			ts.StartTime = huesdk.SmartSceneTimePoint{Kind: "sunset"}
		} else {
			ts.StartTime = clockPoint(d.minutes)
		}
		if len(p.scenes) > 0 {
			ts.Target = huesdk.ResourceRef{RID: p.scenes[d.sceneIdx].ID, RType: "scene"}
		}
		p.editing = nil
	}
	return p, nil
}

func (p *scheduleEditorPage) sceneName(id string) string {
	for _, s := range p.scenes {
		if s.ID == id {
			return s.Metadata.Name
		}
	}
	return id
}

func (p *scheduleEditorPage) View() string {
	var b strings.Builder
	fmt.Fprintf(&b, "%s · %s\n\n", p.name, p.groupLbl)

	if d := p.editing; d != nil {
		marker := func(i int) string {
			if i == d.focus {
				return "▸ "
			}
			return "  "
		}
		start := fmt.Sprintf("< %02d:%02d >", d.minutes/60, d.minutes%60)
		if d.sunset {
			start = "sunset"
		}
		scene := "—"
		if len(p.scenes) > 0 {
			scene = "< " + p.scenes[d.sceneIdx].Metadata.Name + " >"
		}
		fmt.Fprintf(&b, "%s%-8s%s\n", marker(0), "Start:", start)
		fmt.Fprintf(&b, "%s%-8s%s\n", marker(1), "Scene:", scene)
		b.WriteString("\n" + helpStyle.Render("↑/↓ move · ←/→ change · space time/sunset · enter done · esc cancel"))
		return b.String()
	}

	rows := p.rows()
	budget := 0
	if p.height > 0 {
		// header (2) + blank and help (2), plus the status lines below
		budget = max(1, p.height-pageChromeRows-4)
		if p.saving || p.message != "" {
			budget -= 2
		}
	}
	start, end := scrollWindow(len(rows), p.focus, budget)
	for i := start; i < end; i++ {
		row := rows[i]
		marker := "  "
		if i == p.focus {
			marker = "▸ "
		}
		switch row.kind {
		case rowDays:
			fmt.Fprintf(&b, "%sDays:  %s\n", marker, p.renderDays(p.schedule[row.group].Recurrence, i == p.focus))
		case rowSlot:
			ts := p.schedule[row.group].Timeslots[row.slot]
			fmt.Fprintf(&b, "%s    %-7s %s\n", marker, timePointText(ts.StartTime), p.sceneName(ts.Target.RID))
		case rowAddSlot:
			fmt.Fprintf(&b, "%s    %s\n", marker, helpStyle.Render("+ add a start time"))
		case rowAddGroup:
			fmt.Fprintf(&b, "%s%s\n", marker, helpStyle.Render("+ add another set of days"))
		}
	}

	if p.saving {
		b.WriteString("\nsaving...\n")
	}
	if p.message != "" {
		fmt.Fprintf(&b, "\n%s\n", p.message)
	}
	b.WriteString("\n" + helpStyle.Render(p.helpLine(rows[min(p.focus, len(rows)-1)])))
	return b.String()
}

// renderDays shows all seven days, selected ones capitalized and
// highlighted, and (on the focused row) brackets the day ←/→ is on --
// readable even where the terminal can't show color.
func (p *scheduleEditorPage) renderDays(days []string, focused bool) string {
	set := map[string]bool{}
	for _, d := range days {
		set[d] = true
	}
	parts := make([]string, 7)
	for i, d := range weekdayOrder {
		text := strings.ToLower(dayAbbrev(d))
		style := lipgloss.NewStyle().Foreground(hueMuted)
		if set[d] {
			text = dayAbbrev(d)
			style = lipgloss.NewStyle().Foreground(hueAmber).Bold(true)
		}
		if focused && i == p.dayCur {
			text = "[" + text + "]"
		} else {
			text = " " + text + " "
		}
		parts[i] = style.Render(text)
	}
	return strings.Join(parts, "")
}

func (p *scheduleEditorPage) helpLine(row editorRow) string {
	var parts []string
	switch row.kind {
	case rowDays:
		parts = []string{"←/→ day", "space toggle", "d remove set"}
	case rowSlot:
		parts = []string{"enter edit", "d remove"}
	default:
		parts = []string{"enter add"}
	}
	return strings.Join(append(parts, "s save", "esc discard"), " · ")
}

// -- create: pick a room/zone, then a name, then the editor --

// smartSceneGroup is a room or zone a smart scene can be made for --
// one with at least one scene to schedule.
type smartSceneGroup struct {
	ref    huesdk.ResourceRef
	label  string
	scenes []huesdk.Scene
}

func smartSceneGroups(snap snapshot) []smartSceneGroup {
	byGroup := map[string][]huesdk.Scene{}
	for _, s := range snap.scenes {
		byGroup[s.Group.RID] = append(byGroup[s.Group.RID], s)
	}
	var out []smartSceneGroup
	for _, r := range snap.rooms {
		if sc := byGroup[r.ID]; len(sc) > 0 {
			out = append(out, smartSceneGroup{huesdk.ResourceRef{RID: r.ID, RType: "room"}, iconRoom + " " + r.Metadata.Name, sc})
		}
	}
	for _, z := range snap.zones {
		if sc := byGroup[z.ID]; len(sc) > 0 {
			out = append(out, smartSceneGroup{huesdk.ResourceRef{RID: z.ID, RType: "zone"}, iconZone + " " + z.Metadata.Name, sc})
		}
	}
	return out
}

// smartSceneCreatePage collects a new smart scene's room/zone and name,
// then hands over to the schedule editor, which does the actual create.
type smartSceneCreatePage struct {
	client    *huesdk.Client
	groups    []smartSceneGroup
	step      int // 0 = picking, 1 = naming
	cursor    int
	nameInput textinput.Model
}

func newSmartSceneCreatePage(client *huesdk.Client, groups []smartSceneGroup) *smartSceneCreatePage {
	return &smartSceneCreatePage{client: client, groups: groups, nameInput: newNameInput("Smart scene name", "")}
}

func (p *smartSceneCreatePage) Title() string { return "Automations › New smart scene" }

func (p *smartSceneCreatePage) Update(msg tea.Msg) (page, tea.Cmd) {
	key, ok := msg.(tea.KeyPressMsg)
	if !ok {
		return p, nil
	}
	if p.step == 0 {
		switch key.String() {
		case "esc":
			return p, pop
		case "up", "k":
			if p.cursor > 0 {
				p.cursor--
			}
		case "down", "j":
			if p.cursor < len(p.groups)-1 {
				p.cursor++
			}
		case "enter":
			if len(p.groups) > 0 {
				p.step = 1
				p.nameInput.Focus()
				return p, textinput.Blink
			}
		}
		return p, nil
	}

	switch key.String() {
	case "esc":
		p.step = 0
		p.nameInput.Blur()
		return p, nil
	case "enter":
		name := strings.TrimSpace(p.nameInput.Value())
		if name == "" {
			return p, nil
		}
		g := p.groups[p.cursor]
		editor := newScheduleEditorPage(p.client, "", name, g.ref, g.label, g.scenes, nil)
		return p, tea.Sequence(pop, push(editor))
	}
	var cmd tea.Cmd
	p.nameInput, cmd = p.nameInput.Update(key)
	return p, cmd
}

func (p *smartSceneCreatePage) activeInput() *textinput.Model {
	if p.step == 1 {
		return &p.nameInput
	}
	return nil
}

func (p *smartSceneCreatePage) View() string {
	var b strings.Builder
	if p.step == 0 {
		if len(p.groups) == 0 {
			return "No room or zone has scenes to schedule yet -- make a scene first.\n\n" + helpStyle.Render("esc back")
		}
		b.WriteString("Room or zone:\n\n")
		for i, g := range p.groups {
			cursor := "  "
			if i == p.cursor {
				cursor = "▸ "
			}
			fmt.Fprintf(&b, "%s%s (%s)\n", cursor, g.label, plural(len(g.scenes), "scene"))
		}
		b.WriteString("\n" + helpStyle.Render("↑/↓ move · enter continue · esc cancel"))
		return b.String()
	}
	fmt.Fprintf(&b, "Room/zone: %s\n\nName:  %s\n\n", p.groups[p.cursor].label, p.nameInput.View())
	b.WriteString(helpStyle.Render("enter continue to schedule · esc back"))
	return b.String()
}

// openScheduleEditor opens the editor on an existing smart scene.
func openScheduleEditor(client *huesdk.Client, snap snapshot, id string) tea.Cmd {
	s, ok := findSmartScene(snap, id)
	if !ok {
		return nil
	}
	var scenes []huesdk.Scene
	for _, sc := range snap.scenes {
		if sc.Group.RID == s.Group.RID {
			scenes = append(scenes, sc)
		}
	}
	return push(newScheduleEditorPage(client, s.ID, s.Metadata.Name, s.Group, ownerNames(snap)(s.Group), scenes, s.WeekTimeslots))
}
