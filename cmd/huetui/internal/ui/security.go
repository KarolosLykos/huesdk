package ui

import (
	"context"
	"fmt"
	"strings"

	"charm.land/bubbles/v2/table"
	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"github.com/karoloslykos/huesdk"
)

// buildAreaMotionRows lists the Hue Secure area-motion services -- the
// combined motion readings a motion area produces -- as sensorRows, so
// they share the Sensors category's enable/sensitivity plumbing.
func buildAreaMotionRows(snap snapshot) []sensorRow {
	areaName := map[string]string{}
	for _, a := range snap.motionAreas {
		for _, svc := range a.Services {
			areaName[svc.RID] = a.Name
		}
	}
	reading := func(valid, motion bool, rep *struct {
		Changed string `json:"changed"`
		Motion  bool   `json:"motion"`
	}) (string, string) {
		if rep != nil {
			return motionText(rep.Motion), rep.Changed
		}
		if valid {
			return motionText(motion), ""
		}
		return "—", ""
	}

	var rows []sensorRow
	for _, s := range snap.securityAreas {
		r := sensorRow{kind: sensorSecurityArea, id: s.ID, name: valueOr(areaName[s.ID], s.ID), enabled: s.Enabled, sensitivity: s.Sensitivity}
		r.reading, r.changed = reading(s.Motion.MotionValid, s.Motion.Motion, s.Motion.Report)
		rows = append(rows, r)
	}
	for _, c := range snap.convenienceAreas {
		r := sensorRow{kind: sensorConvenienceArea, id: c.ID, name: valueOr(areaName[c.ID], c.ID), enabled: c.Enabled, sensitivity: c.Sensitivity}
		r.reading, r.changed = reading(c.Motion.MotionValid, c.Motion.Motion, c.Motion.Report)
		rows = append(rows, r)
	}
	return rows
}

// securityRow is one row of the Security table: either a motion area
// itself, or one of the area-motion services it produces (listed
// indented under it).
type securityRow struct {
	area    *huesdk.MotionAreaConfiguration
	service *sensorRow
}

func buildSecurityRows(snap snapshot) []securityRow {
	services := map[string]sensorRow{}
	for _, r := range buildAreaMotionRows(snap) {
		services[r.id] = r
	}
	var rows []securityRow
	listed := map[string]bool{}
	for i := range snap.motionAreas {
		a := &snap.motionAreas[i]
		rows = append(rows, securityRow{area: a})
		for _, svc := range a.Services {
			if r, ok := services[svc.RID]; ok {
				rows = append(rows, securityRow{service: &r})
				listed[r.id] = true
			}
		}
	}
	// Services whose area isn't in the snapshot still get a row.
	for _, r := range buildAreaMotionRows(snap) {
		if !listed[r.id] {
			rows = append(rows, securityRow{service: &r})
		}
	}
	return rows
}

func securityTableRows(snap snapshot, rows []securityRow) []table.Row {
	group := ownerNames(snap)
	out := make([]table.Row, len(rows))
	for i, r := range rows {
		if a := r.area; a != nil {
			out[i] = table.Row{iconSecurity + " " + a.Name, "Area · " + group(a.Group), humanize(valueOr(a.Health, "—")), yesNo(a.Enabled)}
			continue
		}
		s := r.service
		out[i] = table.Row{"  ↳ " + s.kind.label(), "", s.reading, yesNo(s.enabled)}
	}
	return out
}

// -- mutations --

// motionAreaSavedMsg reports a motion area create (id == "") or update.
type motionAreaSavedMsg struct {
	id     string
	name   string
	update huesdk.MotionAreaConfigurationUpdate
	err    error
}

func createMotionAreaCmd(client *huesdk.Client, body huesdk.MotionAreaConfigurationCreate) tea.Cmd {
	return func() tea.Msg {
		_, err := client.CreateMotionAreaConfiguration(context.Background(), body)
		return motionAreaSavedMsg{name: body.Name, err: err}
	}
}

func updateMotionAreaCmd(client *huesdk.Client, id string, update huesdk.MotionAreaConfigurationUpdate) tea.Cmd {
	return func() tea.Msg {
		_, err := client.UpdateMotionAreaConfiguration(context.Background(), id, update)
		return motionAreaSavedMsg{id: id, update: update, err: err}
	}
}

