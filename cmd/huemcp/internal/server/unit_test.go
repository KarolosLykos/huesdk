package server

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/karoloslykos/huesdk"
)

func TestParseColor(t *testing.T) {
	tests := []struct {
		in        string
		wantXY    *huesdk.XY
		wantMirek *int
	}{
		{in: "red", wantXY: &huesdk.XY{X: 0.7006, Y: 0.2993}},
		{in: "  Red ", wantXY: &huesdk.XY{X: 0.7006, Y: 0.2993}},
		{in: "#ff0000", wantXY: &huesdk.XY{X: 0.7006, Y: 0.2993}},
		{in: "#f00", wantXY: &huesdk.XY{X: 0.7006, Y: 0.2993}},
		{in: "warm white", wantMirek: ptr(370)},
		{in: "daylight", wantMirek: ptr(154)},
		{in: "candle", wantMirek: ptr(500)},
	}
	for _, tt := range tests {
		got, err := parseColor(tt.in)
		if err != nil {
			t.Errorf("parseColor(%q) error = %v", tt.in, err)
			continue
		}
		if tt.wantXY != nil && (got.xy == nil || *got.xy != *tt.wantXY) {
			t.Errorf("parseColor(%q) xy = %v, want %v", tt.in, got.xy, *tt.wantXY)
		}
		if tt.wantMirek != nil && (got.mirek == nil || *got.mirek != *tt.wantMirek) {
			t.Errorf("parseColor(%q) mirek = %v, want %d", tt.in, got.mirek, *tt.wantMirek)
		}
	}
	for _, bad := range []string{"", "octarine", "#12345", "#gggggg"} {
		if _, err := parseColor(bad); err == nil {
			t.Errorf("parseColor(%q) succeeded, want an error", bad)
		}
	}
}

func TestEveryNamedColorParses(t *testing.T) {
	for name := range namedColors {
		if _, err := parseColor(name); err != nil {
			t.Errorf("named color %q: %v", name, err)
		}
	}
	if !strings.Contains(colorNames(), "warm white") || !strings.Contains(colorNames(), "turquoise") {
		t.Errorf("colorNames() = %q", colorNames())
	}
}

func TestKelvinMirek(t *testing.T) {
	for k, want := range map[int]int{2700: 370, 6500: 154, 1000: 500, 10000: 153, 0: 250} {
		if got := kelvinToMirek(k); got != want {
			t.Errorf("kelvinToMirek(%d) = %d, want %d", k, got, want)
		}
	}
	if got := mirekToKelvin(370); got != 2700 {
		t.Errorf("mirekToKelvin(370) = %d, want 2700", got)
	}
}

func TestColorRoundTrip(t *testing.T) {
	for _, hex := range []string{"#ff0000", "#00ff00", "#0000ff", "#ffffff"} {
		r, g, b, _ := parseHex(hex)
		if got := xyToHex(rgbToXY(r, g, b)); got != hex {
			t.Errorf("round trip of %s = %s", hex, got)
		}
	}
}

func TestMatch(t *testing.T) {
	cands := []candidate{
		{id: "a", name: "Living room", kind: "room"},
		{id: "b", name: "Living room lamp", kind: "light"},
		{id: "c", name: "Kitchen", kind: "room"},
		{id: "d", name: "Kitchen", kind: "light", detail: "in Kitchen"},
	}
	tests := []struct {
		query   string
		wantID  string
		wantErr string
	}{
		{"living room", "a", ""},      // exact name beats prefix
		{"LIVING ROOM LAMP", "b", ""}, // case-insensitive
		{"lamp", "b", ""},             // substring
		{"c", "c", ""},                // exact ID
		{"liv", "", "more than one"},  // two prefixes
		{"kitchen", "", "in Kitchen"}, // two exact names, listed with detail
		{"garage", "", `named "garage"`},
		{"", "", "no thing given"},
	}
	for _, tt := range tests {
		got, err := match(tt.query, cands, "thing")
		if tt.wantErr != "" {
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Errorf("match(%q) error = %v, want it to mention %q", tt.query, err, tt.wantErr)
			}
			continue
		}
		if err != nil || got.id != tt.wantID {
			t.Errorf("match(%q) = %v, %v; want id %s", tt.query, got, err, tt.wantID)
		}
	}
}

func TestMatch_SameThingUnderTwoNames(t *testing.T) {
	cands := []candidate{
		{id: "dev-1", name: "Hue lamp", kind: "device"},
		{id: "dev-1", name: "Hue lamp bulb", kind: "device"},
	}
	got, err := match("hue", cands, "device")
	if err != nil || got.id != "dev-1" {
		t.Errorf("match = %v, %v; want dev-1, since both names are the same device", got, err)
	}
}

func TestLimiter(t *testing.T) {
	l := newLimiter(20) // one per 50ms
	ctx := context.Background()
	start := time.Now()
	for range 4 {
		if err := l.wait(ctx); err != nil {
			t.Fatal(err)
		}
	}
	if elapsed := time.Since(start); elapsed < 140*time.Millisecond {
		t.Errorf("4 commands at 20/s took %v, want at least 150ms of spacing", elapsed)
	}

	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	l.next = time.Now().Add(time.Hour)
	if err := l.wait(cancelled); err == nil {
		t.Error("wait with a cancelled context returned nil")
	}
}
