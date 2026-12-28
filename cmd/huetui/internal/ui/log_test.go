package ui

import (
	"github.com/charmbracelet/x/ansi"
	"strings"
	"testing"

	"github.com/karoloslykos/huesdk"
)

func TestLogEntriesForEvent(t *testing.T) {
	snap := snapshot{lights: []huesdk.Light{{ID: "l1", Metadata: lightMeta("Living Room Lamp")}}}

	cases := []struct {
		name    string
		delta   string // JSON for the light's ResourceEvent.Raw
		wantLen int
	}{
		{"on/off", `{"on":{"on":true}}`, 1},
		{"brightness", `{"dimming":{"brightness":80}}`, 1},
		{"color", `{"color":{"xy":{"x":0.3,"y":0.3}}}`, 1},
		{"temperature", `{"color_temperature":{"mirek":300,"mirek_valid":true}}`, 1},
		{"multiple fields in one delta", `{"on":{"on":true},"dimming":{"brightness":50}}`, 2},
		{"empty delta", `{}`, 0},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			ev := huesdk.Event{Data: []huesdk.ResourceEvent{
				{ID: "l1", RType: "light", Raw: []byte(c.delta)},
			}}
			entries := logEntriesForEvent(nil, snap, ev)
			if len(entries) != c.wantLen {
				t.Errorf("logEntriesForEvent() = %d entries, want %d (%+v)", len(entries), c.wantLen, entries)
			}
			for _, e := range entries {
				if e.source != "external" {
					t.Errorf("entry source = %q, want external", e.source)
				}
			}
		})
	}
}

func TestLogEntriesForEvent_UsesLightNameFromSnapshot(t *testing.T) {
	snap := snapshot{lights: []huesdk.Light{{ID: "l1", Metadata: lightMeta("Kitchen")}}}
	ev := huesdk.Event{Data: []huesdk.ResourceEvent{
		{ID: "l1", RType: "light", Raw: []byte(`{"on":{"on":true}}`)},
	}}

	entries := logEntriesForEvent(nil, snap, ev)
	if len(entries) != 1 || entries[0].message != "Kitchen turned on externally" {
		t.Errorf("entries = %+v, want a single \"Kitchen turned on externally\" entry", entries)
	}
}

func TestLogEntriesForEvent_UnknownLightFallsBackToID(t *testing.T) {
	ev := huesdk.Event{Data: []huesdk.ResourceEvent{
		{ID: "l-missing", RType: "light", Raw: []byte(`{"on":{"on":false}}`)},
	}}

	entries := logEntriesForEvent(nil, snapshot{}, ev)
	if len(entries) != 1 || entries[0].message != "l-missing turned off externally" {
		t.Errorf("entries = %+v, want the raw ID used as the name (not a panic)", entries)
	}
}

func TestLogEntriesForEvent_NonLightResourcesSkipped(t *testing.T) {
	ev := huesdk.Event{Data: []huesdk.ResourceEvent{
		{ID: "gl1", RType: "grouped_light", Raw: []byte(`{"on":{"on":true}}`)},
	}}

	entries := logEntriesForEvent(nil, snapshot{}, ev)
	if len(entries) != 0 {
		t.Errorf("entries = %+v, want none for a non-light resource", entries)
	}
}

func lightMeta(name string) struct {
	Name      string `json:"name"`
	Archetype string `json:"archetype,omitempty"`
} {
	return struct {
		Name      string `json:"name"`
		Archetype string `json:"archetype,omitempty"`
	}{Name: name}
}

func filledLog(n int) *logPane {
	p := &logPane{}
	for i := range n {
		p.appendf("you", "event %d", i)
	}
	return p
}

func TestLogPane_CapacityTrimsOldest(t *testing.T) {
	p := &logPane{capacity: 5}
	for i := range 8 {
		p.appendf("you", "event %d", i)
	}
	if len(p.entries) != 5 || p.entries[0].message != "event 3" {
		t.Errorf("entries = %d, oldest %q; want 5, oldest \"event 3\"", len(p.entries), p.entries[0].message)
	}
	if got := len(filledLog(defaultLogCapacity + 10).entries); got != defaultLogCapacity {
		t.Errorf("unset capacity kept %d, want %d", got, defaultLogCapacity)
	}
}

func TestLogPane_ScrollBackStaysPutAsEventsArrive(t *testing.T) {
	p := filledLog(10)
	p.scroll(4, 3) // view ends at event 5
	if !strings.Contains(p.View(3), "event 5") || strings.Contains(p.View(3), "event 9") {
		t.Fatalf("scrolled view =\n%s", p.View(3))
	}
	p.appendf("external", "event 10")
	if !strings.Contains(p.View(3), "event 5") || p.offset != 5 {
		t.Errorf("a new event moved a scrolled-back view (offset %d):\n%s", p.offset, p.View(3))
	}
	if h := ansi.Strip(p.header(false, 3)); !strings.Contains(h, "5 newer below") {
		t.Errorf("header = %q", h)
	}
}

func TestHandleScrollKey_Clamps(t *testing.T) {
	offset := 0
	handleScrollKey("home", &offset, 10, 3)
	if offset != 7 {
		t.Errorf("home = %d, want 7 (oldest screenful)", offset)
	}
	handleScrollKey("up", &offset, 10, 3)
	if offset != 7 {
		t.Errorf("scrolling past the oldest = %d, want 7", offset)
	}
	handleScrollKey("end", &offset, 10, 3)
	handleScrollKey("down", &offset, 10, 3)
	if offset != 0 {
		t.Errorf("scrolling past the newest = %d, want 0", offset)
	}
	if handleScrollKey("x", &offset, 10, 3) {
		t.Error("x was treated as a scroll key")
	}
}

func TestDashboard_TabFocusesLogAndScrolls(t *testing.T) {
	d := newDashboard(nil, "addr", snapshot{}, 110, 40)
	for i := range 10 {
		d.log.appendf("you", "event %d", i)
	}
	if !strings.Contains(ansi.Strip(d.View()), "tab to scroll back") {
		t.Error("unfocused strip with hidden history should hint at tab")
	}

	d.Update(key("tab"))
	d.Update(key("tab"))
	if d.focus != focusLog {
		t.Fatalf("focus = %v after two tabs, want focusLog", d.focus)
	}
	d.Update(key("up"))
	d.Update(key("up"))
	if out := ansi.Strip(d.View()); !strings.Contains(out, "event 7") || strings.Contains(out, "event 9") || !strings.Contains(out, "2 newer below") {
		t.Errorf("scrolled strip:\n%s", out)
	}

	d.Update(d.Update(key("enter"))())
	ap, ok := d.stack[len(d.stack)-1].(*activityPage)
	if !ok {
		t.Fatalf("enter pushed %T, want *activityPage", d.stack[len(d.stack)-1])
	}
	if out := ansi.Strip(d.View()); !strings.Contains(out, "event 0") || !strings.Contains(out, "Activity (10 entries)") {
		t.Errorf("full history page should show everything:\n%s", out)
	}
	d.log.appendf("external", "live event")
	if !strings.Contains(ansi.Strip(ap.View()), "live event") && ap.offset == 0 {
		t.Error("new entries don't reach an open history page")
	}
	d.Update(d.Update(key("esc"))())
	if len(d.stack) != 1 || d.focus != focusLog {
		t.Errorf("esc should close the page back to the focused strip (stack %d, focus %v)", len(d.stack), d.focus)
	}
	d.Update(key("esc"))
	if d.focus != focusMain {
		t.Errorf("esc on the strip should hand focus back to the main pane, got %v", d.focus)
	}
}
