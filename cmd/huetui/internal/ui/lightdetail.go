package ui

import (
	"context"
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/karoloslykos/huesdk"
)

type lightUpdatedMsg struct {
	id          string
	err         error
	unconfirmed bool // sent, but the light didn't confirm it (see splitUnreachable)
}

func updateLightCmd(client *huesdk.Client, id string, update huesdk.LightUpdate) tea.Cmd {
	return func() tea.Msg {
		ownChanges.record(client, "light", id, update)
		_, err := client.UpdateLight(context.Background(), id, update)
		err, unconfirmed := splitUnreachable(err)
		return lightUpdatedMsg{id: id, err: err, unconfirmed: unconfirmed}
	}
}

// lightRow is one focusable control in a light's detail view. Only the
// rows the light actually supports are shown -- see visibleRows.
type lightRow int

const (
	rowPower lightRow = iota
	rowBrightness
	rowColorPresets
	rowHue
	rowSaturation
	rowTemperature
)

// lightDetailPage shows and edits everything one light supports: on/off,
// brightness, and color, whichever the light reports via its Dimming/
// Color/ColorTemperature fields. Color has a quick path (preset
// swatches) and an advanced one (hue and saturation bars), both stepped
// with ←/→ and committed immediately like everything else here.
type lightDetailPage struct {
	client *huesdk.Client
	light  huesdk.Light

	focus int // index into visibleRows()

	presetIdx int
	hue       float64 // 0-360
	sat       float64 // 0-1
	mirek     int

	toggling    bool
	unreachable bool // the bridge can't reach it; see unreachableDevices
	message     string
}

func newLightDetailPage(client *huesdk.Client, light huesdk.Light) *lightDetailPage {
	p := &lightDetailPage{client: client, light: light, sat: 1}

	if light.Color != nil {
		p.hue, p.sat = xyToHueSat(light.Color.XY)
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
		rows = append(rows, rowColorPresets, rowHue, rowSaturation)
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
		switch {
		case msg.err != nil:
			p.message = errorStyle.Render("toggle failed: " + msg.err.Error())
		case msg.unconfirmed:
			p.light.On.On = msg.on
			p.message = unreachableNote("the light")
		default:
			p.light.On.On = msg.on
			p.message = ""
		}
		return p, nil

	case snapshotLoadedMsg:
		// Only reachability is taken from a resync: the light's own state
		// here is what the user is editing, and stays as they left it.
		p.unreachable = unreachableDevices(msg.snap)[p.light.Owner.RID]
		return p, nil

	case lightUpdatedMsg:
		if msg.id != p.light.ID {
			return p, nil
		}
		switch {
		case msg.err != nil:
			p.message = errorStyle.Render("update failed: " + msg.err.Error())
		case msg.unconfirmed:
			p.message = unreachableNote("the light")
		}
		return p, nil

	case tea.KeyPressMsg:
		return p.handleKey(msg)
	}
	return p, nil
}

func (p *lightDetailPage) handleKey(msg tea.KeyPressMsg) (page, tea.Cmd) {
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
	case "space":
		if rows[p.focus] == rowPower {
			return p, p.toggle()
		}
		return p, nil
	case "left", "right":
		return p, p.adjust(rows[p.focus], msg.String() == "right")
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
		// Keep the advanced rows in step with what the light now shows.
		p.hue, p.sat = xyToHueSat(xy)
		return p.sendColor(xy)

	case rowHue:
		step := hueStep
		if !increase {
			step = -hueStep
		}
		p.hue = wrapHue(p.hue + step)
		return p.sendColor(hueSatToXY(p.hue, p.sat))

	case rowSaturation:
		step := saturationStep
		if !increase {
			step = -saturationStep
		}
		p.sat = max(0, min(p.sat+step, 1))
		return p.sendColor(hueSatToXY(p.hue, p.sat))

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

func (p *lightDetailPage) sendColor(xy huesdk.XY) tea.Cmd {
	p.message = ""
	update := huesdk.LightColorUpdate{XY: xy}
	return updateLightCmd(p.client, p.light.ID, huesdk.LightUpdate{Color: &update})
}

func (p *lightDetailPage) View() string {
	rows := p.visibleRows()
	var b strings.Builder
	if p.unreachable {
		b.WriteString(warnStyle.Render("△ unreachable -- the bridge can't reach this light right now") + "\n\n")
	}

	for i, row := range rows {
		marker := "  "
		if i == p.focus {
			marker = "▸ "
		}
		switch row {
		case rowPower:
			fmt.Fprintf(&b, "%s%-13s%s\n", marker, "Power:", onStateIndicator(&p.light.On, p.toggling))
		case rowBrightness:
			fmt.Fprintf(&b, "%s%-13s%s\n", marker, "Brightness:", brightnessMeter(p.light.Dimming))
		case rowColorPresets:
			fmt.Fprintf(&b, "%s%-13s%s\n", marker, "Color:", renderSwatches(p.presetIdx))
		case rowHue:
			fmt.Fprintf(&b, "%s%-13s%s  %s\n", marker, "Hue:", renderHueBar(p.hue), colorSwatch(hueSatHex(p.hue, p.sat)))
		case rowSaturation:
			fmt.Fprintf(&b, "%s%-13s%s\n", marker, "Saturation:", renderSaturationBar(p.hue, p.sat))
		case rowTemperature:
			fmt.Fprintf(&b, "%s%-13s%s\n", marker, "Temperature:", renderTemperatureBar(p.mirek))
		}
	}

	if p.message != "" {
		fmt.Fprintf(&b, "\n%s\n", p.message)
	}

	help := "↑/↓ move · ←/→ adjust · space toggle power · esc back"
	b.WriteString("\n" + helpStyle.Render(help))
	return b.String()
}
