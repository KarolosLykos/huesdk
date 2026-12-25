package ui

import (
	"context"
	"fmt"
	"math"
	"strings"

	"charm.land/bubbles/v2/table"
	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"github.com/karoloslykos/huesdk"
)

// entertainmentTypes is every configuration_type the API accepts, in
// the order the type picker cycles through them.
var entertainmentTypes = []string{"screen", "monitor", "music", "3dspace", "other"}

// renderer is an entertainment service that can be placed in an area:
// one per entertainment-capable light, named after its device.
type renderer struct {
	id   string
	name string
}

func renderers(snap snapshot) []renderer {
	name := ownerNames(snap)
	var out []renderer
	for _, e := range snap.entertainments {
		if e.Renderer {
			out = append(out, renderer{id: e.ID, name: name(e.Owner)})
		}
	}
	return out
}

func rendererName(snap snapshot, serviceID string) string {
	for _, r := range renderers(snap) {
		if r.id == serviceID {
			return r.name
		}
	}
	return serviceID
}

func entertainmentTableRows(configs []huesdk.EntertainmentConfiguration) []table.Row {
	rows := make([]table.Row, len(configs))
	for i, c := range configs {
		rows[i] = table.Row{
			iconEntertainment + " " + c.Metadata.Name,
			c.ConfigurationType,
			valueOr(c.Status, "—"),
			fmt.Sprintf("%d", len(c.Locations.ServiceLocations)),
		}
	}
	return rows
}

// defaultPositions spreads n lights evenly from left (-1) to right (1)
// along the front of the area, so a new area works before anyone fine-
// tunes it; a single light goes in the middle.
func defaultPositions(n int) []huesdk.Position {
	out := make([]huesdk.Position, n)
	for i := range out {
		if n > 1 {
			out[i].X = round1(-1 + 2*float64(i)/float64(n-1))
		}
	}
	return out
}

func round1(v float64) float64 { return math.Round(v*10) / 10 }

// locationsFor builds an area's member list for the given services,
// keeping each existing member's positions and giving each new one a
// default spot.
func locationsFor(serviceIDs []string, existing huesdk.EntertainmentLocations) huesdk.EntertainmentLocations {
	kept := map[string]huesdk.EntertainmentServiceLocation{}
	for _, sl := range existing.ServiceLocations {
		kept[sl.Service.RID] = sl
	}
	defaults := defaultPositions(len(serviceIDs))
	out := huesdk.EntertainmentLocations{ServiceLocations: []huesdk.EntertainmentServiceLocation{}}
	for i, id := range serviceIDs {
		if sl, ok := kept[id]; ok {
			out.ServiceLocations = append(out.ServiceLocations, huesdk.EntertainmentServiceLocation{
				Service: sl.Service, Positions: append([]huesdk.Position(nil), sl.Positions...),
			})
			continue
		}
		out.ServiceLocations = append(out.ServiceLocations, huesdk.EntertainmentServiceLocation{
			Service:   huesdk.ResourceRef{RID: id, RType: "entertainment"},
			Positions: []huesdk.Position{defaults[i]},
		})
	}
	return out
}

// copyLocations deep-copies an area's member list for editing.
func copyLocations(in huesdk.EntertainmentLocations) huesdk.EntertainmentLocations {
	out := huesdk.EntertainmentLocations{ServiceLocations: make([]huesdk.EntertainmentServiceLocation, len(in.ServiceLocations))}
	for i, sl := range in.ServiceLocations {
		out.ServiceLocations[i] = huesdk.EntertainmentServiceLocation{
			Service: sl.Service, Positions: append([]huesdk.Position(nil), sl.Positions...),
		}
	}
	return out
}

// -- mutations --

// entertainmentSavedMsg reports a create (id == "") or an update to an
// area's name, type, or members (whichever field is set).
type entertainmentSavedMsg struct {
	id        string
	name      string
	ctype     string
	locations *huesdk.EntertainmentLocations
	err       error
}

func createEntertainmentCmd(client *huesdk.Client, name, ctype string, locations huesdk.EntertainmentLocations) tea.Cmd {
	return func() tea.Msg {
		_, err := client.CreateEntertainmentConfiguration(context.Background(), huesdk.EntertainmentConfigurationCreate{
			Metadata: huesdk.EntertainmentMetadata{Name: name}, ConfigurationType: ctype, Locations: locations,
		})
		return entertainmentSavedMsg{name: name, err: err}
	}
}

