package ui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/karoloslykos/huesdk"
)

// sceneDetailPage shows a scene's target lights and lets it be recalled
// (activated). Full scene editing (actions, group) is future work -- see
// the huetui redesign plan.
type sceneDetailPage struct {
	client  *huesdk.Client
	scene   huesdk.Scene
	targets []string // resolved light names, falling back to the raw ID

	recalling bool
	message   string
}

func newSceneDetailPage(client *huesdk.Client, scene huesdk.Scene, lights []huesdk.Light) *sceneDetailPage {
	nameByID := make(map[string]string, len(lights))
	for _, l := range lights {
		nameByID[l.ID] = l.Metadata.Name
	}

	targets := make([]string, 0, len(scene.Actions))
	for _, a := range scene.Actions {
		if name, ok := nameByID[a.Target.RID]; ok {
			targets = append(targets, name)
		} else {
			targets = append(targets, a.Target.RID)
		}
	}

	return &sceneDetailPage{client: client, scene: scene, targets: targets}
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
		p.recalling = false
		if msg.err != nil {
			p.message = errorStyle.Render("recall failed: " + msg.err.Error())
		} else {
			p.message = okStyle.Render("scene recalled")
		}
		return p, nil

	case tea.KeyMsg:
		switch msg.String() {
		case "esc":
			return p, pop
		case " ", "enter":
			if p.recalling {
				return p, nil
			}
			p.recalling = true
			p.message = ""
			return p, recallSceneCmd(p.client, p.scene.ID)
		}
	}
	return p, nil
}

func (p *sceneDetailPage) View() string {
	var b strings.Builder
	fmt.Fprintf(&b, "Targets (%d):\n", len(p.targets))
	if len(p.targets) == 0 {
		b.WriteString("  (none)\n")
	}
	for _, name := range p.targets {
		fmt.Fprintf(&b, "  - %s\n", name)
	}

	status := "ready"
	if p.recalling {
		status = "recalling..."
	}
	fmt.Fprintf(&b, "\nStatus: %s\n", status)

	if p.message != "" {
		fmt.Fprintf(&b, "\n%s\n", p.message)
	}

	b.WriteString("\n" + helpStyle.Render("space/enter recall · esc back"))
	return b.String()
}
