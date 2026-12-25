package ui

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/karoloslykos/huesdk"
)

// groupKind distinguishes a Room from a Zone, for display and for which
// create call groupCreatePage makes
// -- see groupInfo in category.go for why one page type serves both.
type groupKind int

const (
	groupRoom groupKind = iota
	groupZone
)

func (k groupKind) label() string {
	if k == groupZone {
		return "Zones"
	}
	return "Rooms"
}

func (k groupKind) singular() string {
	if k == groupZone {
		return "zone"
	}
	return "room"
}

// groupHeaderRows is the State/Brightness lines and the blank line
// groupDetailPage shows above its member table.
const groupHeaderRows = 3

// groupDetailPage shows one room or zone: its aggregate on/off+brightness
// (toggled in bulk via its grouped_light), and a nested list of its
// member lights, each selectable into its own lightDetailPage.
type groupDetailPage struct {
	client *huesdk.Client
	kind   groupKind
	info   groupInfo

	groupedLightID string
	found          bool
	on             *huesdk.OnState
	dimming        *huesdk.Dimming

	members    []huesdk.Light
	membersTbl lightsTable

	toggling bool
	message  string
}

func newGroupDetailPage(client *huesdk.Client, kind groupKind, info groupInfo, members []huesdk.Light, groupedLights []huesdk.GroupedLight, unreachable map[string]bool, width, height int) *groupDetailPage {
	p := &groupDetailPage{
		client:     client,
		kind:       kind,
		info:       info,
		members:    members,
		membersTbl: newLightsTable(false),
	}
	if gl, found := groupedLightFor(groupedLights, info.id); found {
		p.found = true
		p.groupedLightID = gl.ID
		p.on = gl.On
		p.dimming = gl.Dimming
	}
	p.membersTbl.SetUnreachable(unreachable)
	p.membersTbl.SetLights(members, nil, map[string]bool{})
	p.membersTbl.Resize(width, height-groupHeaderRows)
	return p
}

func (p *groupDetailPage) Title() string {
	return fmt.Sprintf("%s › %s", p.kind.label(), p.info.name)
}

func (p *groupDetailPage) Update(msg tea.Msg) (page, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		p.membersTbl.Resize(msg.Width, msg.Height-groupHeaderRows)
		return p, nil

	case snapshotLoadedMsg:
		p.membersTbl.SetUnreachable(unreachableDevices(msg.snap))
		p.membersTbl.SetLights(p.members, nil, map[string]bool{})
		return p, nil

	case groupToggledMsg:
		if msg.id != p.groupedLightID {
			return p, nil
		}
		p.toggling = false
		if msg.err != nil {
			p.message = errorStyle.Render("toggle failed: " + msg.err.Error())
		} else {
			if msg.unconfirmed {
				p.message = unreachableNote("a light in it")
			}
			if p.on == nil {
				p.on = &huesdk.OnState{}
			}
			p.on.On = msg.on
		}
		return p, nil

	case lightToggledMsg:
		if msg.err == nil {
			for i := range p.members {
				if p.members[i].ID == msg.id {
					p.members[i].On.On = msg.on
				}
			}
			p.membersTbl.SetLights(p.members, nil, map[string]bool{})
		}
		return p, nil

	case tea.KeyPressMsg:
		return p.handleKey(msg)
	}
	return p, nil
}

func (p *groupDetailPage) handleKey(msg tea.KeyPressMsg) (page, tea.Cmd) {
	switch msg.String() {
	case "esc":
		return p, pop
	case "space":
		if !p.found || p.on == nil || p.toggling {
			return p, nil
		}
		p.toggling = true
		p.message = ""
		return p, toggleGroupCmd(p.client, p.groupedLightID, !p.on.On)
	case "enter":
		if light, ok := p.membersTbl.SelectedLight(p.members); ok {
			ld := newLightDetailPage(p.client, light)
			ld.unreachable = p.membersTbl.unreachable[light.Owner.RID]
			return p, push(ld)
		}
		return p, nil
	default:
		var cmd tea.Cmd
		p.membersTbl, cmd = p.membersTbl.Update(msg)
		return p, cmd
	}
}

func (p *groupDetailPage) View() string {
	var b strings.Builder
	fmt.Fprintf(&b, "%-13s%s\n", "State:", onStateIndicator(p.on, p.toggling))
	if p.dimming != nil {
		fmt.Fprintf(&b, "%-13s%s\n", "Brightness:", brightnessMeter(p.dimming))
	}
	b.WriteString("\n")

	if len(p.members) == 0 {
		fmt.Fprintf(&b, "no lights in this %s.", p.kind.singular())
	} else {
		b.WriteString(p.membersTbl.View())
	}

	if p.message != "" {
		fmt.Fprintf(&b, "\n\n%s", p.message)
	}

	b.WriteString("\n\n" + helpStyle.Render("↑/↓ select · enter light detail · space toggle all · esc back"))
	return b.String()
}
