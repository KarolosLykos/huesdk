package cmd

import "testing"

func TestParseHexColor(t *testing.T) {
	tests := []struct {
		in                  string
		wantR, wantG, wantB uint16
	}{
		{"ff0000", 0xffff, 0x0000, 0x0000},
		{"#ff0000", 0xffff, 0x0000, 0x0000},
		{"00ff00", 0x0000, 0xffff, 0x0000},
		{"0000ff", 0x0000, 0x0000, 0xffff},
		{"000000", 0, 0, 0},
		{"FFFFFF", 0xffff, 0xffff, 0xffff},
		{"8040c0", 0x8080, 0x4040, 0xc0c0},
	}
	for _, tt := range tests {
		got, err := parseHexColor(tt.in)
		if err != nil {
			t.Errorf("parseHexColor(%q) error = %v", tt.in, err)
			continue
		}
		if got[0] != tt.wantR || got[1] != tt.wantG || got[2] != tt.wantB {
			t.Errorf("parseHexColor(%q) = %v, want [%#x %#x %#x]", tt.in, got, tt.wantR, tt.wantG, tt.wantB)
		}
	}
}

func TestParseHexColor_InvalidLength(t *testing.T) {
	for _, in := range []string{"", "fff", "ff00000", "#ff00"} {
		if _, err := parseHexColor(in); err == nil {
			t.Errorf("parseHexColor(%q) error = nil, want error", in)
		}
	}
}

func TestParseHexColor_InvalidHex(t *testing.T) {
	if _, err := parseHexColor("zzzzzz"); err == nil {
		t.Error("parseHexColor(\"zzzzzz\") error = nil, want error")
	}
}
