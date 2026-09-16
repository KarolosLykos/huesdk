// Package huesdk is a client library for the Philips Hue API v2 (CLIP v2).
//
// It covers locating a bridge on the network, registering an application
// with the bridge's link-button flow, and reading bridge and light
// resources. Mutating calls (turning lights on/off, changing scenes, etc.)
// are not yet implemented.
//
// # Basic usage
//
//	ctx := context.Background()
//
//	// Find a bridge. Any of the three discovery paths works:
//	bridges, err := huesdk.DiscoverCloud(ctx)
//	// or: huesdk.DiscoverMDNS(ctx, 5*time.Second)
//	// or: skip discovery and use a known IP directly.
//
//	client := huesdk.New(bridges[0].IP)
//
//	// Press the physical link button on the bridge, then:
//	result, err := client.Register(ctx, "my-app", "my-laptop")
//	client.SetApplicationKey(result.Username)
//
//	lights, err := client.GetLights(ctx)
//
// # Security
//
// By default, Client skips TLS certificate verification for the local
// bridge connection. Hue bridges present a certificate that does not
// validate against their LAN IP address under normal Go TLS verification,
// so most Hue client libraries treat this as an accepted tradeoff for a
// LAN-local device. Use WithHTTPClient to supply a transport with stricter
// verification (e.g. pinning the bridge's certificate) if required.
package huesdk
