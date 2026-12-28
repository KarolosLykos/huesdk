package ui

import (
	"fmt"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/karoloslykos/huesdk"
)

// defaultLogCapacity is the activity log size when nothing else sets
// one (tests; the real value comes from config.LogHistoryOrDefault).
const defaultLogCapacity = 500

type logEntry struct {
	time    time.Time
	source  string // "you" | "external"
	message string
}

// logPane is the dashboard's bottom strip: a capped, in-memory feed
// (not persisted across runs). It shows the newest entries by default;
// with focus (tab), it scrolls back through the history, and enter
// opens the whole history as a page (activityPage).
type logPane struct {
	entries  []logEntry
	capacity int // 0 means defaultLogCapacity
	offset   int // how many entries the view is scrolled back from the newest
	width    int
	height   int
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
	// While scrolled back, keep the same entries on screen rather than
	// letting each new one push the view along.
	if p.offset > 0 {
		p.offset++
	}
	limit := p.capacity
	if limit <= 0 {
		limit = defaultLogCapacity
	}
	if len(p.entries) > limit {
		p.entries = p.entries[len(p.entries)-limit:]
	}
	p.offset = min(p.offset, max(0, len(p.entries)-1))
}

// scroll moves the view by delta entries (positive = back in time),
// within the history; rows is how many entries fit on screen.
func (p *logPane) scroll(delta, rows int) {
	p.offset = clampOffset(p.offset+delta, len(p.entries), rows)
}

// clampOffset keeps a scroll-back offset where a full screen of rows
// entries still shows.
func clampOffset(offset, total, rows int) int {
	return max(0, min(offset, total-rows))
}

// handleScrollKey applies one of the shared scrolling keys to offset,
// for a view of rows entries out of total, and reports whether k was
// one of them.
func handleScrollKey(k string, offset *int, total, rows int) bool {
	switch k {
	case "up", "k":
		*offset++
	case "down", "j":
		*offset--
	case "pgup", "b":
		*offset += max(1, rows-1)
	case "pgdown", "f":
		*offset -= max(1, rows-1)
	case "home", "g":
		*offset = total
	case "end", "G":
		*offset = 0
	default:
		return false
	}
	*offset = clampOffset(*offset, total, rows)
	return true
}

// header is the strip's title line: "Activity", plus where the view is
// in the history and, with focus, the keys that move it.
func (p *logPane) header(focused bool, rows int) string {
	h := titleStyle.Render("Activity")
	var info []string
	if p.offset > 0 {
		info = append(info, fmt.Sprintf("%d newer below", p.offset))
	}
	switch {
	case focused:
		info = append(info, "↑/↓ pgup/pgdn home/end scroll · enter full history · esc back")
	case len(p.entries) > rows:
		info = append(info, "tab to scroll back")
	}
	if len(info) > 0 {
		h += "  " + helpStyle.Render(strings.Join(info, " · "))
	}
	return h
}

func formatLogEntry(e logEntry) string {
	tag := okStyle.Render("you")
	if e.source == "external" {
		tag = lipgloss.NewStyle().Foreground(huePink).Render("external")
	}
	return fmt.Sprintf("%s  %-8s %s", subtitleStyle.Render(e.time.Format("15:04:05")), tag, e.message)
}

// logWindow renders rows lines of entries, ending offset entries before
// the newest, padded with blank lines to exactly rows.
func logWindow(entries []logEntry, offset, rows int) string {
	if rows < 1 {
		rows = 1
	}
	var lines []string
	if len(entries) == 0 {
		lines = append(lines, helpStyle.Render("no activity yet"))
	} else {
		end := max(0, len(entries)-offset)
		for _, e := range entries[max(0, end-rows):end] {
			lines = append(lines, formatLogEntry(e))
		}
	}
	for len(lines) < rows {
		lines = append(lines, "")
	}
	return strings.Join(lines, "\n")
}

// View renders exactly rows lines so the log box's natural height never
// changes -- deliberately avoiding lipgloss's Height() on the
// surrounding border style, which (like Width()) interacts with Padding
// in ways that bit the main-pane table layout earlier; padding the
// content ourselves sidesteps that entirely.
func (p *logPane) View(rows int) string {
	return logWindow(p.entries, p.offset, rows)
}

// activityPage is the whole activity history in the main pane: the same
// entries as the strip, with far more of them on screen. It reads the
// dashboard's own logPane, so entries arriving while it's open show up
// live.
type activityPage struct {
	log    *logPane
	offset int
	height int
}

func (p *activityPage) Title() string {
	if n := len(p.log.entries); n != 1 {
		return fmt.Sprintf("Activity (%d entries)", n)
	}
	return "Activity (1 entry)"
}

// rows is how many entries fit: the page's height less the pane chrome
// and the blank line and help line under the list.
func (p *activityPage) rows() int {
	if p.height <= 0 {
		return 20
	}
	return max(1, p.height-pageChromeRows-2)
}

func (p *activityPage) Update(msg tea.Msg) (page, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		p.height = msg.Height
	case tea.KeyPressMsg:
		if msg.String() == "esc" {
			return p, pop
		}
		handleScrollKey(msg.String(), &p.offset, len(p.log.entries), p.rows())
	}
	return p, nil
}

func (p *activityPage) View() string {
	help := "↑/↓ scroll · pgup/pgdn page · home/end oldest/newest · esc back"
	if p.offset > 0 {
		help = fmt.Sprintf("%d newer below · ", p.offset) + help
	}
	return logWindow(p.log.entries, p.offset, p.rows()) + "\n\n" + helpStyle.Render(help)
}

// logEntriesForEvent translates one eventstream Event into "external"
// log entries -- the push-based replacement for the old diffLights,
// which compared two full snapshots. An Event's ResourceEvent deltas
// already *are* the diff, so there's nothing to compare: each present
// field on a "light" delta directly produces the same wording diffLights
// used to produce, unless it's the echo of a change huetui itself just
// made through client (see ownChangeLog). A "zigbee_connectivity" delta is logged too, when a
// device becomes unreachable or reachable again (see
// reachabilityLogEntry). Any other resource type (e.g. "grouped_light")
// is skipped -- it's still kept in sync in d.snap (see dashboard.go's
// applyEvent) for other UI reads, just not logged on its own.
func logEntriesForEvent(client *huesdk.Client, snap snapshot, ev huesdk.Event) []logEntry {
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
		delta = ownChanges.strip(client, snap, res.ID, delta)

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
