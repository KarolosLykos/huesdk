// Command eventstream demonstrates subscribing to the bridge's live feed
// of resource changes (CLIP v2's eventstream, server-sent events) instead
// of polling. It prints every light's on/off, brightness, color, and
// color temperature changes as they happen — made by any application,
// including the Hue app, huetui, or another instance of this very
// program — until interrupted.
//
// Usage:
//
//	HUE_BRIDGE_ADDR=192.168.1.10 HUE_APP_KEY=your-app-key \
//	    go run ./examples/library/eventstream
//
// Client.Events reconnects automatically if the connection drops; this
// example just logs that and keeps listening rather than exiting, since
// that's the behavior most applications want.
//
// For huetui's own use of this (merging deltas into a live dashboard
// instead of just printing them), see cmd/huetui/internal/ui/log.go and
// dashboard.go.
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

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

	// Canceling ctx on Ctrl+C/SIGTERM is also what makes Events stop
	// reconnecting and close both its channels.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// Light names aren't included in an eventstream delta (see
	// ResourceEvent's doc comment on why only changed fields are sent),
	// so resolve them up front from a regular GetLights call.
	lights, err := client.GetLights(ctx)
	if err != nil {
		return fmt.Errorf("get lights: %w", err)
	}
	nameByID := make(map[string]string, len(lights))
	for _, l := range lights {
		nameByID[l.ID] = l.Metadata.Name
	}

	fmt.Println("subscribed; waiting for changes (press Ctrl+C to stop)...")
	events, errs := client.Events(ctx)
	for {
		select {
		case ev, ok := <-events:
			if !ok {
				return nil
			}
			printLightChanges(nameByID, ev)
		case err, ok := <-errs:
			if !ok {
				return nil
			}
			fmt.Printf("disconnected, reconnecting: %v\n", err)
		case <-ctx.Done():
			return nil
		}
	}
}

// printLightChanges prints every "light" resource delta in ev, one line
// per changed field, falling back to the raw resource ID for a light
// that isn't in nameByID (e.g. one added to the bridge after this
// program started looking up names).
func printLightChanges(nameByID map[string]string, ev huesdk.Event) {
	for _, res := range ev.Data {
		if res.RType != "light" {
			continue
		}

		var delta huesdk.LightEvent
		if err := res.Decode(&delta); err != nil {
			fmt.Printf("decode %s delta: %v\n", res.ID, err)
			continue
		}

		name := res.ID
		if n, ok := nameByID[res.ID]; ok {
			name = n
		}
		if delta.On != nil {
			fmt.Printf("%s turned %s\n", name, onOff(delta.On.On))
		}
		if delta.Dimming != nil {
			fmt.Printf("%s brightness changed to %.0f%%\n", name, delta.Dimming.Brightness)
		}
		if delta.Color != nil {
			fmt.Printf("%s color changed\n", name)
		}
		if delta.ColorTemperature != nil {
			fmt.Printf("%s color temperature changed\n", name)
		}
	}
}

func onOff(on bool) string {
	if on {
		return "on"
	}
	return "off"
}
