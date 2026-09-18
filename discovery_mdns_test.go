package huesdk

import (
	"context"
	"errors"
	"net"
	"testing"
	"time"

	"github.com/hashicorp/mdns"
)

// Real mDNS discovery requires multicast UDP and a responding bridge on
// the network, so it isn't covered by unit tests here. These tests
// exercise discoverMDNS's entry-parsing and cancellation logic via an
// injected fake query function; end-to-end mDNS discovery is validated by
// the integration tests in discovery_mdns_integration_test.go.

func TestDiscoverMDNS_ParsesEntries(t *testing.T) {
	fakeQuery := func(ctx context.Context, params *mdns.QueryParam) error {
		params.Entries <- &mdns.ServiceEntry{
			Name:   "Philips-Hue-ABC123._hue._tcp.local.",
			Port:   443,
			AddrV4: net.ParseIP("192.168.1.50"),
		}
		params.Entries <- &mdns.ServiceEntry{
			Name:   "Philips-Hue-DEF456._hue._tcp.local.",
			Port:   443,
			AddrV6: net.ParseIP("fe80::1"),
		}
		return nil
	}

	bridges, err := discoverMDNS(context.Background(), time.Second, fakeQuery)
	if err != nil {
		t.Fatalf("discoverMDNS() error = %v", err)
	}
	if len(bridges) != 2 {
		t.Fatalf("len(bridges) = %d, want 2", len(bridges))
	}
	if want := (DiscoveredBridge{ID: "Philips-Hue-ABC123._hue._tcp.local.", IP: "192.168.1.50", Port: 443}); bridges[0] != want {
		t.Errorf("bridges[0] = %+v, want %+v", bridges[0], want)
	}
	if bridges[1].IP != "fe80::1" {
		t.Errorf("bridges[1].IP = %q, want %q", bridges[1].IP, "fe80::1")
	}
}

func TestDiscoverMDNS_SkipsEntriesWithoutAddress(t *testing.T) {
	fakeQuery := func(ctx context.Context, params *mdns.QueryParam) error {
		params.Entries <- &mdns.ServiceEntry{Name: "no-address._hue._tcp.local.", Port: 443}
		return nil
	}

	bridges, err := discoverMDNS(context.Background(), time.Second, fakeQuery)
	if err != nil {
		t.Fatalf("discoverMDNS() error = %v", err)
	}
	if len(bridges) != 0 {
		t.Errorf("len(bridges) = %d, want 0 for an entry with no address", len(bridges))
	}
}

func TestDiscoverMDNS_NoResultsWithinTimeout(t *testing.T) {
	fakeQuery := func(ctx context.Context, params *mdns.QueryParam) error {
		return nil
	}

	bridges, err := discoverMDNS(context.Background(), time.Second, fakeQuery)
	if err != nil {
		t.Fatalf("discoverMDNS() error = %v", err)
	}
	if len(bridges) != 0 {
		t.Errorf("len(bridges) = %d, want 0", len(bridges))
	}
}

func TestDiscoverMDNS_QueryError(t *testing.T) {
	wantErr := errors.New("network unreachable")
	fakeQuery := func(ctx context.Context, params *mdns.QueryParam) error {
		return wantErr
	}

	_, err := discoverMDNS(context.Background(), time.Second, fakeQuery)
	if !errors.Is(err, wantErr) {
		t.Errorf("discoverMDNS() error = %v, want %v", err, wantErr)
	}
}

func TestDiscoverMDNS_ContextCanceledReturnsPromptly(t *testing.T) {
	blockUntilCanceled := make(chan struct{})
	fakeQuery := func(ctx context.Context, params *mdns.QueryParam) error {
		<-ctx.Done()
		close(blockUntilCanceled)
		return ctx.Err()
	}

	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		time.Sleep(20 * time.Millisecond)
		cancel()
	}()

	start := time.Now()
	_, err := discoverMDNS(ctx, time.Minute, fakeQuery)
	elapsed := time.Since(start)

	if err == nil {
		t.Fatal("discoverMDNS() error = nil, want context error")
	}
	if elapsed > 500*time.Millisecond {
		t.Errorf("discoverMDNS() took %v after cancellation, want prompt return", elapsed)
	}

	<-blockUntilCanceled // ensure the injected query observed cancellation too
}

func TestDiscoverMDNS_DrainsBufferedEntriesAfterQueryReturns(t *testing.T) {
	fakeQuery := func(ctx context.Context, params *mdns.QueryParam) error {
		// Simulate entries that arrived just before the query completed.
		params.Entries <- &mdns.ServiceEntry{Name: "late-entry._hue._tcp.local.", Port: 443, AddrV4: net.ParseIP("10.0.0.5")}
		return nil
	}

	bridges, err := discoverMDNS(context.Background(), time.Second, fakeQuery)
	if err != nil {
		t.Fatalf("discoverMDNS() error = %v", err)
	}
	if len(bridges) != 1 || bridges[0].IP != "10.0.0.5" {
		t.Errorf("bridges = %+v, want a single entry with IP 10.0.0.5", bridges)
	}
}

func TestEntryToDiscoveredBridge_DefaultsPortTo443(t *testing.T) {
	entry := &mdns.ServiceEntry{Name: "no-port._hue._tcp.local.", AddrV4: net.ParseIP("192.168.1.60")}

	bridge, ok := entryToDiscoveredBridge(entry)
	if !ok {
		t.Fatal("entryToDiscoveredBridge() ok = false, want true")
	}
	if bridge.Port != 443 {
		t.Errorf("bridge.Port = %d, want 443 (default per DiscoveredBridge.Port's documented contract)", bridge.Port)
	}
}