func applyMotionAreaSaved(snap *snapshot, msg motionAreaSavedMsg) {
	if msg.err != nil || msg.id == "" {
		return
	}
	u := msg.update
	snap.motionAreas = replaced(snap.motionAreas, func(a huesdk.MotionAreaConfiguration) bool { return a.ID == msg.id },
		func(a huesdk.MotionAreaConfiguration) huesdk.MotionAreaConfiguration {
			if u.Name != nil {
				a.Name = *u.Name
			}
			if u.Group != nil {
				a.Group = *u.Group
			}
			if u.Enabled != nil {
				a.Enabled = *u.Enabled
			}
			if u.Participants != nil {
				a.Participants = make([]huesdk.MotionAreaParticipant, len(u.Participants))
				for i, p := range u.Participants {
					a.Participants[i].Resource = p.Resource
				}
			}
			return a
		})
}

func mergeMotionAreaEvent(snap *snapshot, res huesdk.ResourceEvent) {
	var delta struct {
		Enabled *bool   `json:"enabled"`
		Health  *string `json:"health"`
		Name    *string `json:"name"`
	}
	if res.Decode(&delta) != nil {
		return
	}
	snap.motionAreas = replaced(snap.motionAreas, func(a huesdk.MotionAreaConfiguration) bool { return a.ID == res.ID },
		func(a huesdk.MotionAreaConfiguration) huesdk.MotionAreaConfiguration {
			if delta.Enabled != nil {
				a.Enabled = *delta.Enabled
			}
			if delta.Health != nil {
				a.Health = *delta.Health
			}
			if delta.Name != nil {
				a.Name = *delta.Name
			}
			return a
		})
}

// -- cameras and rooms an area can use --

// cameraChoice is a motion_area_candidate, named after its device.
type cameraChoice struct {
	candidateID string
	deviceID    string
	name        string
}

func cameraChoices(snap snapshot) []cameraChoice {
	name := ownerNames(snap)
	out := make([]cameraChoice, 0, len(snap.motionCandidates))
	for _, c := range snap.motionCandidates {
		out = append(out, cameraChoice{candidateID: c.ID, deviceID: c.Owner.RID, name: name(c.Owner)})
	}
	return out
}

// participantRef is how a picked camera is referenced when creating or
// editing an area. huesdk documents a motion_area_candidate as the thing
// "referenced as a MotionAreaParticipant", so the candidate itself is
// sent. Not yet verified against a real Hue Secure setup.
func participantRef(c cameraChoice) huesdk.MotionAreaParticipantRef {
	return huesdk.MotionAreaParticipantRef{Resource: huesdk.ResourceRef{RID: c.candidateID, RType: "motion_area_candidate"}}
}

// isParticipant reports whether c is already in area -- matched by
// either the candidate's own ID or its device's, since which one an
// existing participant references isn't confirmed.
func isParticipant(c cameraChoice, area huesdk.MotionAreaConfiguration) bool {
	for _, p := range area.Participants {
		if p.Resource.RID == c.candidateID || p.Resource.RID == c.deviceID {
			return true
		}
	}
	return false
}

// groupChoice is a room or zone an area can belong to.
type groupChoice struct {
	ref   huesdk.ResourceRef
	label string
}

func groupChoices(snap snapshot) []groupChoice {
	var out []groupChoice
	for _, r := range snap.rooms {
		out = append(out, groupChoice{huesdk.ResourceRef{RID: r.ID, RType: "room"}, iconRoom + " " + r.Metadata.Name})
	}
	for _, z := range snap.zones {
		out = append(out, groupChoice{huesdk.ResourceRef{RID: z.ID, RType: "zone"}, iconZone + " " + z.Metadata.Name})
	}
	return out
}

func groupIndex(groups []groupChoice, ref huesdk.ResourceRef) int {
	for i, g := range groups {
		if g.ref.RID == ref.RID {
			return i
		}
	}
	return -1
}

// cameraPicker is a multi-select over cameraChoices.
type cameraPicker struct {
	options  []cameraChoice
	selected map[string]bool // by candidate ID
	cursor   int
}

