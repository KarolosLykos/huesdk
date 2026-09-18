// Command getting-started demonstrates the full connect-and-read flow for
// huesdk: locating a bridge (trying mDNS, then cloud discovery, then
// falling back to a manually-supplied IP), registering an application key
// via the link-button flow, and reading bridge and light information.
//
// Usage:
//
//	go run ./examples/getting-started [bridge-ip]
//
// If bridge-ip is omitted, the example tries mDNS and cloud discovery
// first. Press the bridge's physical link button before running this
// command, since registration requires it.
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
	discoverCtx, discoverCancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer discoverCancel()

	addr, err := findBridge(discoverCtx)
	if err != nil {
		return fmt.Errorf("find bridge: %w", err)
	}
	fmt.Printf("using bridge at %s\n", addr)

	client := huesdk.New(addr)

	// Register applies its own default 60s timeout internally, so it gets
	// its own context rather than sharing discoverCtx's budget.
	fmt.Println("press the link button on your Hue Bridge now...")
	result, err := client.Register(context.Background(), "huesdk-example", "getting-started")
	if err != nil {
		return fmt.Errorf("register: %w", err)
	}
	fmt.Printf("registered application key: %s\n", result.Username)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	bridges, err := client.GetBridges(ctx)
	if err != nil {
		return fmt.Errorf("get bridges: %w", err)
	}
	for _, b := range bridges {
		fmt.Printf("bridge: id=%s bridge_id=%s\n", b.ID, b.BridgeID)
	}

	lights, err := client.GetLights(ctx)
	if err != nil {
		return fmt.Errorf("get lights: %w", err)
	}
	fmt.Printf("found %d light(s):\n", len(lights))
	for _, l := range lights {
		state := "off"
		if l.On.On {
			state = "on"
		}
		fmt.Printf("  - %s (%s): %s\n", l.Metadata.Name, l.ID, state)
	}

	ent, err := client.GetEntertainments(ctx)
	if err != nil {
		return fmt.Errorf("get entertainments: %w", err)
	}

	fmt.Println(ent)
	return nil
}

// findBridge locates a bridge address using the command-line argument if
// given, otherwise trying mDNS discovery and falling back to cloud
// discovery.
func findBridge(ctx context.Context) (string, error) {
	if len(os.Args) > 1 {
		return os.Args[1], nil
	}

	fmt.Println("no bridge IP given, trying mDNS discovery...")
	mdnsBridges, err := huesdk.DiscoverMDNS(ctx, 5*time.Second)
	if err == nil && len(mdnsBridges) > 0 {
		return mdnsBridges[0].IP, nil
	}

	fmt.Println("mDNS discovery found nothing, trying cloud discovery...")
	cloudBridges, err := huesdk.DiscoverCloud(ctx)
	if err != nil {
		return "", fmt.Errorf("cloud discovery: %w", err)
	}
	if len(cloudBridges) == 0 {
		return "", fmt.Errorf("no bridges found via mDNS or cloud discovery; pass a bridge IP as an argument instead")
	}
	return cloudBridges[0].IP, nil
}