func updateEntertainmentCmd(client *huesdk.Client, id string, update huesdk.EntertainmentConfigurationUpdate) tea.Cmd {
	return func() tea.Msg {
		_, err := client.UpdateEntertainmentConfiguration(context.Background(), id, update)
		msg := entertainmentSavedMsg{id: id, ctype: update.ConfigurationType, locations: update.Locations, err: err}
		if update.Metadata != nil {
			msg.name = update.Metadata.Name
		}
		return msg
	}
}

func applyEntertainmentSaved(snap *snapshot, msg entertainmentSavedMsg) {
	if msg.err != nil || msg.id == "" {
		return
	}
	snap.entertainmentConfigs = replaced(snap.entertainmentConfigs,
		func(c huesdk.EntertainmentConfiguration) bool { return c.ID == msg.id },
		func(c huesdk.EntertainmentConfiguration) huesdk.EntertainmentConfiguration {
			if msg.name != "" {
				c.Metadata.Name = msg.name
			}
			if msg.ctype != "" {
				c.ConfigurationType = msg.ctype
			}
			if msg.locations != nil {
				c.Locations = copyLocations(*msg.locations)
			}
			return c
		})
}

func mergeEntertainmentEvent(snap *snapshot, res huesdk.ResourceEvent) {
	var delta struct {
		Status *string `json:"status"`
	}
	if res.Decode(&delta) != nil || delta.Status == nil {
		return
	}
	snap.entertainmentConfigs = replaced(snap.entertainmentConfigs,
		func(c huesdk.EntertainmentConfiguration) bool { return c.ID == res.ID },
		func(c huesdk.EntertainmentConfiguration) huesdk.EntertainmentConfiguration {
			c.Status = *delta.Status
			return c
		})
}

func openEntertainmentInfo(snap snapshot, c huesdk.EntertainmentConfiguration) tea.Cmd {
	fields := [][2]string{
		{"ID", c.ID},
		{"Type", c.ConfigurationType},
		{"Status", valueOr(c.Status, "—")},
		{"Channels", fmt.Sprintf("%d", len(c.Channels))},
		{"Stream proxy", valueOr(c.StreamProxy.Mode, "—")},
	}
	for _, sl := range c.Locations.ServiceLocations {
		fields = append(fields, [2]string{"Light", rendererName(snap, sl.Service.RID) + "  " + positionText(sl.Positions)})
	}
	return push(&infoPage{title: "Entertainment › " + c.Metadata.Name + " (info)", fields: fields})
}

func positionText(ps []huesdk.Position) string {
	if len(ps) == 0 {
		return "—"
	}
	p := ps[0]
	s := fmt.Sprintf("x %+.1f  y %+.1f  z %+.1f", p.X, p.Y, p.Z)
	if len(ps) > 1 {
		s += fmt.Sprintf("  (+%d more)", len(ps)-1)
	}
	return s
}

// -- light picker, shared by create and member editing --

type lightPicker struct {
	options  []renderer
	selected map[string]bool
	cursor   int
}

func newLightPicker(options []renderer, selected []string) lightPicker {
	lp := lightPicker{options: options, selected: map[string]bool{}}
	for _, id := range selected {
		lp.selected[id] = true
	}
	return lp
}

func (lp *lightPicker) handleKey(k string) {
	switch k {
	case "up", "k":
		lp.cursor = max(0, lp.cursor-1)
	case "down", "j":
		lp.cursor = min(len(lp.options)-1, lp.cursor+1)
	case "space":
		if len(lp.options) > 0 {
			id := lp.options[lp.cursor].id
			lp.selected[id] = !lp.selected[id]
		}
	}
}

// chosen returns the selected services in picker order.
func (lp lightPicker) chosen() []string {
	var out []string
	for _, o := range lp.options {
		if lp.selected[o.id] {
			out = append(out, o.id)
		}
	}
	return out
}