func (cp *cameraPicker) handleKey(k string) {
	switch k {
	case "up", "k":
		cp.cursor = max(0, cp.cursor-1)
	case "down", "j":
		cp.cursor = min(len(cp.options)-1, cp.cursor+1)
	case "space":
		if len(cp.options) > 0 {
			id := cp.options[cp.cursor].candidateID
			cp.selected[id] = !cp.selected[id]
		}
	}
}

func (cp cameraPicker) refs() []huesdk.MotionAreaParticipantRef {
	var out []huesdk.MotionAreaParticipantRef
	for _, o := range cp.options {
		if cp.selected[o.candidateID] {
			out = append(out, participantRef(o))
		}
	}
	return out
}

func (cp cameraPicker) view() string {
	if len(cp.options) == 0 {
		return "No cameras on this bridge can join a motion area.\n"
	}
	var b strings.Builder
	for i, o := range cp.options {
		cursor, check := "  ", "[ ]"
		if i == cp.cursor {
			cursor = "▸ "
		}
		if cp.selected[o.candidateID] {
			check = "[x]"
		}
		fmt.Fprintf(&b, "%s%s %s\n", cursor, check, o.name)
	}
	return b.String()
}

// -- create --

// motionAreaCreatePage makes a new motion area: name, room/zone, cameras.
type motionAreaCreatePage struct {
	client    *huesdk.Client
	step      int // 0 name, 1 room/zone, 2 cameras
	nameInput textinput.Model
	groups    []groupChoice
	groupIdx  int
	cameras   cameraPicker

	saving  bool
	message string
}

func newMotionAreaCreatePage(client *huesdk.Client, snap snapshot) *motionAreaCreatePage {
	p := &motionAreaCreatePage{
		client: client, nameInput: newNameInput("Area name", ""), groups: groupChoices(snap),
		cameras: cameraPicker{options: cameraChoices(snap), selected: map[string]bool{}},
	}
	p.nameInput.Focus()
	return p
}

func (p *motionAreaCreatePage) Title() string { return "Security › New motion area" }

func (p *motionAreaCreatePage) Update(msg tea.Msg) (page, tea.Cmd) {
	switch msg := msg.(type) {
	case motionAreaSavedMsg:
		p.saving = false
		if msg.err != nil {
			p.message = errorStyle.Render("create failed: " + msg.err.Error())
			return p, nil
		}
		return p, pop

	case tea.KeyPressMsg:
		if p.saving {
			return p, nil
		}
		k := msg.String()
		if k == "esc" {
			if p.step == 0 {
				return p, pop
			}
			p.step--
			if p.step == 0 {
				p.nameInput.Focus()
			}
			return p, nil
		}
		p.message = ""
		switch p.step {
		case 0:
			if k == "enter" {
				if strings.TrimSpace(p.nameInput.Value()) == "" {
					return p, nil
				}
				if len(p.groups) == 0 {
					p.message = errorStyle.Render("make a room or zone first")
					return p, nil
				}
				p.step = 1
				p.nameInput.Blur()
				return p, nil
			}
			var cmd tea.Cmd
			p.nameInput, cmd = p.nameInput.Update(msg)
			return p, cmd
		case 1:
			switch k {
			case "up", "k":
				p.groupIdx = max(0, p.groupIdx-1)
			case "down", "j":
				p.groupIdx = min(len(p.groups)-1, p.groupIdx+1)
			case "enter":
				p.step = 2
			}
		case 2:
			if k == "enter" {
				refs := p.cameras.refs()
				if len(refs) == 0 {
					p.message = errorStyle.Render("select at least one camera")
					return p, nil
				}
				on := true
				p.saving = true
				return p, createMotionAreaCmd(p.client, huesdk.MotionAreaConfigurationCreate{
					Name: strings.TrimSpace(p.nameInput.Value()), Group: p.groups[p.groupIdx].ref,
					Participants: refs, Enabled: &on,
				})
			}
			p.cameras.handleKey(k)
		}
	}
	return p, nil
}

func (p *motionAreaCreatePage) activeInput() *textinput.Model {
	if p.step == 0 && !p.saving {
		return &p.nameInput
	}
	return nil
}

