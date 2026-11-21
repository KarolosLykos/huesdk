package ui

import (
	"math"
	"testing"
)

func TestHexToXYRange(t *testing.T) {
	for _, hex := range []string{"#ff0000", "#00ff00", "#0000ff", "#ffffff", "#336699"} {
		xy, err := hexToXY(hex)
		if err != nil {
			t.Fatalf("hexToXY(%q) error = %v", hex, err)
		}
		if xy.X < 0 || xy.X > 1 || xy.Y < 0 || xy.Y > 1 {
			t.Errorf("hexToXY(%q) = %+v, want both components in [0,1]", hex, xy)
		}
	}
}

func TestHexToXY_Invalid(t *testing.T) {
	if _, err := hexToXY("not-a-color"); err == nil {
		t.Error("hexToXY(invalid) error = nil, want an error")
	}
}

func TestClampMirek(t *testing.T) {
	cases := map[int]int{
		100: mirekCool,
		153: 153,
		300: 300,
		500: 500,
		900: mirekWarm,
	}
	for in, want := range cases {
		if got := clampMirek(in); got != want {
			t.Errorf("clampMirek(%d) = %d, want %d", in, got, want)
		}
	}
}

func TestMirekToKelvin(t *testing.T) {
	if got := mirekToKelvin(500); got != 2000 {
		t.Errorf("mirekToKelvin(500) = %d, want 2000", got)
	}
	if got := mirekToKelvin(0); got != 0 {
		t.Errorf("mirekToKelvin(0) = %d, want 0", got)
	}
}

func TestHueSatRoundTrip(t *testing.T) {
	for _, tc := range []struct{ hue, sat float64 }{{0, 1}, {120, 0.5}, {240, 0.8}, {300, 0.3}} {
		h, s := xyToHueSat(hueSatToXY(tc.hue, tc.sat))
		if math.Abs(h-tc.hue) > 2 && math.Abs(h-tc.hue) < 358 || math.Abs(s-tc.sat) > 0.03 {
			t.Errorf("round trip (%v, %v) -> (%.1f, %.2f)", tc.hue, tc.sat, h, s)
		}
	}
}

func TestWrapHue(t *testing.T) {
	for in, want := range map[float64]float64{-10: 350, 360: 0, 370: 10, 180: 180} {
		if got := wrapHue(in); got != want {
			t.Errorf("wrapHue(%v) = %v, want %v", in, got, want)
		}
	}
}
