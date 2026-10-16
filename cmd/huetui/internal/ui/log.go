package ui

import (
	"fmt"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/karoloslykos/huesdk"
)

// pollInterval is how often the dashboard re-fetches the snapshot in the
// background to detect changes made outside huetui (e.g. the Hue phone
// app). This is Phase A's stand-in for real push sync -- Phase B swaps
// this polling loop for a CLIP v2 eventstream feed, which is why
// diffLights below is written as a pure function independent of how the
// "old" and "new" snapshots it compares were obtained.
const pollInterval = 5 * time.Second

type pollTickMsg struct{}

func scheduleNextPoll() tea.Cmd {
	return tea.Tick(pollInterval, func(time.Time) tea.Msg { return pollTickMsg{} })
}

const logCapacity = 200

type logEntry struct {
	time    time.Time
	source  string // "you" | "external"
	message string
}

// logPane is the dashboard's bottom strip: a capped, in-memory,
// non-scrolling feed (see the Phase A plan for why -- not persisted,
// not scrollable, just "what's happened recently").
type logPane struct {
	entries []logEntry
	width   int
	height  int
}

func newLogPane() logPane { return logPane{} }

func (p *logPane) Resize(width, height int) { p.width, p.height = width, height }

func (p *logPane) appendf(source, format string, args ...any) {
	p.add(logEntry{time: time.Now(), source: source, message: fmt.Sprintf(format, args...)})
}

func (p *logPane) appendAll(entries []logEntry) {
	for _, e := range entries {
		p.add(e)
	}
}

func (p *logPane) add(e logEntry) {
	p.entries = append(p.entries, e)
	if len(p.entries) > logCapacity {
		p.entries = p.entries[len(p.entries)-logCapacity:]
	}
}

// View renders exactly rows lines (padding with blanks if there aren't
// enough entries yet) so the log box's natural height never changes --
// deliberately avoiding lipgloss's Height() on the surrounding border
// style, which (like Width()) interacts with Padding in ways that bit
// the main-pane table layout earlier; padding the content ourselves
// sidesteps that entirely.
func (p *logPane) View(rows int) string {
	if rows < 1 {
		rows = 1
	}

	var lines []string
	if len(p.entries) == 0 {
		lines = append(lines, helpStyle.Render("no activity yet"))
	} else {
		start := max(0, len(p.entries)-rows)
		for _, e := range p.entries[start:] {
			tag := okStyle.Render("you")
			if e.source == "external" {
				tag = lipgloss.NewStyle().Foreground(huePink).Render("external")
			}
			lines = append(lines, fmt.Sprintf("%s  %-8s %s", subtitleStyle.Render(e.time.Format("15:04:05")), tag, e.message))
		}
	}

	for len(lines) < rows {
		lines = append(lines, "")
	}
	if len(lines) > rows {
		lines = lines[len(lines)-rows:]
	}
	return strings.Join(lines, "\n")
}

// diffLights compares two light snapshots and reports every observable
// state change as an "external" log entry. Matched by light ID; a light
// present in one slice but not the other (structural add/remove) is
// skipped -- out of scope for Phase A, see the plan.
func diffLights(old, new []huesdk.Light) []logEntry {
	oldByID := make(map[string]huesdk.Light, len(old))
	for _, l := range old {
		oldByID[l.ID] = l
	}

	now := time.Now()
	var entries []logEntry
	add := func(l huesdk.Light, what string) {
		entries = append(entries, logEntry{time: now, source: "external", message: fmt.Sprintf("%s %s externally", l.Metadata.Name, what)})
	}

	for _, n := range new {
		o, ok := oldByID[n.ID]
		if !ok {
			continue
		}

		if o.On.On != n.On.On {
			add(n, "turned "+onOff(n.On.On))
		}
		if o.Dimming != nil && n.Dimming != nil && o.Dimming.Brightness != n.Dimming.Brightness {
			add(n, fmt.Sprintf("brightness changed to %.0f%%", n.Dimming.Brightness))
		}
		if (o.Color == nil) != (n.Color == nil) || (o.Color != nil && n.Color != nil && o.Color.XY != n.Color.XY) {
			add(n, "color changed")
		}
		if mirekOf(o) != mirekOf(n) {
			add(n, "color temperature changed")
		}
	}
	return entries
}

// mirekOf reads a light's current mirek value, or 0 if it doesn't
// support color temperature or hasn't reported one yet.
func mirekOf(l huesdk.Light) int {
	if l.ColorTemperature == nil || l.ColorTemperature.Mirek == nil {
		return 0
	}
	return *l.ColorTemperature.Mirek
}

func onOff(on bool) string {
	if on {
		return "on"
	}
	return "off"
}
