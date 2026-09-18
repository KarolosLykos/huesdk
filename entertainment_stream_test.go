package huesdk

import (
	"bytes"
	"context"
	"net"
	"net/http"
	"testing"
	"time"

	"github.com/pion/dtls/v3"
)

// TestEntertainmentStream_SendOverRealDTLSConnection verifies the DTLS
// PSK wiring against a real (local, loopback) pion/dtls server, using
// the exact same dtls.DialWithOptions call pattern DialEntertainmentStream
// uses in production. This can't exercise DialEntertainmentStream itself
// (it hardcodes the bridge's fixed streaming port, 2100), but it does
// prove the handshake and Send's wire format work with the pion/dtls
// version this SDK depends on, without needing a real bridge.
func TestEntertainmentStream_SendOverRealDTLSConnection(t *testing.T) {
	psk := []byte("0123456789abcdef") // 16 bytes, like a decoded client key
	identity := []byte("test-application-id")

	listener, err := dtls.ListenWithOptions("udp", &net.UDPAddr{IP: net.ParseIP("127.0.0.1"), Port: 0},
		dtls.WithPSK(func([]byte) ([]byte, error) { return psk, nil }),
		dtls.WithPSKIdentityHint(identity),
		dtls.WithCipherSuites(dtls.TLS_PSK_WITH_AES_128_GCM_SHA256),
	)
	if err != nil {
		t.Fatalf("dtls.ListenWithOptions() error = %v", err)
	}
	defer listener.Close()

	received := make(chan []byte, 1)
	serverErr := make(chan error, 1)
	go func() {
		conn, err := listener.Accept()
		if err != nil {
			serverErr <- err
			return
		}
		defer conn.Close()
		buf := make([]byte, 1024)
		n, err := conn.Read(buf)
		if err != nil {
			serverErr <- err
			return
		}
		received <- append([]byte(nil), buf[:n]...)
	}()

	clientConn, err := dtls.DialWithOptions("udp", listener.Addr().(*net.UDPAddr),
		dtls.WithPSK(func([]byte) ([]byte, error) { return psk, nil }),
		dtls.WithPSKIdentityHint(identity),
		dtls.WithCipherSuites(dtls.TLS_PSK_WITH_AES_128_GCM_SHA256),
	)
	if err != nil {
		t.Fatalf("dtls.DialWithOptions() error = %v", err)
	}
	stream := &EntertainmentStream{conn: clientConn}
	defer stream.Close()

	const configID = "1a8d99cc-967b-44f2-9202-43f976c0fa6b"
	colors := []EntertainmentChannelColor{{ChannelID: 0, C1: 1, C2: 2, C3: 3}}
	if err := stream.Send(configID, EntertainmentColorSpaceRGB, colors); err != nil {
		t.Fatalf("Send() error = %v", err)
	}

	want, err := encodeStreamMessage(configID, EntertainmentColorSpaceRGB, colors)
	if err != nil {
		t.Fatalf("encodeStreamMessage() error = %v", err)
	}

	select {
	case got := <-received:
		if !bytes.Equal(got, want) {
			t.Errorf("server received:\n% x\nwant\n% x", got, want)
		}
	case err := <-serverErr:
		t.Fatalf("server error = %v", err)
	case <-time.After(5 * time.Second):
		t.Fatal("timed out waiting for the server to receive a frame")
	}
}

func TestEntertainmentStream_Conn(t *testing.T) {
	stream := &EntertainmentStream{conn: &net.UDPConn{}}
	if stream.Conn() == nil {
		t.Error("Conn() = nil, want the underlying connection")
	}
}

func TestDialEntertainmentStream_InvalidClientKey(t *testing.T) {
	c := New("192.0.2.1")

	_, err := c.DialEntertainmentStream(context.Background(), "not-hex")
	if err == nil {
		t.Fatal("DialEntertainmentStream() error = nil, want error for invalid client key")
	}
}

func TestDialEntertainmentStream_ApplicationIDFailure(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
	})

	_, err := c.DialEntertainmentStream(context.Background(), "0123456789abcdef0123456789abcdef")
	if err == nil {
		t.Fatal("DialEntertainmentStream() error = nil, want error when ApplicationID fails")
	}
}
