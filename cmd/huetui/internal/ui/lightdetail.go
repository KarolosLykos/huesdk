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

type lightUpdatedMsg struct {
	id  string
	err error
}

func updateLightCmd(client *huesdk.Client, id string, update huesdk.LightUpdate) tea.Cmd {
	return func() tea.Msg {
		_, err := client.UpdateLight(context.Background(), id, update)
		return lightUpdatedMsg{id: id, err: err}
	}
}

// lightRow is one focusable control in a light's detail view. Only the
// rows the light actually supports are shown -- see visibleRows.
type lightRow int

const (
	rowPower lightRow = iota
	rowBrightness
	rowColorPresets
	rowColorHex
	rowTemperature
)

// lightDetailPage shows and edits everything one light supports: on/off,
// brightness, and color (presets, hex, and/or temperature, whichever the
// light reports via its Dimming/Color/ColorTemperature fields).
type lightDetailPage struct {
	client *huesdk.Client
	light  huesdk.Light

	focus int // index into visibleRows()

	presetIdx  int
	mirek      int
	hexInput   textinput.Model
	editingHex bool

	toggling bool
	message  string
}

func newLightDetailPage(client *huesdk.Client, light huesdk.Light) *lightDetailPage {
	ti := textinput.New()
	ti.CharLimit = 7
	ti.Prompt = "#"
	ti.PromptStyle = lipgloss.NewStyle().Foreground(hueAmber)
	ti.Cursor.Style = lipgloss.NewStyle().Foreground(huePink)

	p := &lightDetailPage{client: client, light: light, hexInput: ti}

	if light.Color != nil {
		p.hexInput.SetValue(strings.TrimPrefix(xyToHex(light.Color.XY), "#"))
	}
	if light.ColorTemperature != nil && light.ColorTemperature.Mirek != nil {
		p.mirek = clampMirek(*light.ColorTemperature.Mirek)
	} else {
		p.mirek = (mirekCool + mirekWarm) / 2
	}

	return p
}

func (p *lightDetailPage) Title() string {
	return "Lights › " + p.light.Metadata.Name
}

// visibleRows returns the controls this light actually supports, in
// display order -- the set ↑/↓ cycles focus through.
func (p *lightDetailPage) visibleRows() []lightRow {
	rows := []lightRow{rowPower}
	if p.light.Dimming != nil {
		rows = append(rows, rowBrightness)
	}
	if p.light.Color != nil {
		rows = append(rows, rowColorPresets, rowColorHex)
	}
	if p.light.ColorTemperature != nil {
		rows = append(rows, rowTemperature)
	}
	return rows
}

func (p *lightDetailPage) Update(msg tea.Msg) (page, tea.Cmd) {
	switch msg := msg.(type) {
	case lightToggledMsg:
		if msg.id != p.light.ID {
			return p, nil
		}
		p.toggling = false
		if msg.err != nil {
			p.message = errorStyle.Render("toggle failed: " + msg.err.Error())
		} else {
			p.light.On.On = msg.on
			p.message = ""
		}
		return p, nil

	case lightUpdatedMsg:
		if msg.id != p.light.ID {
			return p, nil
		}
		if msg.err != nil {
			p.message = errorStyle.Render("update failed: " + msg.err.Error())
		}
		return p, nil

	case tea.KeyMsg:
		return p.handleKey(msg)
	}
	return p, nil
}

func (p *lightDetailPage) handleKey(msg tea.KeyMsg) (page, tea.Cmd) {
	if p.editingHex {
		switch msg.String() {
		case "esc":
			p.editingHex = false
			p.hexInput.Blur()
			return p, nil
		case "enter":
			return p, p.submitHex()
		}
		var cmd tea.Cmd
		p.hexInput, cmd = p.hexInput.Update(msg)
		return p, cmd
	}

	rows := p.visibleRows()

	switch msg.String() {
	case "esc":
		return p, pop
	case "up", "k":
		if p.focus > 0 {
			p.focus--
		}
		return p, nil
	case "down", "j":
		if p.focus < len(rows)-1 {
			p.focus++
		}
		return p, nil
	case " ":
		if rows[p.focus] == rowPower {
			return p, p.toggle()
		}
		return p, nil
	case "left", "right":
		return p, p.adjust(rows[p.focus], msg.String() == "right")
	case "enter":
		if rows[p.focus] == rowColorHex {
			p.editingHex = true
			p.message = ""
			p.hexInput.Focus()
			return p, textinput.Blink
		}
		return p, nil
	}
	return p, nil
}