func (p *motionAreaCreatePage) View() string {
	var b strings.Builder
	name := strings.TrimSpace(p.nameInput.Value())
	switch p.step {
	case 0:
		b.WriteString("Name:  " + p.nameInput.View() + "\n")
	case 1:
		fmt.Fprintf(&b, "%s\n\nRoom or zone:\n\n", name)
		for i, g := range p.groups {
			cursor := "  "
			if i == p.groupIdx {
				cursor = "▸ "
			}
			b.WriteString(cursor + g.label + "\n")
		}
	case 2:
		fmt.Fprintf(&b, "%s · %s\n\nCameras:\n\n", name, p.groups[p.groupIdx].label)
		b.WriteString(p.cameras.view())
	}
	if p.saving {
		b.WriteString("\ncreating...\n")
	}
	if p.message != "" {
		fmt.Fprintf(&b, "\n%s\n", p.message)
	}
	help := []string{"enter continue · esc cancel", "↑/↓ move · enter continue · esc back", "↑/↓ move · space select · enter create · esc back"}[p.step]
	b.WriteString("\n" + helpStyle.Render(help))
	return b.String()
}

// -- detail --

// motionAreaDetailPage edits an existing area: rename (r), room/zone
// (←/→ on its row), enabled (space), cameras (enter on its row).
type motionAreaDetailPage struct {
	client *huesdk.Client
	snap   snapshot
	area   huesdk.MotionAreaConfiguration
	focus  int // 0 room/zone, 1 cameras

	renaming  bool
	nameInput textinput.Model
	picking   bool
	cameras   cameraPicker

	busy    bool
	message string
}

func newMotionAreaDetailPage(client *huesdk.Client, snap snapshot, area huesdk.MotionAreaConfiguration) *motionAreaDetailPage {
	return &motionAreaDetailPage{client: client, snap: snap, area: area}
}

func (p *motionAreaDetailPage) Title() string { return "Security › " + p.area.Name }

func (p *motionAreaDetailPage) send(u huesdk.MotionAreaConfigurationUpdate) tea.Cmd {
	p.busy, p.message = true, ""
	return updateMotionAreaCmd(p.client, p.area.ID, u)
}

func (p *motionAreaDetailPage) Update(msg tea.Msg) (page, tea.Cmd) {
	switch msg := msg.(type) {
	case snapshotLoadedMsg:
		p.snap = msg.snap
		for _, a := range msg.snap.motionAreas {
			if a.ID == p.area.ID {
				p.area = a
			}
		}
		return p, nil

	case motionAreaSavedMsg:
		if msg.id == p.area.ID {
			p.busy = false
			p.message = resultText(msg.err, "")
		}
		return p, nil

	case tea.KeyPressMsg:
		if p.busy {
			return p, nil
		}
		if p.renaming {
			return p.handleRenameKey(msg)
		}
		if p.picking {
			return p.handlePickKey(msg)
		}
		return p.handleKey(msg)
	}
	return p, nil
}

func (p *motionAreaDetailPage) handleKey(msg tea.KeyPressMsg) (page, tea.Cmd) {
	switch msg.String() {
	case "esc":
		return p, pop
	case "up", "k":
		p.focus = 0
	case "down", "j":
		p.focus = 1
	case "space":
		on := !p.area.Enabled
		return p, p.send(huesdk.MotionAreaConfigurationUpdate{Enabled: &on})
	case "r":
		p.renaming = true
		p.nameInput = newNameInput("Area name", p.area.Name)
		p.nameInput.CursorEnd()
		p.nameInput.Focus()
		return p, textinput.Blink
	case "left", "right":
		if p.focus == 0 {
			groups := groupChoices(p.snap)
			if len(groups) == 0 {
				return p, nil
			}
			step := 1
			if msg.String() == "left" {
				step = len(groups) - 1
			}
			next := groups[(max(groupIndex(groups, p.area.Group), 0)+step)%len(groups)].ref
			return p, p.send(huesdk.MotionAreaConfigurationUpdate{Group: &next})
		}
	case "enter":
		if p.focus == 1 {
			p.cameras = cameraPicker{options: cameraChoices(p.snap), selected: map[string]bool{}}
			for _, c := range p.cameras.options {
				p.cameras.selected[c.candidateID] = isParticipant(c, p.area)
			}
			p.picking = true
		}
	}
	return p, nil
}

