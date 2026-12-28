package ui

import (
	"context"

	"charm.land/bubbles/v2/table"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/karoloslykos/huesdk"
)

// -- messages & commands --

type lightToggledMsg struct {
	id          string
	on          bool
	err         error
	unconfirmed bool // sent, but the light didn't confirm it (see splitUnreachable)
}

func toggleLightCmd(client *huesdk.Client, id string, on bool) tea.Cmd {
	return func() tea.Msg {
		onState := huesdk.OnState{On: on}
		update := huesdk.LightUpdate{On: &onState}
		ownChanges.record(client, "light", id, update)
		_, err := client.UpdateLight(context.Background(), id, update)
		err, unconfirmed := splitUnreachable(err)
		return lightToggledMsg{id: id, on: on, err: err, unconfirmed: unconfirmed}
	}
}

// -- shared table styling/sizing --

// Column widths shared by every table in the dashboard. The flexible
// first column (usually "Name") takes whatever width is left over; see
// simpleTable.Resize.
const (
	colRoomWidth       = 16
	colStateWidth      = 13 // "○ off" / "● on" / "… toggling" / "△ unreachable"
	colBrightnessWidth = 18 // a 10-cell bar plus " 100%"
	colModelWidth      = 22
	colSoftwareWidth   = 17
	colSensorTypeWidth = 13
	colReadingWidth    = 17
	colEnabledWidth    = 9
	colKindWidth       = 13
	colAutoStateWidth  = 14
	minNameWidth       = 12
	cellPaddingPerCol  = 2 // table.Styles.Cell has Padding(0, 1)
	frameOverhead      = 6 // frame()'s border(2) + horizontal padding(4)
	// chromeRows is the part of a page's height a full-height table
	// can't use: the pane's frame and title (pageChromeRows, 8), the
	// blank line and help line under the table (2), and room for a
	// status message above the help (2) -- without that reserve, a
	// message pushed past the pane and keepLastLine dropped it.
	chromeRows = 12
)

func standardTableStyles() table.Styles {
	return table.Styles{
		Header: lipgloss.NewStyle().Bold(true).Foreground(hueAmber).Padding(0, 1),
		Cell:   lipgloss.NewStyle().Padding(0, 1),
		// No Padding here: Selected wraps a row that's already been
		// padded cell-by-cell via Cell above, so adding it again would
		// make the selected row wider than every other row.
		Selected: lipgloss.NewStyle().Bold(true).Foreground(hueOnBg).Background(huePink),
	}
}

// simpleTable wraps bubbles/table with the shared Hue styling and a
// flexible first column, reused by every list in the dashboard (Rooms,
// Zones, Scenes, and -- via lightsTable below -- Lights).
type simpleTable struct {
	table.Model
	firstTitle string
	fixedCols  []table.Column
}

func newSimpleTable(firstColTitle string, fixedCols ...table.Column) simpleTable {
	cols := append([]table.Column{{Title: firstColTitle, Width: minNameWidth}}, fixedCols...)
	t := table.New(table.WithColumns(cols), table.WithFocused(true))

	// The default KeyMap pages down on spacebar, which collides with
	// spacebar-as-quick-action; free it up so our own binding wins.
	km := t.KeyMap
	km.PageDown.SetKeys("f", "pgdown")
	t.KeyMap = km

	t.SetStyles(standardTableStyles())

	return simpleTable{Model: t, firstTitle: firstColTitle, fixedCols: fixedCols}
}

// Update wraps table.Model.Update so callers keep working with a
// simpleTable rather than the embedded table.Model.
func (t simpleTable) Update(msg tea.Msg) (simpleTable, tea.Cmd) {
	var cmd tea.Cmd
	t.Model, cmd = t.Model.Update(msg)
	return t, cmd
}