func (p *lightDetailPage) toggle() tea.Cmd {
	if p.toggling {
		return nil
	}
	p.toggling = true
	p.message = ""
	return toggleLightCmd(p.client, p.light.ID, !p.light.On.On)
}

// adjust handles every ←/→-stepped control. Each commits immediately
// rather than waiting for a separate confirm key, matching the toggle's
// immediate-commit behavior; holding the arrow key down will fire one
// request per repeat rather than debouncing, which is an acceptable
// trade-off for a bridge on the local network.
func (p *lightDetailPage) adjust(row lightRow, increase bool) tea.Cmd {
	switch row {
	case rowBrightness:
		if p.light.Dimming == nil {
			return nil
		}
		step := 5.0
		if !increase {
			step = -5.0
		}
		b := max(0, min(p.light.Dimming.Brightness+step, 100))
		p.light.Dimming.Brightness = b
		p.message = ""
		dimming := huesdk.Dimming{Brightness: b}
		return updateLightCmd(p.client, p.light.ID, huesdk.LightUpdate{Dimming: &dimming})

	case rowColorPresets:
		n := len(colorPresets)
		if increase {
			p.presetIdx = (p.presetIdx + 1) % n
		} else {
			p.presetIdx = (p.presetIdx - 1 + n) % n
		}
		xy, err := hexToXY(colorPresets[p.presetIdx].Hex)
		if err != nil {
			return nil
		}
		p.hexInput.SetValue(strings.TrimPrefix(colorPresets[p.presetIdx].Hex, "#"))
		p.message = ""
		update := huesdk.LightColorUpdate{XY: xy}
		return updateLightCmd(p.client, p.light.ID, huesdk.LightUpdate{Color: &update})

	case rowTemperature:
		if increase {
			p.mirek = clampMirek(p.mirek + mirekStep)
		} else {
			p.mirek = clampMirek(p.mirek - mirekStep)
		}
		p.message = ""
		update := huesdk.LightColorTemperatureUpdate{Mirek: p.mirek}
		return updateLightCmd(p.client, p.light.ID, huesdk.LightUpdate{ColorTemperature: &update})
	}
	return nil
}

func (p *lightDetailPage) submitHex() tea.Cmd {
	hex := "#" + strings.TrimPrefix(p.hexInput.Value(), "#")
	xy, err := hexToXY(hex)
	p.editingHex = false
	p.hexInput.Blur()
	if err != nil {
		p.message = errorStyle.Render(err.Error())
		return nil
	}
	p.message = ""
	update := huesdk.LightColorUpdate{XY: xy}
	return updateLightCmd(p.client, p.light.ID, huesdk.LightUpdate{Color: &update})
}

func (p *lightDetailPage) View() string {
	rows := p.visibleRows()
	var b strings.Builder

	for i, row := range rows {
		marker := "  "
		if i == p.focus && !p.editingHex {
			marker = "▸ "
		}
		switch row {
		case rowPower:
			fmt.Fprintf(&b, "%s%-13s%s\n", marker, "Power:", onStateCell(&p.light.On, p.toggling))
		case rowBrightness:
			fmt.Fprintf(&b, "%s%-13s%s\n", marker, "Brightness:", brightnessMeter(p.light.Dimming))
		case rowColorPresets:
			fmt.Fprintf(&b, "%s%-13s%s\n", marker, "Color:", renderSwatches(p.presetIdx))
		case rowColorHex:
			hexMarker := marker
			if p.editingHex {
				hexMarker = "▸ "
			}
			fmt.Fprintf(&b, "%s%-13s%s\n", hexMarker, "Hex:", p.hexInput.View())
		case rowTemperature:
			fmt.Fprintf(&b, "%s%-13s%s\n", marker, "Temperature:", renderTemperatureBar(p.mirek))
		}
	}

	if p.message != "" {
		fmt.Fprintf(&b, "\n%s\n", p.message)
	}

	help := "↑/↓ move · ←/→ adjust · space toggle power · enter edit hex · esc back"
	if p.editingHex {
		help = "enter apply · esc cancel"
	}
	b.WriteString("\n" + helpStyle.Render(help))
	return b.String()
}
