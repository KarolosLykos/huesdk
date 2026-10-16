package ui

import (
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
			entries := logEntriesForEvent(snap, ev)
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

	entries := logEntriesForEvent(snap, ev)
	if len(entries) != 1 || entries[0].message != "Kitchen turned on externally" {
		t.Errorf("entries = %+v, want a single \"Kitchen turned on externally\" entry", entries)
	}
}

func TestLogEntriesForEvent_UnknownLightFallsBackToID(t *testing.T) {
	ev := huesdk.Event{Data: []huesdk.ResourceEvent{
		{ID: "l-missing", RType: "light", Raw: []byte(`{"on":{"on":false}}`)},
	}}

	entries := logEntriesForEvent(snapshot{}, ev)
	if len(entries) != 1 || entries[0].message != "l-missing turned off externally" {
		t.Errorf("entries = %+v, want the raw ID used as the name (not a panic)", entries)
	}
}

func TestLogEntriesForEvent_NonLightResourcesSkipped(t *testing.T) {
	ev := huesdk.Event{Data: []huesdk.ResourceEvent{
		{ID: "gl1", RType: "grouped_light", Raw: []byte(`{"on":{"on":true}}`)},
	}}

	entries := logEntriesForEvent(snapshot{}, ev)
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