func (p *motionAreaDetailPage) handleRenameKey(msg tea.KeyPressMsg) (page, tea.Cmd) {
	switch msg.String() {
	case "esc":
		p.renaming = false
		return p, nil
	case "enter":
		p.renaming = false
		name := strings.TrimSpace(p.nameInput.Value())
		if name == "" || name == p.area.Name {
			return p, nil
		}
		return p, p.send(huesdk.MotionAreaConfigurationUpdate{Name: &name})
	}
	var cmd tea.Cmd
	p.nameInput, cmd = p.nameInput.Update(msg)
	return p, cmd
}

func (p *motionAreaDetailPage) handlePickKey(msg tea.KeyPressMsg) (page, tea.Cmd) {
	switch msg.String() {
	case "esc":
		p.picking = false
	case "enter":
		refs := p.cameras.refs()
		if len(refs) == 0 {
			p.message = errorStyle.Render("an area needs at least one camera")
			return p, nil
		}
		p.picking = false
		return p, p.send(huesdk.MotionAreaConfigurationUpdate{Participants: refs})
	default:
		p.message = ""
		p.cameras.handleKey(msg.String())
	}
	return p, nil
}

func (p *motionAreaDetailPage) activeInput() *textinput.Model {
	if p.renaming && !p.busy {
		return &p.nameInput
	}
	return nil
}

func (p *motionAreaDetailPage) View() string {
	var b strings.Builder
	if p.picking {
		b.WriteString("Cameras in this area:\n\n" + p.cameras.view())
		if p.message != "" {
			fmt.Fprintf(&b, "\n%s\n", p.message)
		}
		b.WriteString("\n" + helpStyle.Render("↑/↓ move · space select · enter save · esc cancel"))
		return b.String()
	}
	if p.renaming {
		b.WriteString("Name:  " + p.nameInput.View() + "\n\n")
	}
	marker := func(i int) string {
		if i == p.focus && !p.renaming {
			return "▸ "
		}
		return "  "
	}
	cameraNames := []string{}
	for _, c := range cameraChoices(p.snap) {
		if isParticipant(c, p.area) {
			cameraNames = append(cameraNames, c.name)
		}
	}
	fmt.Fprintf(&b, "  %-12s%s\n", "Enabled:", yesNo(p.area.Enabled))
	fmt.Fprintf(&b, "  %-12s%s\n\n", "Health:", humanize(valueOr(p.area.Health, "—")))
	fmt.Fprintf(&b, "%s%-12s< %s >\n", marker(0), "Room/zone:", ownerNames(p.snap)(p.area.Group))
	fmt.Fprintf(&b, "%s%-12s%s\n", marker(1), "Cameras:", valueOr(strings.Join(cameraNames, ", "), fmt.Sprintf("%d", len(p.area.Participants))))

	if p.busy {
		b.WriteString("\nsending...\n")
	}
	if p.message != "" {
		fmt.Fprintf(&b, "\n%s\n", p.message)
	}
	help := "↑/↓ move · ←/→ room · enter cameras · space on/off · r rename · esc back"
	if p.renaming {
		help = "enter save · esc cancel"
	}
	b.WriteString("\n" + helpStyle.Render(help))
	return b.String()
}

func openSecurityInfo(snap snapshot, r securityRow) tea.Cmd {
	if r.service != nil {
		return openSensorInfo(*r.service)
	}
	a := r.area
	fields := [][2]string{
		{"ID", a.ID},
		{"Room/zone", ownerNames(snap)(a.Group)},
		{"Enabled", yesNo(a.Enabled)},
		{"Health", humanize(valueOr(a.Health, "—"))},
		{"Cameras", fmt.Sprintf("%d", len(a.Participants))},
	}
	for _, p := range a.Participants {
		fields = append(fields, [2]string{"Camera", p.Resource.RID + "  " + humanize(valueOr(p.Status.Health, "—"))})
	}
	return push(&infoPage{title: "Security › " + a.Name + " (info)", fields: fields})
}
