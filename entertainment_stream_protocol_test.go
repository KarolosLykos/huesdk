package huesdk

import (
	"bytes"
	"testing"
)

// TestEncodeStreamMessage_MatchesOfficialExample reconstructs the exact
// example frame from the official Hue Entertainment API documentation
// (differing only in the sequence byte, which the docs use as 0x07 to
// illustrate the field but which the bridge ignores — encodeStreamMessage
// always emits 0x00 there) to verify every other byte position.
func TestEncodeStreamMessage_MatchesOfficialExample(t *testing.T) {
	got, err := encodeStreamMessage(
		"1a8d99cc-967b-44f2-9202-43f976c0fa6b",
		EntertainmentColorSpaceRGB,
		[]EntertainmentChannelColor{
			{ChannelID: 0, C1: 0xffff, C2: 0x0000, C3: 0x0000}, // red
			{ChannelID: 1, C1: 0x0000, C2: 0x0000, C3: 0xffff}, // blue
		},
	)
	if err != nil {
		t.Fatalf("encodeStreamMessage() error = %v", err)
	}

	want := []byte{}
	want = append(want, "HueStream"...)
	want = append(want, 0x02, 0x00) // version 2.0
	want = append(want, 0x00)       // sequence (docs example uses 0x07; ours is always 0x00)
	want = append(want, 0x00, 0x00) // reserved
	want = append(want, 0x00)       // color space: RGB
	want = append(want, 0x00)       // reserved
	want = append(want, "1a8d99cc-967b-44f2-9202-43f976c0fa6b"...)
	want = append(want, 0x00, 0xff, 0xff, 0x00, 0x00, 0x00, 0x00) // channel 0: red
	want = append(want, 0x01, 0x00, 0x00, 0x00, 0x00, 0xff, 0xff) // channel 1: blue

	if !bytes.Equal(got, want) {
		t.Errorf("encodeStreamMessage() =\n% x\nwant\n% x", got, want)
	}
	if len(got) != 16+36+7*2 {
		t.Errorf("len(got) = %d, want %d", len(got), 16+36+7*2)
	}
}

func TestEncodeStreamMessage_XYBrightnessColorSpaceByte(t *testing.T) {
	got, err := encodeStreamMessage(
		"1a8d99cc-967b-44f2-9202-43f976c0fa6b",
		EntertainmentColorSpaceXYBrightness,
		[]EntertainmentChannelColor{{ChannelID: 0, C1: 1, C2: 2, C3: 3}},
	)
	if err != nil {
		t.Fatalf("encodeStreamMessage() error = %v", err)
	}
	if got[14] != 0x01 {
		t.Errorf("color space byte = %#x, want 0x01", got[14])
	}
}

func TestEncodeStreamMessage_InvalidConfigIDLength(t *testing.T) {
	_, err := encodeStreamMessage("too-short", EntertainmentColorSpaceRGB, []EntertainmentChannelColor{{ChannelID: 0}})
	if err == nil {
		t.Fatal("encodeStreamMessage() error = nil, want error for invalid configID length")
	}
}

func TestEncodeStreamMessage_NoChannels(t *testing.T) {
	_, err := encodeStreamMessage("1a8d99cc-967b-44f2-9202-43f976c0fa6b", EntertainmentColorSpaceRGB, nil)
	if err == nil {
		t.Fatal("encodeStreamMessage() error = nil, want error for zero channels")
	}
}

func TestEncodeStreamMessage_TooManyChannels(t *testing.T) {
	colors := make([]EntertainmentChannelColor, maxStreamChannels+1)
	_, err := encodeStreamMessage("1a8d99cc-967b-44f2-9202-43f976c0fa6b", EntertainmentColorSpaceRGB, colors)
	if err == nil {
		t.Fatal("encodeStreamMessage() error = nil, want error for too many channels")
	}
}

func TestEncodeStreamMessage_MaxChannelsSucceeds(t *testing.T) {
	colors := make([]EntertainmentChannelColor, maxStreamChannels)
	for i := range colors {
		colors[i] = EntertainmentChannelColor{ChannelID: uint8(i)}
	}
	msg, err := encodeStreamMessage("1a8d99cc-967b-44f2-9202-43f976c0fa6b", EntertainmentColorSpaceRGB, colors)
	if err != nil {
		t.Fatalf("encodeStreamMessage() error = %v", err)
	}
	if len(msg) != 16+36+7*maxStreamChannels {
		t.Errorf("len(msg) = %d, want %d", len(msg), 16+36+7*maxStreamChannels)
	}
}
