package ui

import (
	"testing"

	"github.com/karoloslykos/huesdk"
)

func mirekPtr(v int) *int { return &v }

func TestDiffLights(t *testing.T) {
	base := huesdk.Light{
		ID:       "l1",
		Metadata: lightMeta("Living Room Lamp"),
		On:       huesdk.OnState{On: false},
		Dimming:  &huesdk.Dimming{Brightness: 50},
	}

	cases := []struct {
		name    string
		mutate  func(l huesdk.Light) huesdk.Light
		wantLen int
	}{
		{"no change", func(l huesdk.Light) huesdk.Light { return l }, 0},
		{"on/off", func(l huesdk.Light) huesdk.Light { l.On.On = true; return l }, 1},
		{"brightness", func(l huesdk.Light) huesdk.Light { l.Dimming = &huesdk.Dimming{Brightness: 80}; return l }, 1},
		{"color appears", func(l huesdk.Light) huesdk.Light {
			l.Color = &struct {
				XY        huesdk.XY `json:"xy"`
				GamutType string    `json:"gamut_type,omitempty"`
			}{XY: huesdk.XY{X: 0.3, Y: 0.3}}
			return l
		}, 1},
		{"temperature changes", func(l huesdk.Light) huesdk.Light {
			l.ColorTemperature = &struct {
				Mirek      *int `json:"mirek"`
				MirekValid bool `json:"mirek_valid,omitempty"`
			}{Mirek: mirekPtr(300)}
			return l
		}, 1},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			old := []huesdk.Light{base}
			new := []huesdk.Light{c.mutate(base)}
			entries := diffLights(old, new)
			if len(entries) != c.wantLen {
				t.Errorf("diffLights() = %d entries, want %d (%+v)", len(entries), c.wantLen, entries)
			}
			for _, e := range entries {
				if e.source != "external" {
					t.Errorf("entry source = %q, want external", e.source)
				}
			}
		})
	}
}

func TestDiffLights_StructuralChangesSkipped(t *testing.T) {
	old := []huesdk.Light{{ID: "l1", Metadata: lightMeta("A"), On: huesdk.OnState{On: false}}}
	new := []huesdk.Light{{ID: "l2", Metadata: lightMeta("B"), On: huesdk.OnState{On: true}}}

	entries := diffLights(old, new)
	if len(entries) != 0 {
		t.Errorf("diffLights() with no matching IDs = %+v, want no entries (not a panic)", entries)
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
