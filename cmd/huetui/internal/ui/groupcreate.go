package ui

import (
	"context"
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/karoloslykos/huesdk"
)

type groupCreatedMsg struct {
	kind groupKind
	name string
	err  error
}

func createGroupCmd(client *huesdk.Client, kind groupKind, name string, children []huesdk.ResourceRef) tea.Cmd {
	return func() tea.Msg {
		meta := huesdk.Metadata{Name: name}
		var err error
		if kind == groupZone {
			_, err = client.CreateZone(context.Background(), huesdk.ZoneCreate{Metadata: meta, Children: children})
		} else {
			_, err = client.CreateRoom(context.Background(), huesdk.RoomCreate{Metadata: meta, Children: children})
		}
		return groupCreatedMsg{kind: kind, name: name, err: err}
	}
}

// groupCreatePage creates a room or a zone: a name, then a multi-select
// of candidate lights. The two kinds are API-identical in shape (see
// groupInfo); the one real difference is who the candidates are, which
// the caller decides -- only lights not already in a room for a room
// (room membership is exclusive), every light for a zone (zone
// membership is many-to-many).
type groupCreatePage struct {
	client     *huesdk.Client
	kind       groupKind
	candidates []huesdk.Light

	step      int // 0 = naming, 1 = selecting lights
	nameInput textinput.Model
	selected  map[string]bool
	cursor    int

	saving  bool
	message string
}

func newGroupCreatePage(client *huesdk.Client, kind groupKind, candidates []huesdk.Light) *groupCreatePage {
	ti := textinput.New()
	ti.Placeholder = strings.ToUpper(kind.singular()[:1]) + kind.singular()[1:] + " name"
	ti.CharLimit = 32 // the API's own limit on metadata.name
	ti.PromptStyle = lipgloss.NewStyle().Foreground(hueAmber)
	ti.Cursor.Style = lipgloss.NewStyle().Foreground(huePink)
	ti.Focus()

	return &groupCreatePage{
		client:     client,
		kind:       kind,
		candidates: candidates,
		nameInput:  ti,
		selected:   map[string]bool{},
	}
}

func (p *groupCreatePage) Title() string {
	return fmt.Sprintf("%s › New %s", p.kind.label(), p.kind.singular())
}

func (p *groupCreatePage) Update(msg tea.Msg) (page, tea.Cmd) {
	switch msg := msg.(type) {
	case groupCreatedMsg:
		p.saving = false
		if msg.err != nil {
			p.message = errorStyle.Render("create failed: " + msg.err.Error())
			return p, nil
		}
		// Success: back to the list. The create response is only a
		// ResourceRef, so the dashboard refetches the snapshot to pick
		// up the new group (see its groupCreatedMsg case).
		return p, pop

	case tea.KeyMsg:
		return p.handleKey(msg)
	}
	return p, nil
}

func (p *groupCreatePage) handleKey(msg tea.KeyMsg) (page, tea.Cmd) {
	if p.step == 0 {
		switch msg.String() {
		case "esc":
			return p, pop
		case "enter":
			if strings.TrimSpace(p.nameInput.Value()) == "" {
				return p, nil
			}
			if len(p.candidates) == 0 {
				if p.kind == groupRoom {
					p.message = errorStyle.Render("no unassigned lights to add")
				} else {
					p.message = errorStyle.Render("no lights to add")
				}
				return p, nil
			}
			p.step = 1
			p.nameInput.Blur()
			p.message = ""
			return p, nil
		}
		var cmd tea.Cmd
		p.nameInput, cmd = p.nameInput.Update(msg)
		return p, cmd
	}

	if p.saving {
		return p, nil
	}
	switch msg.String() {
	case "esc":
		p.step = 0
		p.nameInput.Focus()
		return p, textinput.Blink
	case "up", "k":
		if p.cursor > 0 {
			p.cursor--
		}
	case "down", "j":
		if p.cursor < len(p.candidates)-1 {
			p.cursor++
		}
	case " ":
		light := p.candidates[p.cursor]
		p.selected[light.ID] = !p.selected[light.ID]
	case "enter":
		return p, p.submit()
	}
	return p, nil
}

// children turns the selected lights into the group's member list. A
// room/zone's children are devices, not lights, so this goes through
// each light's owning device -- deduplicated, since one device can
// expose several light services.
func (p *groupCreatePage) children() []huesdk.ResourceRef {
	var out []huesdk.ResourceRef
	seen := map[string]bool{}
	for _, l := range p.candidates {
		if p.selected[l.ID] && !seen[l.Owner.RID] {
			seen[l.Owner.RID] = true
			out = append(out, huesdk.ResourceRef{RID: l.Owner.RID, RType: "device"})
		}
	}
	return out
}

func (p *groupCreatePage) submit() tea.Cmd {
	children := p.children()
	if len(children) == 0 {
		p.message = errorStyle.Render("select at least one light")
		return nil
	}

	p.saving = true
	p.message = ""
	return createGroupCmd(p.client, p.kind, strings.TrimSpace(p.nameInput.Value()), children)
}

func (p *groupCreatePage) View() string {
	var b strings.Builder

	if p.step == 0 {
		b.WriteString("Name:  " + p.nameInput.View())
		if p.message != "" {
			fmt.Fprintf(&b, "\n\n%s", p.message)
		}
		b.WriteString("\n\n" + helpStyle.Render("enter continue · esc cancel"))
		return b.String()
	}

	fmt.Fprintf(&b, "%s: %s\n\n", strings.ToUpper(p.kind.singular()[:1])+p.kind.singular()[1:], strings.TrimSpace(p.nameInput.Value()))
	b.WriteString("Select lights to add:\n\n")
	for i, light := range p.candidates {
		cursor := "  "
		if i == p.cursor {
			cursor = "▸ "
		}
		check := "[ ]"
		if p.selected[light.ID] {
			check = "[x]"
		}
		fmt.Fprintf(&b, "%s%s %s\n", cursor, check, light.Metadata.Name)
	}

	if p.saving {
		b.WriteString("\ncreating...")
	}
	if p.message != "" {
		fmt.Fprintf(&b, "\n%s", p.message)
	}

	b.WriteString("\n\n" + helpStyle.Render("↑/↓ move · space select · enter create · esc back to name"))
	return b.String()
}
