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

// captureSceneActions builds one scene action per light from its
// *current* state -- the basis of both "recapture" and scene create.
// Each captured field gets its own fresh value (never a pointer shared
// with the snapshot's Light), the same aliasing rule mergeLightEvent
// follows. A light reports both its last color and its last color
// temperature, but only one is actually showing: MirekValid says which,
// so only that one is captured.
func captureSceneActions(members []huesdk.Light) []huesdk.SceneAction {
	actions := make([]huesdk.SceneAction, 0, len(members))
	for _, l := range members {
		state := huesdk.SceneActionState{On: &huesdk.OnState{On: l.On.On}}
		if l.Dimming != nil {
			state.Dimming = &huesdk.Dimming{Brightness: l.Dimming.Brightness}
		}
		switch {
		case l.ColorTemperature != nil && l.ColorTemperature.MirekValid && l.ColorTemperature.Mirek != nil:
			state.ColorTemperature = &huesdk.LightColorTemperatureUpdate{Mirek: *l.ColorTemperature.Mirek}
		case l.Color != nil:
			state.Color = &huesdk.LightColorUpdate{XY: l.Color.XY}
		}
		actions = append(actions, huesdk.SceneAction{
			Target: huesdk.ResourceRef{RID: l.ID, RType: "light"},
			Action: state,
		})
	}
	return actions
}

func newNameInput(placeholder, value string) textinput.Model {
	ti := textinput.New()
	ti.Placeholder = placeholder
	ti.CharLimit = 32 // CLIP v2's limit on metadata.name
	ti.PromptStyle = lipgloss.NewStyle().Foreground(hueAmber)
	ti.Cursor.Style = lipgloss.NewStyle().Foreground(huePink)
	ti.SetValue(value)
	return ti
}

// -- update --

// sceneUpdatedMsg reports a rename (name set) or a recapture (actions
// set) -- the two edits sceneDetailPage offers.
type sceneUpdatedMsg struct {
	id      string
	name    string
	actions []huesdk.SceneAction
	err     error
}

func renameSceneCmd(client *huesdk.Client, id, name string) tea.Cmd {
	return func() tea.Msg {
		_, err := client.UpdateScene(context.Background(), id, huesdk.SceneUpdate{Metadata: &huesdk.SceneMetadata{Name: name}})
		return sceneUpdatedMsg{id: id, name: name, err: err}
	}
}

func recaptureSceneCmd(client *huesdk.Client, id string, actions []huesdk.SceneAction) tea.Cmd {
	return func() tea.Msg {
		_, err := client.UpdateScene(context.Background(), id, huesdk.SceneUpdate{Actions: actions})
		return sceneUpdatedMsg{id: id, actions: actions, err: err}
	}
}

// applySceneUpdate writes a successful sceneUpdatedMsg into snap. The
// Scene is replaced with an updated copy rather than edited through
// shared fields, so a page holding the old value isn't changed under it.
func applySceneUpdate(snap *snapshot, msg sceneUpdatedMsg) {
	if msg.err != nil {
		return
	}
	for i, s := range snap.scenes {
		if s.ID != msg.id {
			continue
		}
		if msg.name != "" {
			s.Metadata.Name = msg.name
		}
		if msg.actions != nil {
			s.Actions = msg.actions
		}
		scenes := append([]huesdk.Scene(nil), snap.scenes...)
		scenes[i] = s
		snap.scenes = scenes
		return
	}
}

// -- detail --

// sceneDetailPage shows a scene's target lights, recalls it, renames
// it, and recaptures it: overwriting its stored light states with what
// its room/zone's lights are showing right now. Recapture uses the
// group's *current* members, not the scene's old target list, so a
// light added to the room since the scene was made gets picked up too.
type sceneDetailPage struct {
	client  *huesdk.Client
	scene   huesdk.Scene
	members []huesdk.Light // the scene's group's current lights
	names   map[string]string
	targets []string // resolved light names, falling back to the raw ID

	renaming  bool
	nameInput textinput.Model

	busy    bool
	status  string
	message string
}

func newSceneDetailPage(client *huesdk.Client, scene huesdk.Scene, lights, members []huesdk.Light) *sceneDetailPage {
	names := make(map[string]string, len(lights))
	for _, l := range lights {
		names[l.ID] = l.Metadata.Name
	}
	p := &sceneDetailPage{client: client, scene: scene, members: members, names: names}
	p.resolveTargets()
	return p
}

