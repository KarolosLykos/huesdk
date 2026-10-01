// Command turn-on-light demonstrates the smallest possible light
// control: connect with an already-known application key, find the
// first light, and turn it on. See connect-with-key for why no
// discovery or registration happens here.
//
// Usage:
//
//	HUE_BRIDGE_ADDR=192.168.1.10 HUE_APP_KEY=your-app-key \
//	    go run ./examples/library/turn-on-light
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

	lights, err := client.GetLights(ctx)
	if err != nil {
		return fmt.Errorf("get lights: %w", err)
	}
	if len(lights) == 0 {
		return fmt.Errorf("no lights found on this bridge")
	}
	light := lights[0]

	_, err = client.UpdateLight(ctx, light.ID, huesdk.LightUpdate{
		On: &huesdk.OnState{On: true},
	})
	if err != nil {
		return fmt.Errorf("turn on %q: %w", light.Metadata.Name, err)
	}
	fmt.Printf("turned on %q\n", light.Metadata.Name)
	return nil
}