func (lp lightPicker) view() string {
	if len(lp.options) == 0 {
		return "No entertainment-capable lights on this bridge.\n"
	}
	var b strings.Builder
	for i, o := range lp.options {
		cursor := "  "
		if i == lp.cursor {
			cursor = "▸ "
		}
		check := "[ ]"
		if lp.selected[o.id] {
			check = "[x]"
		}
		fmt.Fprintf(&b, "%s%s %s\n", cursor, check, o.name)
	}
	return b.String()
}

// -- create --

// entertainmentCreatePage makes a new entertainment area: a name, a
// type, and its lights, each placed at a default position that the
// detail page can refine afterwards.
type entertainmentCreatePage struct {
	client    *huesdk.Client
	step      int // 0 name, 1 type, 2 lights
	nameInput textinput.Model
	typeIdx   int
	picker    lightPicker

	saving  bool
	message string
}

func newEntertainmentCreatePage(client *huesdk.Client, options []renderer) *entertainmentCreatePage {
	p := &entertainmentCreatePage{client: client, nameInput: newNameInput("Area name", ""), picker: newLightPicker(options, nil)}
	p.nameInput.Focus()
	return p
}

func (p *entertainmentCreatePage) Title() string { return "Entertainment › New area" }

func (p *entertainmentCreatePage) Update(msg tea.Msg) (page, tea.Cmd) {
	switch msg := msg.(type) {
	case entertainmentSavedMsg:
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
		switch p.step {
		case 0:
			if k == "enter" {
				if strings.TrimSpace(p.nameInput.Value()) != "" {
					p.step = 1
					p.nameInput.Blur()
				}
				return p, nil
			}
			var cmd tea.Cmd
			p.nameInput, cmd = p.nameInput.Update(msg)
			return p, cmd
		case 1:
			switch k {
			case "left":
				p.typeIdx = (p.typeIdx + len(entertainmentTypes) - 1) % len(entertainmentTypes)
			case "right":
				p.typeIdx = (p.typeIdx + 1) % len(entertainmentTypes)
			case "enter":
				p.step = 2
			}
		case 2:
			if k == "enter" {
				return p, p.submit()
			}
			p.message = ""
			p.picker.handleKey(k)
		}
	}
	return p, nil
}

func (p *entertainmentCreatePage) submit() tea.Cmd {
	chosen := p.picker.chosen()
	if len(chosen) == 0 {
		p.message = errorStyle.Render("select at least one light")
		return nil
	}
	p.saving, p.message = true, ""
	return createEntertainmentCmd(p.client, strings.TrimSpace(p.nameInput.Value()), entertainmentTypes[p.typeIdx],
		locationsFor(chosen, huesdk.EntertainmentLocations{}))
}

func (p *entertainmentCreatePage) activeInput() *textinput.Model {
	if p.step == 0 && !p.saving {
		return &p.nameInput
	}
	return nil
}

func (p *entertainmentCreatePage) View() string {
	var b strings.Builder
	switch p.step {
	case 0:
		b.WriteString("Name:  " + p.nameInput.View() + "\n\n")
		b.WriteString(helpStyle.Render("enter continue · esc cancel"))
		return b.String()
	case 1:
		fmt.Fprintf(&b, "Name:  %s\n\nType:  < %s >\n\n", strings.TrimSpace(p.nameInput.Value()), entertainmentTypes[p.typeIdx])
		b.WriteString(helpStyle.Render("←/→ type · enter continue · esc back"))
		return b.String()
	}
	fmt.Fprintf(&b, "%s · %s\n\nLights:\n\n", strings.TrimSpace(p.nameInput.Value()), entertainmentTypes[p.typeIdx])
	b.WriteString(p.picker.view())
	if p.saving {
		b.WriteString("\ncreating...\n")
	}
	if p.message != "" {
		fmt.Fprintf(&b, "\n%s\n", p.message)
	}
	b.WriteString("\n" + helpStyle.Render("↑/↓ move · space select · enter create · esc back"))
	return b.String()
}

// -- detail --

type entertainmentMode int

const (
	modeBrowse entertainmentMode = iota
	modeRename
	modeMembers
	modePosition
)

