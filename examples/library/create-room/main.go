// Command create-room demonstrates creating a room and assigning a
// light's device to it. A room groups one or more devices into a named
// physical space (e.g. "Kitchen"); unlike a zone, each device can
// belong to at most one room, so creating a room with a device that's
// already in one moves it out of its old room.
//
// Usage:
//
//	HUE_BRIDGE_ADDR=192.168.1.10 HUE_APP_KEY=your-app-key \
//	    go run ./examples/library/create-room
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

	device, err := firstLightDevice(ctx, client)
	if err != nil {
		return err
	}

	ref, err := client.CreateRoom(ctx, huesdk.RoomCreate{
		Metadata: huesdk.Metadata{Name: "huesdk-example-room", Archetype: "other"},
		Children: []huesdk.ResourceRef{{RID: device.ID, RType: "device"}},
	})
	if err != nil {
		return fmt.Errorf("create room: %w", err)
	}
	fmt.Printf("created room %s containing device %q\n", ref.RID, device.Metadata.Name)
	return nil
}

// firstLightDevice returns the first device that owns a light service,
// skipping non-light devices (e.g. the bridge itself, which is also a
// "device" resource) so the example always picks something sensible to
// put in a room.
func firstLightDevice(ctx context.Context, client *huesdk.Client) (*huesdk.Device, error) {
	devices, err := client.GetDevices(ctx)
	if err != nil {
		return nil, fmt.Errorf("get devices: %w", err)
	}
	for i := range devices {
		for _, s := range devices[i].Services {
			if s.RType == "light" {
				return &devices[i], nil
			}
		}
	}
	return nil, fmt.Errorf("no light devices found on this bridge")
}