func (p *sceneDetailPage) resolveTargets() {
	p.targets = make([]string, 0, len(p.scene.Actions))
	for _, a := range p.scene.Actions {
		p.targets = append(p.targets, valueOr(p.names[a.Target.RID], a.Target.RID))
	}
}

func (p *sceneDetailPage) Title() string {
	return "Scenes › " + p.scene.Metadata.Name
}

func (p *sceneDetailPage) Update(msg tea.Msg) (page, tea.Cmd) {
	switch msg := msg.(type) {
	case sceneRecalledMsg:
		if msg.id != p.scene.ID {
			return p, nil
		}
		p.busy = false
		switch {
		case msg.err != nil:
			p.message = errorStyle.Render("recall failed: " + msg.err.Error())
		case msg.unconfirmed:
			p.message = unreachableNote("a light in it")
		default:
			p.message = okStyle.Render("scene recalled")
		}
		return p, nil

	case sceneUpdatedMsg:
		if msg.id != p.scene.ID {
			return p, nil
		}
		p.busy = false
		switch {
		case msg.err != nil:
			p.message = errorStyle.Render("update failed: " + msg.err.Error())
		case msg.name != "":
			p.scene.Metadata.Name = msg.name
			p.message = okStyle.Render("renamed")
		default:
			p.scene.Actions = msg.actions
			p.resolveTargets()
			p.message = okStyle.Render("saved current light states")
		}
		return p, nil

	case tea.KeyMsg:
		if p.renaming {
			return p.handleRenameKey(msg)
		}
		return p.handleKey(msg)
	}
	return p, nil
}

func (p *sceneDetailPage) handleKey(msg tea.KeyMsg) (page, tea.Cmd) {
	if msg.String() == "esc" {
		return p, pop
	}
	if p.busy {
		return p, nil
	}
	switch msg.String() {
	case " ", "enter":
		p.busy, p.status, p.message = true, "recalling...", ""
		return p, recallSceneCmd(p.client, p.scene.ID)
	case "r":
		p.renaming = true
		p.message = ""
		p.nameInput = newNameInput("Scene name", p.scene.Metadata.Name)
		p.nameInput.CursorEnd()
		p.nameInput.Focus()
		return p, textinput.Blink
	case "c":
		if len(p.members) == 0 {
			p.message = errorStyle.Render("this scene's room/zone has no lights to capture")
			return p, nil
		}
		p.busy, p.status, p.message = true, "saving...", ""
		return p, recaptureSceneCmd(p.client, p.scene.ID, captureSceneActions(p.members))
	}
	return p, nil
}

func (p *sceneDetailPage) handleRenameKey(msg tea.KeyMsg) (page, tea.Cmd) {
	switch msg.String() {
	case "esc":
		p.renaming = false
		return p, nil
	case "enter":
		name := strings.TrimSpace(p.nameInput.Value())
		p.renaming = false
		if name == "" || name == p.scene.Metadata.Name {
			return p, nil
		}
		p.busy, p.status = true, "renaming..."
		return p, renameSceneCmd(p.client, p.scene.ID, name)
	}
	var cmd tea.Cmd
	p.nameInput, cmd = p.nameInput.Update(msg)
	return p, cmd
}

func (p *sceneDetailPage) View() string {
	var b strings.Builder
	if p.renaming {
		b.WriteString("Name:  " + p.nameInput.View() + "\n\n")
	}

	fmt.Fprintf(&b, "Targets (%d):\n", len(p.targets))
	if len(p.targets) == 0 {
		b.WriteString("  (none)\n")
	}
	for _, name := range p.targets {
		fmt.Fprintf(&b, "  - %s\n", name)
	}

	status := "ready"
	if p.busy {
		status = p.status
	}
	fmt.Fprintf(&b, "\nStatus: %s\n", status)

	if p.message != "" {
		fmt.Fprintf(&b, "\n%s\n", p.message)
	}

	help := "space/enter recall · r rename · c save current light states · esc back"
	if p.renaming {
		help = "enter save · esc cancel"
	}
	b.WriteString("\n" + helpStyle.Render(help))
	return b.String()
}
