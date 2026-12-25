package ui

import (
	"context"
	"fmt"
	"strings"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"github.com/karoloslykos/huesdk"
)

type sceneCreatedMsg struct {
	name string
	err  error
}

func createSceneCmd(client *huesdk.Client, body huesdk.SceneCreate) tea.Cmd {
	return func() tea.Msg {
		_, err := client.CreateScene(context.Background(), body)
		return sceneCreatedMsg{name: body.Metadata.Name, err: err}
	}
}

// sceneGroupChoice is one room or zone a new scene can belong to.
type sceneGroupChoice struct {
	ref     huesdk.ResourceRef
	label   string // e.g. "▣ Kitchen"
	members []huesdk.Light
}

// sceneGroupChoices lists every room, then every zone, that has at least
// one light -- a scene captures its group's lights, so an empty group
// would make an empty scene.
func sceneGroupChoices(snap snapshot, roomMembers, zoneMembers map[string][]huesdk.Light) []sceneGroupChoice {
	var out []sceneGroupChoice
	for _, r := range snap.rooms {
		if m := roomMembers[r.ID]; len(m) > 0 {
			out = append(out, sceneGroupChoice{huesdk.ResourceRef{RID: r.ID, RType: "room"}, iconRoom + " " + r.Metadata.Name, m})
		}
	}
	for _, z := range snap.zones {
		if m := zoneMembers[z.ID]; len(m) > 0 {
			out = append(out, sceneGroupChoice{huesdk.ResourceRef{RID: z.ID, RType: "zone"}, iconZone + " " + z.Metadata.Name, m})
		}
	}
	return out
}

// sceneCreatePage makes a new scene in two steps: pick a room or zone,
// then name it. The scene's light states are captured from the group's
// lights as they are right now -- the same way the Hue app's "save
// current state" works -- rather than edited light by light here.
type sceneCreatePage struct {
	client  *huesdk.Client
	choices []sceneGroupChoice

	step      int // 0 = picking a group, 1 = naming
	cursor    int
	nameInput textinput.Model

	saving  bool
	message string
}

func newSceneCreatePage(client *huesdk.Client, choices []sceneGroupChoice) *sceneCreatePage {
	return &sceneCreatePage{client: client, choices: choices, nameInput: newNameInput("Scene name", "")}
}

func (p *sceneCreatePage) Title() string { return "Scenes › New scene" }

func (p *sceneCreatePage) Update(msg tea.Msg) (page, tea.Cmd) {
	switch msg := msg.(type) {
	case sceneCreatedMsg:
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
		if p.step == 0 {
			return p.handlePickKey(msg)
		}
		return p.handleNameKey(msg)
	}
	return p, nil
}

func (p *sceneCreatePage) handlePickKey(msg tea.KeyPressMsg) (page, tea.Cmd) {
	switch msg.String() {
	case "esc":
		return p, pop
	case "up", "k":
		if p.cursor > 0 {
			p.cursor--
		}
	case "down", "j":
		if p.cursor < len(p.choices)-1 {
			p.cursor++
		}
	case "enter":
		if len(p.choices) == 0 {
			return p, nil
		}
		p.step = 1
		p.message = ""
		p.nameInput.Focus()
		return p, textinput.Blink
	}
	return p, nil
}

func (p *sceneCreatePage) handleNameKey(msg tea.KeyPressMsg) (page, tea.Cmd) {
	switch msg.String() {
	case "esc":
		p.step = 0
		p.nameInput.Blur()
		return p, nil
	case "enter":
		name := strings.TrimSpace(p.nameInput.Value())
		if name == "" {
			return p, nil
		}
		choice := p.choices[p.cursor]
		p.saving = true
		p.message = ""
		return p, createSceneCmd(p.client, huesdk.SceneCreate{
			Metadata: huesdk.SceneMetadata{Name: name},
			Group:    choice.ref,
			Actions:  captureSceneActions(choice.members),
		})
	}
	var cmd tea.Cmd
	p.nameInput, cmd = p.nameInput.Update(msg)
	return p, cmd
}

func (p *sceneCreatePage) activeInput() *textinput.Model {
	if p.step == 1 && !p.saving {
		return &p.nameInput
	}
	return nil
}

func (p *sceneCreatePage) View() string {
	var b strings.Builder

	if p.step == 0 {
		if len(p.choices) == 0 {
			b.WriteString("No room or zone has any lights to make a scene from.\n")
			b.WriteString("\n" + helpStyle.Render("esc back"))
			return b.String()
		}
		b.WriteString("Room or zone:\n\n")
		for i, c := range p.choices {
			cursor := "  "
			if i == p.cursor {
				cursor = "▸ "
			}
			fmt.Fprintf(&b, "%s%s (%s)\n", cursor, c.label, plural(len(c.members), "light"))
		}
		b.WriteString("\n" + helpStyle.Render("↑/↓ move · enter continue · esc cancel"))
		return b.String()
	}

	choice := p.choices[p.cursor]
	fmt.Fprintf(&b, "Group: %s\n\n", choice.label)
	b.WriteString("Name:  " + p.nameInput.View() + "\n\n")
	fmt.Fprintf(&b, "Saves the current state of its %s.\n", plural(len(choice.members), "light"))
	if p.saving {
		b.WriteString("\ncreating...\n")
	}
	if p.message != "" {
		fmt.Fprintf(&b, "\n%s\n", p.message)
	}
	b.WriteString("\n" + helpStyle.Render("enter create · esc back to group"))
	return b.String()
}

// plural renders "1 light" / "3 lights".
func plural(n int, noun string) string {
	if n == 1 {
		return fmt.Sprintf("%d %s", n, noun)
	}
	return fmt.Sprintf("%d %ss", n, noun)
}
