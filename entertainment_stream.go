package huesdk

import (
	"context"
	"encoding/hex"
	"fmt"
	"net"

	"github.com/pion/dtls/v3"
)

// entertainmentStreamPort is the fixed UDP port the Hue bridge listens on
// for DTLS Entertainment streaming, per the official API spec.
const entertainmentStreamPort = "2100"

// EntertainmentStream is an open DTLS session to a bridge for streaming
// real-time color updates to an entertainment configuration's channels.
// Create one with Client.DialEntertainmentStream.
type EntertainmentStream struct {
	conn net.Conn
}

// DialEntertainmentStream opens a DTLS streaming session to the bridge
// for real-time color updates, per the Hue Entertainment API.
//
// Before calling this, call Client.StartEntertainmentStream and wait for
// the configuration's Status to become "active" (poll
// GetEntertainmentConfiguration) — the bridge rejects DTLS connections
// for configurations that haven't been started. After streaming, call
// Client.StopEntertainmentStream and Close the returned stream.
//
// clientKey is the 32-character hex client key from Register (see
// RegistrationResult.ClientKey), used as the DTLS pre-shared key. It is
// not stored on Client, so callers must persist it themselves — unlike
// the application key, the bridge cannot re-issue a lost client key.
//
// ctx bounds the ApplicationID lookup that precedes the DTLS handshake,
// but not the handshake itself: the underlying pion/dtls DialWithOptions
// call has no context-aware variant as of the version this SDK depends
// on. Use Conn().SetDeadline if you need the handshake itself to time
// out.
func (c *Client) DialEntertainmentStream(ctx context.Context, clientKey string) (*EntertainmentStream, error) {
	psk, err := hex.DecodeString(clientKey)
	if err != nil {
		return nil, fmt.Errorf("huesdk: client key must be a 32-character hex string: %w", err)
	}

	appID, err := c.ApplicationID(ctx)
	if err != nil {
		return nil, fmt.Errorf("huesdk: resolve application id: %w", err)
	}

	udpAddr, err := net.ResolveUDPAddr("udp", net.JoinHostPort(c.addr, entertainmentStreamPort))
	if err != nil {
		return nil, fmt.Errorf("huesdk: resolve bridge streaming address: %w", err)
	}

	// Per the official spec, the bridge only supports DTLS 1.2 with the
	// PSK key exchange and TLS_PSK_WITH_AES_128_GCM_SHA256 — no other
	// cipher suite is negotiable.
	conn, err := dtls.DialWithOptions("udp", udpAddr,
		dtls.WithPSK(func([]byte) ([]byte, error) { return psk, nil }),
		dtls.WithPSKIdentityHint([]byte(appID)),
		dtls.WithCipherSuites(dtls.TLS_PSK_WITH_AES_128_GCM_SHA256),
	)
	if err != nil {
		return nil, fmt.Errorf("huesdk: DTLS handshake with bridge streaming port: %w", err)
	}

	return &EntertainmentStream{conn: conn}, nil
}

// Send transmits one frame of channel colors for configID (the
// EntertainmentConfiguration.ID being streamed to).
//
// Per the Hue Entertainment API, send frames continuously — recommended
// 50-60Hz — for the duration of the session: the bridge closes the
// connection after 10 seconds of inactivity, and UDP delivery isn't
// guaranteed, so repeating unchanged frames is expected, not wasteful.
func (s *EntertainmentStream) Send(configID string, colorSpace EntertainmentColorSpace, colors []EntertainmentChannelColor) error {
	msg, err := encodeStreamMessage(configID, colorSpace, colors)
	if err != nil {
		return err
	}
	if _, err := s.conn.Write(msg); err != nil {
		return fmt.Errorf("huesdk: send entertainment stream frame: %w", err)
	}
	return nil
}

// Close ends the DTLS session. Callers should also call
// Client.StopEntertainmentStream so the bridge marks the entertainment
// configuration inactive immediately, rather than waiting for its 10
// second inactivity timeout.
func (s *EntertainmentStream) Close() error {
	return s.conn.Close()
}

// Conn returns the underlying DTLS connection, for callers that need
// direct access (e.g. SetDeadline, or reading alert-level errors the
// bridge sends on handshake failure).
func (s *EntertainmentStream) Conn() net.Conn {
	return s.conn
}
