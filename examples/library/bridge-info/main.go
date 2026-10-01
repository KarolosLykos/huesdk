// Command bridge-info demonstrates reading information about a bridge
// and taking a quick inventory of what's connected to it.
//
// Usage:
//
//	HUE_BRIDGE_ADDR=192.168.1.10 HUE_APP_KEY=your-app-key \
//	    go run ./examples/library/bridge-info
package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/karoloslykos/huesdk"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	addr := os.Getenv("HUE_BRIDGE_ADDR")
	appKey := os.Getenv("HUE_APP_KEY")
	if addr == "" || appKey == "" {
		return fmt.Errorf("set HUE_BRIDGE_ADDR and HUE_APP_KEY in the environment")
	}
	client := huesdk.New(addr, huesdk.WithApplicationKey(appKey))
	ctx := context.Background()

	bridges, err := client.GetBridges(ctx)
	if err != nil {
		return fmt.Errorf("get bridges: %w", err)
	}
	for _, b := range bridges {
		fmt.Printf("bridge: id=%s bridge_id=%s\n", b.ID, b.BridgeID)
	}

	devices, err := client.GetDevices(ctx)
	if err != nil {
		return fmt.Errorf("get devices: %w", err)
	}
	fmt.Printf("%d device(s)\n", len(devices))

	lights, err := client.GetLights(ctx)
	if err != nil {
		return fmt.Errorf("get lights: %w", err)
	}
	fmt.Printf("%d light(s)\n", len(lights))

	rooms, err := client.GetRooms(ctx)
	if err != nil {
		return fmt.Errorf("get rooms: %w", err)
	}
	fmt.Printf("%d room(s)\n", len(rooms))

	zones, err := client.GetZones(ctx)
	if err != nil {
		return fmt.Errorf("get zones: %w", err)
	}
	fmt.Printf("%d zone(s)\n", len(zones))

	return nil
}