// entertainmentDetailPage edits an existing area: its name (r), type
// (←/→ on the Type row), members ("Edit lights" row), and each member's
// position (enter on a light: X/Y/Z, ←/→ in steps of 0.1).
type entertainmentDetailPage struct {
	client *huesdk.Client
	snap   snapshot
	config huesdk.EntertainmentConfiguration
	focus  int // 0 type, 1.. members, last = "edit lights"

	mode      entertainmentMode
	nameInput textinput.Model
	picker    lightPicker
	posDraft  huesdk.Position
	posAxis   int

	busy    bool
	message string
}

func newEntertainmentDetailPage(client *huesdk.Client, snap snapshot, config huesdk.EntertainmentConfiguration) *entertainmentDetailPage {
	return &entertainmentDetailPage{client: client, snap: snap, config: config}
}

func (p *entertainmentDetailPage) Title() string {
	return "Entertainment › " + p.config.Metadata.Name
}

func (p *entertainmentDetailPage) members() []huesdk.EntertainmentServiceLocation {
	return p.config.Locations.ServiceLocations
}

func (p *entertainmentDetailPage) Update(msg tea.Msg) (page, tea.Cmd) {
	switch msg := msg.(type) {
	case snapshotLoadedMsg:
		p.snap = msg.snap
		for _, c := range msg.snap.entertainmentConfigs {
			if c.ID == p.config.ID {
				p.config = c
			}
		}
		p.focus = min(p.focus, len(p.members())+1)
		return p, nil

	case entertainmentSavedMsg:
		if msg.id == p.config.ID {
			p.busy = false
			p.message = resultText(msg.err, "")
		}
		return p, nil

	case tea.KeyPressMsg:
		if p.busy {
			return p, nil
		}
		switch p.mode {
		case modeRename:
			return p.handleRenameKey(msg)
		case modeMembers:
			return p.handleMembersKey(msg)
		case modePosition:
			return p.handlePositionKey(msg)
		}
		return p.handleKey(msg)
	}
	return p, nil
}

func (p *entertainmentDetailPage) send(update huesdk.EntertainmentConfigurationUpdate) tea.Cmd {
	p.busy, p.message = true, ""
	return updateEntertainmentCmd(p.client, p.config.ID, update)
}

func (p *entertainmentDetailPage) handleKey(msg tea.KeyPressMsg) (page, tea.Cmd) {
	last := len(p.members()) + 1
	switch msg.String() {
	case "esc":
		return p, pop
	case "up", "k":
		p.focus = max(0, p.focus-1)
	case "down", "j":
		p.focus = min(last, p.focus+1)
	case "r":
		p.mode = modeRename
		p.nameInput = newNameInput("Area name", p.config.Metadata.Name)
		p.nameInput.CursorEnd()
		p.nameInput.Focus()
		return p, textinput.Blink
	case "left", "right":
		if p.focus == 0 {
			i := indexOf(entertainmentTypes, p.config.ConfigurationType)
			step := 1
			if msg.String() == "left" {
				step = len(entertainmentTypes) - 1
			}
			next := entertainmentTypes[(max(i, 0)+step)%len(entertainmentTypes)]
			return p, p.send(huesdk.EntertainmentConfigurationUpdate{ConfigurationType: next})
		}
	case "enter":
		switch {
		case p.focus == last:
			var current []string
			for _, sl := range p.members() {
				current = append(current, sl.Service.RID)
			}
			p.picker = newLightPicker(renderers(p.snap), current)
			p.mode = modeMembers
		case p.focus > 0:
			p.posDraft = huesdk.Position{}
			if ps := p.members()[p.focus-1].Positions; len(ps) > 0 {
				p.posDraft = ps[0]
			}
			p.posAxis = 0
			p.mode = modePosition
		}
	}
	return p, nil
}

func (p *entertainmentDetailPage) handleRenameKey(msg tea.KeyPressMsg) (page, tea.Cmd) {
	switch msg.String() {
	case "esc":
		p.mode = modeBrowse
		return p, nil
	case "enter":
		p.mode = modeBrowse
		name := strings.TrimSpace(p.nameInput.Value())
		if name == "" || name == p.config.Metadata.Name {
			return p, nil
		}
		return p, p.send(huesdk.EntertainmentConfigurationUpdate{Metadata: &huesdk.EntertainmentMetadata{Name: name}})
	}
	var cmd tea.Cmd
	p.nameInput, cmd = p.nameInput.Update(msg)
	return p, cmd
}

