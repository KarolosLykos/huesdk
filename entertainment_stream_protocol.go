package huesdk

import (
	"encoding/binary"
	"fmt"
)

// EntertainmentColorSpace selects how the three color components of an
// EntertainmentChannelColor are interpreted in a streamed frame.
type EntertainmentColorSpace byte

const (
	// EntertainmentColorSpaceRGB interprets each channel's three
	// components as red, green, blue.
	EntertainmentColorSpaceRGB EntertainmentColorSpace = 0x00
	// EntertainmentColorSpaceXYBrightness interprets each channel's
	// three components as CIE x, y, and brightness. This is
	// hardware-independent and recommended over RGB for color accuracy
	// across different lamp gamuts.
	EntertainmentColorSpaceXYBrightness EntertainmentColorSpace = 0x01
)

// EntertainmentChannelColor is one channel's target color within a
// streamed frame, matching an EntertainmentChannel.ChannelID from the
// entertainment configuration being streamed to.
type EntertainmentChannelColor struct {
	ChannelID uint8
	// C1, C2, C3 are the three 16-bit color components. Their meaning
	// depends on the stream's color space: R, G, B for
	// EntertainmentColorSpaceRGB, or X, Y, Brightness for
	// EntertainmentColorSpaceXYBrightness.
	C1, C2, C3 uint16
}

// maxStreamChannels is the maximum number of channels the Hue
// Entertainment streaming protocol supports in a single message, per the
// official API spec.
const maxStreamChannels = 20

// entertainmentConfigIDLen is the fixed length of a CLIP v2 UUID as sent
// in a stream message header (the 36-character string form, including
// dashes — not raw 16-byte UUID bytes).
const entertainmentConfigIDLen = 36

// encodeStreamMessage builds one "HueStream" protocol v2.0 frame for the
// given entertainment configuration ID and channel colors, per the
// official Hue Entertainment API spec (protocol name, version, sequence,
// reserved bytes, color space, the 36-byte configuration UUID, then one
// 7-byte block per channel: 1 byte channel ID + 3 big-endian uint16
// color components).
func encodeStreamMessage(configID string, colorSpace EntertainmentColorSpace, colors []EntertainmentChannelColor) ([]byte, error) {
	if len(configID) != entertainmentConfigIDLen {
		return nil, fmt.Errorf("huesdk: entertainment configuration id must be a %d-character UUID, got %d characters", entertainmentConfigIDLen, len(configID))
	}
	if len(colors) == 0 {
		return nil, fmt.Errorf("huesdk: at least one channel color is required")
	}
	if len(colors) > maxStreamChannels {
		return nil, fmt.Errorf("huesdk: at most %d channels supported per message, got %d", maxStreamChannels, len(colors))
	}

	buf := make([]byte, 0, 16+entertainmentConfigIDLen+7*len(colors))
	buf = append(buf, "HueStream"...) // protocol name (9 bytes)
	buf = append(buf, 0x02, 0x00)     // version: major 2, minor 0
	buf = append(buf, 0x00)           // sequence id (ignored by the bridge)
	buf = append(buf, 0x00, 0x00)     // reserved
	buf = append(buf, byte(colorSpace))
	buf = append(buf, 0x00) // reserved
	buf = append(buf, configID...)

	for _, c := range colors {
		buf = append(buf, c.ChannelID)
		buf = binary.BigEndian.AppendUint16(buf, c.C1)
		buf = binary.BigEndian.AppendUint16(buf, c.C2)
		buf = binary.BigEndian.AppendUint16(buf, c.C3)
	}
	return buf, nil
}
