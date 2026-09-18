package huesdk

import (
	"context"
	"time"

	"github.com/hashicorp/mdns"
)

// hueMDNSService is the mDNS/DNS-SD service type Hue bridges advertise
// themselves under (confirmed via the official docs' "dns-sd -B
// _hue._tcp" example).
const hueMDNSService = "_hue._tcp"

// mdnsQueryFunc matches the shape of mdns.QueryContext, abstracted so
// tests can inject a fake implementation instead of performing real
// multicast DNS queries.
type mdnsQueryFunc func(ctx context.Context, params *mdns.QueryParam) error

// DiscoverMDNS browses the local network for Hue bridges advertising
// themselves over mDNS/Bonjour (the _hue._tcp service), waiting up to
// timeout for responses. It returns all bridges found before the timeout
// or ctx is canceled, whichever comes first.
//
// mDNS discovery depends on multicast UDP reaching the bridge, which not
// all networks (e.g. some VPNs, VLANs, or cloud environments) support; see
// DiscoverCloud or a manually-supplied IP address for alternatives.
func DiscoverMDNS(ctx context.Context, timeout time.Duration) ([]DiscoveredBridge, error) {
	return discoverMDNS(ctx, timeout, mdns.QueryContext)
}

// discoverMDNS is the injectable implementation behind DiscoverMDNS. The
// underlying mdns library never closes params.Entries on its own and
// sends to it are non-blocking, so this function must actively drain the
// channel for as long as the query runs, then drain any values buffered
// between the last read and the query's completion.
func discoverMDNS(ctx context.Context, timeout time.Duration, query mdnsQueryFunc) ([]DiscoveredBridge, error) {
	entries := make(chan *mdns.ServiceEntry, 16)
	done := make(chan error, 1)

	go func() {
		done <- query(ctx, &mdns.QueryParam{
			Service: hueMDNSService,
			Timeout: timeout,
			Entries: entries,
		})
	}()

	var bridges []DiscoveredBridge
	for {
		select {
		case <-ctx.Done():
			return bridges, ctx.Err()

		case entry, ok := <-entries:
			if !ok {
				return bridges, nil
			}
			if bridge, ok := entryToDiscoveredBridge(entry); ok {
				bridges = append(bridges, bridge)
			}

		case err := <-done:
			bridges = append(bridges, drainEntries(entries)...)
			return bridges, err
		}
	}
}

// drainEntries reads any entries already buffered on the channel without
// blocking, converting each to a DiscoveredBridge.
func drainEntries(entries chan *mdns.ServiceEntry) []DiscoveredBridge {
	var bridges []DiscoveredBridge
	for {
		select {
		case entry, ok := <-entries:
			if !ok {
				return bridges
			}
			if bridge, ok := entryToDiscoveredBridge(entry); ok {
				bridges = append(bridges, bridge)
			}
		default:
			return bridges
		}
	}
}

// entryToDiscoveredBridge converts an mDNS service entry into a
// DiscoveredBridge. It returns ok=false if the entry has no usable
// address, in which case it should be skipped rather than reported.
func entryToDiscoveredBridge(entry *mdns.ServiceEntry) (DiscoveredBridge, bool) {
	ip := ""
	switch {
	case entry.AddrV4 != nil:
		ip = entry.AddrV4.String()
	case entry.AddrV6 != nil:
		ip = entry.AddrV6.String()
	default:
		return DiscoveredBridge{}, false
	}
	port := entry.Port
	if port == 0 {
		port = 443
	}
	return DiscoveredBridge{ID: entry.Name, IP: ip, Port: port}, true
}