// Resize fits the table's flexible first column and visible row count to
// the space available inside the app frame at the given terminal size.
func (t *simpleTable) Resize(width, height int) {
	inner := max(30, width-frameOverhead)

	fixedWidth := 0
	for _, c := range t.fixedCols {
		fixedWidth += c.Width
	}
	numCols := len(t.fixedCols) + 1
	flexWidth := max(minNameWidth, inner-fixedWidth-numCols*cellPaddingPerCol)

	cols := append([]table.Column{{Title: t.firstTitle, Width: flexWidth}}, t.fixedCols...)
	t.SetColumns(cols)
	// The viewport's own width defaults to 0 (no clamp) and isn't
	// derived from the columns, so it has to be set explicitly to match
	// them -- otherwise rows render wider than the header above them.
	t.SetWidth(inner)
	t.SetHeight(max(3, height-chromeRows))
}

// -- lightsTable: the Lights-specific table, built on simpleTable --

// lightsTable adds the light<->row mapping and optional Room column on
// top of simpleTable. showRoom is true for the top-level Lights tab
// (where showing "which room, if any" is the point) and false for a
// room/zone detail's nested member list (where it would be redundant).
type lightsTable struct {
	simpleTable
	showRoom    bool
	unreachable map[string]bool // device IDs; see unreachableDevices
}

// SetUnreachable sets which devices the next SetLights marks as
// unreachable.
func (t *lightsTable) SetUnreachable(devices map[string]bool) { t.unreachable = devices }

func newLightsTable(showRoom bool) lightsTable {
	var fixed []table.Column
	if showRoom {
		fixed = append(fixed, table.Column{Title: "Room", Width: colRoomWidth})
	}
	fixed = append(fixed,
		table.Column{Title: "State", Width: colStateWidth},
		table.Column{Title: "Brightness", Width: colBrightnessWidth},
	)
	return lightsTable{simpleTable: newSimpleTable("Name", fixed...), showRoom: showRoom}
}

func (t lightsTable) Update(msg tea.Msg) (lightsTable, tea.Cmd) {
	var cmd tea.Cmd
	t.simpleTable, cmd = t.simpleTable.Update(msg)
	return t, cmd
}

// SetLights rebuilds the table's rows from lights (in the same order),
// preserving the cursor position where it still points at a valid row.
// roomNames, if showRoom is set, must be the same length as lights, each
// entry being that light's room name or "" if unassigned.
func (t *lightsTable) SetLights(lights []huesdk.Light, roomNames []string, toggling map[string]bool) {
	cursor := t.Cursor()
	rows := make([]table.Row, len(lights))
	for i, light := range lights {
		row := table.Row{lightIcon(light.Metadata.Archetype) + " " + light.Metadata.Name}
		if t.showRoom {
			name := "—"
			if i < len(roomNames) && roomNames[i] != "" {
				name = roomNames[i]
			}
			row = append(row, name)
		}
		state := onStateCell(&light.On, toggling[light.ID])
		if t.unreachable[light.Owner.RID] && !toggling[light.ID] {
			state = "△ unreachable"
		}
		row = append(row, state, dimmingBar(light.Dimming))
		rows[i] = row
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

// -- shared cell rendering (Light and GroupedLight both use huesdk.OnState/Dimming) --

// onStateCell is the plain-text on/off token used in table cells. It is
// deliberately not colored: bubbles/table truncates each cell with
// runewidth.Truncate, which counts an escape sequence's bytes as
// visible width, so even a short styled token like "● on" overflows the
// 10-wide State column and gets cut mid-sequence (verified directly: it
// rendered as "\x1b[38;2;245…"). Pages that render outside a table use
// onStateIndicator instead.
func onStateCell(on *huesdk.OnState, toggling bool) string {
	if toggling {
		return "… toggling"
	}
	if on == nil {
		return "—"
	}
	if on.On {
		return "● on"
	}
	return "○ off"
}

// onStateIndicator is onStateCell colored -- amber for on, muted for off
// or in flight -- for detail pages, which aren't inside a table.
func onStateIndicator(on *huesdk.OnState, toggling bool) string {
	text := onStateCell(on, toggling)
	if !toggling && on != nil && on.On {
		return lipgloss.NewStyle().Foreground(hueAmber).Bold(true).Render(text)
	}
	return lipgloss.NewStyle().Foreground(hueMuted).Render(text)
}
