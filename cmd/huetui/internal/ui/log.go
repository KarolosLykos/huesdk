package ui

import (
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/lipgloss"
	"github.com/karoloslykos/huesdk"
)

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

// logEntriesForEvent translates one eventstream Event into "external"
// log entries -- the push-based replacement for the old diffLights,
// which compared two full snapshots. An Event's ResourceEvent deltas
// already *are* the diff, so there's nothing to compare: each present
// field on a "light" delta directly produces the same wording diffLights
// used to produce. A "zigbee_connectivity" delta is logged too, when a
// device becomes unreachable or reachable again (see
// reachabilityLogEntry). Any other resource type (e.g. "grouped_light")
// is skipped -- it's still kept in sync in d.snap (see dashboard.go's
// applyEvent) for other UI reads, just not logged on its own.
func logEntriesForEvent(snap snapshot, ev huesdk.Event) []logEntry {
	now := time.Now()
	var entries []logEntry
	add := func(name, what string) {
		entries = append(entries, logEntry{time: now, source: "external", message: fmt.Sprintf("%s %s externally", name, what)})
	}

	for _, res := range ev.Data {
		if res.RType == "zigbee_connectivity" {
			if msg := reachabilityLogEntry(snap, res); msg != "" {
				entries = append(entries, logEntry{time: now, source: "external", message: msg})
			}
			continue
		}
		if res.RType != "light" {
			continue
		}
		var delta huesdk.LightEvent
		if err := res.Decode(&delta); err != nil {
			continue
		}

		name := lightNameInSnapshot(snap, res.ID)
		if delta.On != nil {
			add(name, "turned "+onOff(delta.On.On))
		}
		if delta.Dimming != nil {
			add(name, fmt.Sprintf("brightness changed to %.0f%%", delta.Dimming.Brightness))
		}
		if delta.Color != nil {
			add(name, "color changed")
		}
		if delta.ColorTemperature != nil {
			add(name, "color temperature changed")
		}
	}
	return entries
}

// lightNameInSnapshot resolves a light ID to its name, or the ID itself
// if it's not (or no longer) in snap.
func lightNameInSnapshot(snap snapshot, id string) string {
	for _, l := range snap.lights {
		if l.ID == id {
			return l.Metadata.Name
		}
	}
	return id
}

func onOff(on bool) string {
	if on {
		return "on"
	}
	return "off"
}
