// Command discovery demonstrates the three ways huesdk can locate a
// bridge on the network — mDNS, Philips' cloud discovery service, and a
// manually-supplied IP address — and the registration flow needed to
// get an application key for whichever bridge is found.
//
// Usage:
//
//	go run ./examples/library/discovery [bridge-ip]
//
// Pass a bridge IP to use the manual method directly. Otherwise this
// tries mDNS first, then falls back to cloud discovery. Press the
// bridge's physical link button before running this command, since
// registration requires it.
//
// Registration only needs to happen once per application, not on every
// run — see connect-with-key for how a real application would reuse a
// saved application key instead of repeating this flow.
//
// For the same flow without writing any Go, see "huectl login" in
// cmd/huectl.
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/karoloslykos/huesdk"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	addr, method, err := findBridge(ctx)
	if err != nil {
		return err
	}
	fmt.Printf("using bridge at %s (found via %s)\n", addr, method)

	client := huesdk.New(addr)

	// Register applies its own default 60s timeout internally, so it
	// gets its own context rather than sharing ctx's discovery budget.
	fmt.Println("press the link button on your Hue Bridge now...")
	result, err := client.Register(context.Background(), "huesdk-example", "discovery")
	if err != nil {
		return fmt.Errorf("register: %w", err)
	}
	fmt.Printf("registered application key: %s\n", result.Username)
	return nil
}

// findBridge tries each of huesdk's three discovery methods in turn,
// stopping at the first that finds a bridge.
func findBridge(ctx context.Context) (addr, method string, err error) {
	// Method 1: a manually-supplied IP — read off your router's DHCP
	// table, or the official Hue app's bridge settings screen. No
	// network call needed, and it always works, but someone has to find
	// the address by hand first.
	if len(os.Args) > 1 {
		return os.Args[1], "manual IP", nil
	}

	// Method 2: mDNS/Bonjour, broadcasting on the local network. Fully
	// automatic, but doesn't work on networks that block multicast UDP
	// (some VPNs, VLANs, guest networks).
	fmt.Println("trying mDNS discovery...")
	mdnsBridges, err := huesdk.DiscoverMDNS(ctx, 5*time.Second)
	if err == nil && len(mdnsBridges) > 0 {
		return mdnsBridges[0].IP, "mDNS", nil
	}

	// Method 3: Philips' cloud discovery service. Works from anywhere
	// with internet access and doesn't need multicast, but requires the
	// bridge to have reported itself to Philips' servers (it does this
	// automatically once online) and won't find a bridge with no
	// internet access.
	fmt.Println("mDNS found nothing, trying cloud discovery...")
	cloudBridges, err := huesdk.DiscoverCloud(ctx)
	if err != nil {
		return "", "", fmt.Errorf("cloud discovery: %w", err)
	}
	if len(cloudBridges) == 0 {
		return "", "", fmt.Errorf("no bridges found via mDNS or cloud discovery; pass a bridge IP as an argument instead")
	}
	return cloudBridges[0].IP, "cloud discovery", nil
}
