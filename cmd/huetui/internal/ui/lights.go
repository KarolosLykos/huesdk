package ui

import (
	"context"
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/table"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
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

// -- table --

// Column widths for the two fixed-content columns; the Name column
// takes whatever width is left over (see Resize).
const (
	colStateWidth      = 10 // "○ off" / "● on" / "… toggling"
	colBrightnessWidth = 18 // a 10-cell bar plus " 100%"
	minNameWidth       = 12
	cellPaddingPerCol  = 2 // table.Styles.Cell has Padding(0, 1)
)

// lightsTable wraps bubbles/table with the Hue-specific column layout,
// styling, and light<->row mapping the dashboard needs.
type lightsTable struct {
	table.Model
}

func newLightsTable() lightsTable {
	t := table.New(
		table.WithColumns([]table.Column{
			{Title: "Name", Width: minNameWidth},
			{Title: "State", Width: colStateWidth},
			{Title: "Brightness", Width: colBrightnessWidth},
		}),
		table.WithFocused(true),
	)

	// The default KeyMap pages down on spacebar, which collides with
	// spacebar-to-toggle; free it up so our own binding wins.
	km := t.KeyMap
	km.PageDown.SetKeys("f", "pgdown")
	t.KeyMap = km

	t.SetStyles(table.Styles{
		Header: lipgloss.NewStyle().Bold(true).Foreground(hueAmber).Padding(0, 1),
		Cell:   lipgloss.NewStyle().Padding(0, 1),
		// No Padding here: Selected wraps a row that's already been
		// padded cell-by-cell via Cell above, so adding it again would
		// make the selected row wider than every other row.
		Selected: lipgloss.NewStyle().Bold(true).Foreground(hueOnBg).Background(huePink),
	})

	return lightsTable{Model: t}
}

// Update wraps table.Model.Update so callers keep working with a
// lightsTable rather than the embedded table.Model.
func (t lightsTable) Update(msg tea.Msg) (lightsTable, tea.Cmd) {
	var cmd tea.Cmd
	t.Model, cmd = t.Model.Update(msg)
	return t, cmd
}

// Resize fits the table's columns and visible row count to the space
// available inside the app frame at the given terminal size.
func (t *lightsTable) Resize(width, height int) {
	const frameOverhead = 6 // frame()'s border(2) + horizontal padding(4)
	inner := width - frameOverhead
	if inner < 30 {
		inner = 30
	}

	nameWidth := inner - colStateWidth - colBrightnessWidth - 3*cellPaddingPerCol
	if nameWidth < minNameWidth {
		nameWidth = minNameWidth
	}
	t.SetColumns([]table.Column{
		{Title: "Name", Width: nameWidth},
		{Title: "State", Width: colStateWidth},
		{Title: "Brightness", Width: colBrightnessWidth},
	})
	// The viewport's own width defaults to 0 (no clamp) and isn't
	// derived from the columns, so it has to be set explicitly to match
	// them -- otherwise rows render wider than the header above them.
	t.SetWidth(inner)

	const chromeRows = 10 // frame header/blank/help lines + table header
	rows := height - chromeRows
	if rows < 3 {
		rows = 3
	}
	t.SetHeight(rows)
}

// SetLights rebuilds the table's rows from lights (in the same order),
// preserving the cursor position where it still points at a valid row.
func (t *lightsTable) SetLights(lights []huesdk.Light, toggling map[string]bool) {
	cursor := t.Cursor()
	rows := make([]table.Row, len(lights))
	for i, light := range lights {
		rows[i] = table.Row{light.Metadata.Name, stateCell(light, toggling), brightnessCell(light)}
	}
	t.SetRows(rows)
	if cursor < len(rows) {
		t.SetCursor(cursor)
	}
}

// SelectedLight returns the light under the table's cursor.
func (t lightsTable) SelectedLight(lights []huesdk.Light) (huesdk.Light, bool) {
	i := t.Cursor()
	if i < 0 || i >= len(lights) {
		return huesdk.Light{}, false
	}
	return lights[i], true
}

func stateCell(light huesdk.Light, toggling map[string]bool) string {
	if toggling[light.ID] {
		return "… toggling"
	}
	if light.On.On {
		return "● on"
	}
	return "○ off"
}

// brightnessCell renders a light's dimming level as a small bar in
// plain text (no per-cell color -- see the "why plain text" note on
// viewDashboard), or "--" for lights that don't support dimming (e.g.
// smart plugs).
func brightnessCell(light huesdk.Light) string {
	if light.Dimming == nil {
		return "--"
	}

	const width = 10
	filled := int(light.Dimming.Brightness / 100 * float64(width))
	filled = max(0, min(filled, width))

	bar := strings.Repeat("█", filled) + strings.Repeat("░", width-filled)
	return fmt.Sprintf("%s %3.0f%%", bar, light.Dimming.Brightness)
}

// -- view --

func (m Model) viewDashboard() string {
	var b strings.Builder

	if len(m.lights) == 0 {
		b.WriteString("no lights found on this bridge.")
	} else {
		b.WriteString(m.table.View())
	}

	if m.message != "" {
		fmt.Fprintf(&b, "\n\n%s", m.message)
	}

	b.WriteString("\n\n" + helpStyle.Render("↑/↓ select · enter/space toggle · r refresh · q quit"))

	return frame(m.width, m.addr, b.String())
}
