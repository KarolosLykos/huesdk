package ui

import (
	"context"
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/karoloslykos/huesdk"
)

// -- messages --

type lightsLoadedMsg struct{ lights []huesdk.Light }

type lightsErrMsg struct{ err error }

type lightToggledMsg struct {
	id  string
	on  bool
	err error
}

// -- commands --

func fetchLightsCmd(client *huesdk.Client) tea.Cmd {
	return func() tea.Msg {
		lights, err := client.GetLights(context.Background())
		if err != nil {
			return lightsErrMsg{err: err}
		}
		return lightsLoadedMsg{lights: lights}
	}
}

func toggleLightCmd(client *huesdk.Client, id string, on bool) tea.Cmd {
	return func() tea.Msg {
		onState := huesdk.OnState{On: on}
		_, err := client.UpdateLight(context.Background(), id, huesdk.LightUpdate{On: &onState})
		return lightToggledMsg{id: id, on: on, err: err}
	}
}

// -- view --

func (m Model) viewDashboard() string {
	var b strings.Builder

	fmt.Fprintf(&b, "\n%s  %s\n\n", titleStyle.Render("huetui"), subtleStyle.Render(m.addr))

	if len(m.lights) == 0 {
		b.WriteString("  no lights found on this bridge.\n")
	}

	for i, light := range m.lights {
		cursor := "  "
		style := rowStyle
		if i == m.cursor {
			cursor = "> "
			style = selectedRowStyle
		}

		dot := offDotStyle.Render("○")
		if light.On.On {
			dot = onDotStyle.Render("●")
		}

		name := light.Metadata.Name
		if m.toggling[light.ID] {
			name += " (toggling...)"
		}

		line := fmt.Sprintf("%s%s %-28s %s", cursor, dot, name, brightnessBar(light))
		fmt.Fprintln(&b, style.Render(line))
	}

	if m.message != "" {
		fmt.Fprintf(&b, "\n  %s\n", m.message)
	}

	b.WriteString("\n" + helpStyle.Render("  ↑/↓ select · enter/space toggle · r refresh · q quit") + "\n")

	return b.String()
}

// brightnessBar renders a light's dimming level as a small bar, or
// nothing for lights that don't support dimming (e.g. smart plugs).
func brightnessBar(light huesdk.Light) string {
	if light.Dimming == nil {
		return ""
	}

	const width = 10
	filled := int(light.Dimming.Brightness / 100 * float64(width))
	if filled > width {
		filled = width
	}
	if filled < 0 {
		filled = 0
	}

	bar := barFilledStyle.Render(strings.Repeat("█", filled)) +
		barEmptyStyle.Render(strings.Repeat("░", width-filled))
	return fmt.Sprintf("%s %3.0f%%", bar, light.Dimming.Brightness)
}
