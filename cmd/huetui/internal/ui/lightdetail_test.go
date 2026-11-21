package ui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
	"github.com/karoloslykos/huesdk"
)

func colorLight(t *testing.T) huesdk.Light {
	return decodeLights(t, `[{"id":"l1","metadata":{"name":"Lamp"},"on":{"on":true},
		"dimming":{"brightness":50},"color":{"xy":{"x":0.64,"y":0.33}},
		"color_temperature":{"mirek":null,"mirek_valid":false}}]`)[0]
}

func focusRow(t *testing.T, p *lightDetailPage, row lightRow) {
	t.Helper()
	for i, r := range p.visibleRows() {
		if r == row {
			p.focus = i
			return
		}
	}
	t.Fatalf("row %d not visible", row)
}

func TestLightDetailPage_ColorRows(t *testing.T) {
	p := newLightDetailPage(nil, colorLight(t))
	want := []lightRow{rowPower, rowBrightness, rowColorPresets, rowHue, rowSaturation, rowTemperature}
	got := p.visibleRows()
	if len(got) != len(want) {
		t.Fatalf("visibleRows() = %v, want %v", got, want)
	}
	if p.hue > 10 && p.hue < 350 {
		t.Errorf("initial hue = %.0f, want near red for xy (0.64, 0.33)", p.hue)
	}
}

func TestLightDetailPage_HueWrapsAndSaturationClamps(t *testing.T) {
	p := newLightDetailPage(nil, colorLight(t))
	p.hue, p.sat = 5, 0.98

	focusRow(t, p, rowHue)
	if _, cmd := p.Update(tea.KeyMsg{Type: tea.KeyLeft}); cmd == nil {
		t.Error("hue step didn't send an update")
	}
	if p.hue != 355 {
		t.Errorf("hue after ← from 5 = %v, want 355", p.hue)
	}

	focusRow(t, p, rowSaturation)
	p.Update(tea.KeyMsg{Type: tea.KeyRight})
	if p.sat != 1 {
		t.Errorf("saturation = %v, want clamped to 1", p.sat)
	}
}

func TestLightDetailPage_PresetSyncsHueSat(t *testing.T) {
	p := newLightDetailPage(nil, colorLight(t))
	focusRow(t, p, rowColorPresets)
	for colorPresets[p.presetIdx].Name != "Blue" {
		p.Update(tea.KeyMsg{Type: tea.KeyRight})
	}
	if p.hue < 200 || p.hue > 230 {
		t.Errorf("hue after picking Blue = %.0f, want ~211", p.hue)
	}
}

func TestLightDetailPage_ViewShowsAdvancedRows(t *testing.T) {
	withTrueColor(t)
	v := ansi.Strip(newLightDetailPage(nil, colorLight(t)).View())
	for _, s := range []string{"Hue:", "Saturation:", "°"} {
		if !strings.Contains(v, s) {
			t.Errorf("View() missing %q:\n%s", s, v)
		}
	}
	if strings.Contains(v, "Hex") {
		t.Error("View() still shows the removed hex row")
	}
}

func TestOnStateIndicator(t *testing.T) {
	withTrueColor(t)
	on := onStateIndicator(&huesdk.OnState{On: true}, false)
	if !strings.Contains(on, "\x1b[") || ansi.Strip(on) != "● on" {
		t.Errorf("onStateIndicator(on) = %q", on)
	}
	if strings.Contains(onStateCell(&huesdk.OnState{On: true}, false), "\x1b") {
		t.Error("onStateCell must stay plain for table cells")
	}
}