func (p *entertainmentDetailPage) handleMembersKey(msg tea.KeyPressMsg) (page, tea.Cmd) {
	switch msg.String() {
	case "esc":
		p.mode = modeBrowse
	case "enter":
		chosen := p.picker.chosen()
		if len(chosen) == 0 {
			p.message = errorStyle.Render("an area needs at least one light")
			return p, nil
		}
		p.mode = modeBrowse
		locations := locationsFor(chosen, p.config.Locations)
		return p, p.send(huesdk.EntertainmentConfigurationUpdate{Locations: &locations})
	default:
		p.message = ""
		p.picker.handleKey(msg.String())
	}
	return p, nil
}

const positionStep = 0.1

func (p *entertainmentDetailPage) handlePositionKey(msg tea.KeyPressMsg) (page, tea.Cmd) {
	axis := []*float64{&p.posDraft.X, &p.posDraft.Y, &p.posDraft.Z}
	switch msg.String() {
	case "esc":
		p.mode = modeBrowse
	case "up", "k":
		p.posAxis = max(0, p.posAxis-1)
	case "down", "j":
		p.posAxis = min(2, p.posAxis+1)
	case "left", "right":
		step := positionStep
		if msg.String() == "left" {
			step = -positionStep
		}
		*axis[p.posAxis] = round1(max(-1, min(1, *axis[p.posAxis]+step)))
	case "enter":
		p.mode = modeBrowse
		locations := copyLocations(p.config.Locations)
		sl := &locations.ServiceLocations[p.focus-1]
		if len(sl.Positions) == 0 {
			sl.Positions = []huesdk.Position{p.posDraft}
		} else {
			sl.Positions[0] = p.posDraft
		}
		return p, p.send(huesdk.EntertainmentConfigurationUpdate{Locations: &locations})
	}
	return p, nil
}

func (p *entertainmentDetailPage) activeInput() *textinput.Model {
	if p.mode == modeRename && !p.busy {
		return &p.nameInput
	}
	return nil
}

func (p *entertainmentDetailPage) View() string {
	var b strings.Builder
	switch p.mode {
	case modeMembers:
		b.WriteString("Lights in this area:\n\n" + p.picker.view())
		if p.message != "" {
			fmt.Fprintf(&b, "\n%s\n", p.message)
		}
		b.WriteString("\n" + helpStyle.Render("↑/↓ move · space select · enter save · esc cancel"))
		return b.String()
	case modePosition:
		sl := p.members()[p.focus-1]
		fmt.Fprintf(&b, "%s\n\n", rendererName(p.snap, sl.Service.RID))
		for i, label := range []string{"X (left/right)", "Y (front/back)", "Z (down/up)"} {
			marker := "  "
			if i == p.posAxis {
				marker = "▸ "
			}
			v := []float64{p.posDraft.X, p.posDraft.Y, p.posDraft.Z}[i]
			fmt.Fprintf(&b, "%s%-16s< %+.1f >\n", marker, label+":", v)
		}
		b.WriteString("\n" + helpStyle.Render("↑/↓ axis · ←/→ move · enter save · esc cancel"))
		return b.String()
	}

	if p.mode == modeRename {
		b.WriteString("Name:  " + p.nameInput.View() + "\n\n")
	}
	marker := func(i int) string {
		if i == p.focus && p.mode == modeBrowse {
			return "▸ "
		}
		return "  "
	}
	fmt.Fprintf(&b, "%sType:    < %s >   status: %s\n\n", marker(0), p.config.ConfigurationType, valueOr(p.config.Status, "—"))
	for i, sl := range p.members() {
		fmt.Fprintf(&b, "%s%-24s %s\n", marker(i+1), rendererName(p.snap, sl.Service.RID), positionText(sl.Positions))
	}
	fmt.Fprintf(&b, "%s%s\n", marker(len(p.members())+1), helpStyle.Render("Edit lights..."))

	if p.busy {
		b.WriteString("\nsending...\n")
	}
	if p.message != "" {
		fmt.Fprintf(&b, "\n%s\n", p.message)
	}
	help := "↑/↓ move · ←/→ type · enter edit · r rename · esc back"
	if p.mode == modeRename {
		help = "enter save · esc cancel"
	}
	b.WriteString("\n" + helpStyle.Render(help))
	return b.String()
}
