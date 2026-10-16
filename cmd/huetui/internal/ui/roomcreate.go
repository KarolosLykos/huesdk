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

type roomCreatedMsg struct{ err error }

func createRoomCmd(client *huesdk.Client, body huesdk.RoomCreate) tea.Cmd {
	return func() tea.Msg {
		_, err := client.CreateRoom(context.Background(), body)
		return roomCreatedMsg{err: err}
	}
}

// roomCreatePage is huetui's one creation flow: a name, then a
// multi-select of the lights not already in a room. Zone/scene
// creation and all update/delete are deliberately out of scope for now
// -- see the huetui redesign plan.
type roomCreatePage struct {
	client     *huesdk.Client
	unassigned []huesdk.Light

	step      int // 0 = naming, 1 = selecting lights
	nameInput textinput.Model
	selected  map[string]bool
	cursor    int

	saving  bool
	message string
}

func newRoomCreatePage(client *huesdk.Client, unassigned []huesdk.Light) *roomCreatePage {
	ti := textinput.New()
	ti.Placeholder = "Room name"
	ti.CharLimit = 64
	ti.PromptStyle = lipgloss.NewStyle().Foreground(hueAmber)
	ti.Cursor.Style = lipgloss.NewStyle().Foreground(huePink)
	ti.Focus()

	return &roomCreatePage{
		client:     client,
		unassigned: unassigned,
		nameInput:  ti,
		selected:   map[string]bool{},
	}
}

func (p *roomCreatePage) Title() string { return "Rooms › New room" }

func (p *roomCreatePage) Update(msg tea.Msg) (page, tea.Cmd) {
	switch msg := msg.(type) {
	case roomCreatedMsg:
		p.saving = false
		if msg.err != nil {
			p.message = errorStyle.Render("create failed: " + msg.err.Error())
			return p, nil
		}
		// Success: back to the Rooms tab. It won't show the new room
		// until the next "r" refresh there -- the create response is
		// just a ResourceRef, not the full room, so there's nothing
		// richer to hand back.
		return p, pop

	case tea.KeyMsg:
		return p.handleKey(msg)
	}
	return p, nil
}

func (p *roomCreatePage) handleKey(msg tea.KeyMsg) (page, tea.Cmd) {
	if p.step == 0 {
		switch msg.String() {
		case "esc":
			return p, pop
		case "enter":
			if strings.TrimSpace(p.nameInput.Value()) == "" {
				return p, nil
			}
			if len(p.unassigned) == 0 {
				p.message = errorStyle.Render("no unassigned lights to add")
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
		if p.cursor < len(p.unassigned)-1 {
			p.cursor++
		}
	case " ":
		light := p.unassigned[p.cursor]
		p.selected[light.ID] = !p.selected[light.ID]
	case "enter":
		return p, p.submit()
	}
	return p, nil
}

func (p *roomCreatePage) submit() tea.Cmd {
	var children []huesdk.ResourceRef
	for _, l := range p.unassigned {
		if p.selected[l.ID] {
			children = append(children, huesdk.ResourceRef{RID: l.Owner.RID, RType: "device"})
		}
	}
	if len(children) == 0 {
		p.message = errorStyle.Render("select at least one light")
		return nil
	}

	p.saving = true
	p.message = ""
	return createRoomCmd(p.client, huesdk.RoomCreate{
		Metadata: huesdk.Metadata{Name: strings.TrimSpace(p.nameInput.Value())},
		Children: children,
	})
}

func (p *roomCreatePage) View() string {
	var b strings.Builder

	if p.step == 0 {
		b.WriteString("Name:  " + p.nameInput.View())
		if p.message != "" {
			fmt.Fprintf(&b, "\n\n%s", p.message)
		}
		b.WriteString("\n\n" + helpStyle.Render("enter continue · esc cancel"))
		return b.String()
	}

	fmt.Fprintf(&b, "Room: %s\n\n", strings.TrimSpace(p.nameInput.Value()))
	b.WriteString("Select lights to add:\n\n")
	for i, light := range p.unassigned {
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
