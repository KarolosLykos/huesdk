package ui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/karoloslykos/huesdk"
	"github.com/muesli/termenv"
)

func withTrueColor(t *testing.T) {
	t.Helper()
	prev := lipgloss.ColorProfile()
	lipgloss.SetColorProfile(termenv.TrueColor)
	t.Cleanup(func() { lipgloss.SetColorProfile(prev) })
}

// TestDimmingBar_PlainEvenOnColorTerminals guards the reason table bars
// are built with termenv.Ascii: escape codes inside a bubbles/table cell
// break its width-based truncation, so a table bar must stay plain text
// no matter what the terminal supports.
func TestDimmingBar_PlainEvenOnColorTerminals(t *testing.T) {
	withTrueColor(t)
	got := dimmingBar(&huesdk.Dimming{Brightness: 37})
	if strings.Contains(got, "\x1b") {
		t.Errorf("dimmingBar contains escape codes: %q", got)
	}
	if got != "████░░░░░░  37%" {
		t.Errorf("dimmingBar(37) = %q", got)
	}
	if ansi.StringWidth(got) > colBrightnessWidth {
		t.Errorf("dimmingBar is %d wide, column is %d", ansi.StringWidth(got), colBrightnessWidth)
	}
	if dimmingBar(nil) != "--" {
		t.Error("dimmingBar(nil) should be --")
	}
}

func TestDetailBars_ColoredAndFixedWidth(t *testing.T) {
	withTrueColor(t)
	meter := brightnessMeter(&huesdk.Dimming{Brightness: 50})
	if !strings.Contains(meter, "\x1b[") {
		t.Error("brightnessMeter isn't colored on a true-color terminal")
	}
	if w := ansi.StringWidth(meter); w != detailBarWidth {
		t.Errorf("brightnessMeter width = %d, want %d", w, detailBarWidth)
	}
	for _, m := range []int{mirekCool, 300, mirekWarm} {
		if w := ansi.StringWidth(ansi.Strip(renderTemperatureBar(m))); w != len("cool  warm  (0000K)")+20 {
			t.Errorf("renderTemperatureBar(%d) width = %d", m, w)
		}
	}
	if got := ansi.Strip(sensitivityBar(2, 4)); got != "██░░ 2/4" {
		t.Errorf("sensitivityBar(2, 4) = %q", got)
	}
}
