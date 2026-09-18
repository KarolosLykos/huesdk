// Command entertainment-streaming demonstrates the full Hue Entertainment
// API flow end to end: locating and registering with a bridge, finding
// entertainment-capable lights, creating a temporary
// entertainment_configuration, starting a streaming session, opening the
// DTLS connection, and sending real-time color frames to it.
//
// Usage:
//
//	go run ./examples/entertainment-streaming [bridge-ip]
//
// If bridge-ip is omitted, the example tries mDNS and cloud discovery
// first. Press the bridge's physical link button before running this
// command, since registration requires it.
//
// The example streams a slow red/blue pulse to every entertainment-
// capable light it finds until interrupted (Ctrl+C), then cleans up the
// entertainment_configuration it created.
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"time"

	"github.com/karoloslykos/huesdk"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	// runCtx is canceled on Ctrl+C, which ends the streaming loop and
	// triggers the deferred cleanup below.
	runCtx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	discoverCtx, discoverCancel := context.WithTimeout(runCtx, 30*time.Second)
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
	reg, err := client.Register(runCtx, "huesdk-example", "entertainment-streaming")
	if err != nil {
		return fmt.Errorf("register: %w", err)
	}
	fmt.Printf("registered application key: %s\n", reg.Username)
	// ClientKey is the DTLS pre-shared key for streaming (see
	// DialEntertainmentStream below). Unlike the application key, the
	// bridge cannot re-issue a lost client key, so a real application
	// should persist it now rather than re-registering each run.
	fmt.Printf("client key (save this for streaming): %s\n", reg.ClientKey)

	setupCtx, setupCancel := context.WithTimeout(runCtx, 30*time.Second)
	defer setupCancel()

	lights, err := entertainmentCapableLights(setupCtx, client)
	if err != nil {
		return fmt.Errorf("find entertainment-capable lights: %w", err)
	}
	if len(lights) == 0 {
		return fmt.Errorf("no entertainment-capable lights found on this bridge")
	}
	fmt.Printf("found %d entertainment-capable light(s)\n", len(lights))

	ref, err := createEntertainmentConfiguration(setupCtx, client, lights)
	if err != nil {
		return fmt.Errorf("create entertainment configuration: %w", err)
	}
	fmt.Printf("created entertainment configuration %s\n", ref.RID)
	defer deleteEntertainmentConfiguration(client, ref.RID)

	config, err := startAndWaitActive(setupCtx, client, ref.RID)
	if err != nil {
		return fmt.Errorf("start entertainment stream: %w", err)
	}
	defer stopEntertainmentStream(client, ref.RID)

	// DialEntertainmentStream's ctx only bounds the ApplicationID lookup
	// that precedes the DTLS handshake, not the handshake itself.
	stream, err := client.DialEntertainmentStream(setupCtx, reg.ClientKey)
	if err != nil {
		return fmt.Errorf("dial entertainment stream: %w", err)
	}
	defer stream.Close()

	fmt.Println("streaming a red/blue pulse; press Ctrl+C to stop")
	return streamPulse(runCtx, stream, ref.RID, config.Channels)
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

// entertainmentCapableLights returns every light whose owning device has
// a renderer-capable "entertainment" service. Not every light supports
// entertainment streaming (e.g. some smart plugs and older bulbs don't),
// so this is the same check a real application should do before
// referencing a light in an entertainment_configuration.
func entertainmentCapableLights(ctx context.Context, client *huesdk.Client) ([]huesdk.Light, error) {
	lights, err := client.GetLights(ctx)
	if err != nil {
		return nil, fmt.Errorf("get lights: %w", err)
	}

	entertainments, err := client.GetEntertainments(ctx)
	if err != nil {
		return nil, fmt.Errorf("get entertainment resources: %w", err)
	}
	renderableDevices := make(map[string]bool, len(entertainments))
	for _, e := range entertainments {
		if e.Renderer {
			renderableDevices[e.Owner.RID] = true
		}
	}

	var capable []huesdk.Light
	for _, l := range lights {
		if renderableDevices[l.Owner.RID] {
			capable = append(capable, l)
		}
	}
	return capable, nil
}

// createEntertainmentConfiguration creates a single-channel-per-light
// configuration, spreading the lights evenly along the X axis (as if
// lined up facing a screen). The bridge assigns Channels itself based on
// Locations; fetch the created resource with GetEntertainmentConfiguration
// to see them.
func createEntertainmentConfiguration(ctx context.Context, client *huesdk.Client, lights []huesdk.Light) (huesdk.ResourceRef, error) {
	locations := make([]huesdk.EntertainmentServiceLocation, len(lights))
	for i, l := range lights {
		x := 0.0
		if len(lights) > 1 {
			x = -1 + 2*float64(i)/float64(len(lights)-1)
		}
		locations[i] = huesdk.EntertainmentServiceLocation{
			Service:   huesdk.ResourceRef{RID: l.ID, RType: "light"},
			Positions: []huesdk.Position{{X: x, Y: 0, Z: 0}},
		}
	}

	return client.CreateEntertainmentConfiguration(ctx, huesdk.EntertainmentConfigurationCreate{
		Metadata:          huesdk.EntertainmentMetadata{Name: "huesdk-example"},
		ConfigurationType: "other",
		Locations:         huesdk.EntertainmentLocations{ServiceLocations: locations},
	})
}

// startAndWaitActive performs the REST-level start handshake, then polls
// until the bridge reports the configuration active (which the DTLS
// handshake requires) or ctx is done.
func startAndWaitActive(ctx context.Context, client *huesdk.Client, id string) (*huesdk.EntertainmentConfiguration, error) {
	if _, err := client.StartEntertainmentStream(ctx, id); err != nil {
		return nil, fmt.Errorf("start: %w", err)
	}

	for {
		config, err := client.GetEntertainmentConfiguration(ctx, id)
		if err != nil {
			return nil, err
		}
		if config.Status == "active" {
			return config, nil
		}

		select {
		case <-ctx.Done():
			return nil, fmt.Errorf("waiting for the bridge to report the streaming session active: %w", ctx.Err())
		case <-time.After(100 * time.Millisecond):
		}
	}
}

// streamPulse sends one frame every 40ms (25Hz — comfortably above the
// bridge's 10s inactivity timeout, well under the 50-60Hz the protocol
// supports) alternating every channel between red and blue once a
// second, until ctx is canceled.
func streamPulse(ctx context.Context, stream *huesdk.EntertainmentStream, configID string, channels []huesdk.EntertainmentChannel) error {
	colors := make([]huesdk.EntertainmentChannelColor, len(channels))
	for i, ch := range channels {
		colors[i].ChannelID = uint8(ch.ChannelID)
	}

	ticker := time.NewTicker(40 * time.Millisecond)
	defer ticker.Stop()

	red := true
	lastSwitch := time.Now()
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
			if time.Since(lastSwitch) > time.Second {
				red = !red
				lastSwitch = time.Now()
			}
			for i := range colors {
				if red {
					colors[i].C1, colors[i].C2, colors[i].C3 = 0xffff, 0x0000, 0x0000
				} else {
					colors[i].C1, colors[i].C2, colors[i].C3 = 0x0000, 0x0000, 0xffff
				}
			}
			if err := stream.Send(configID, huesdk.EntertainmentColorSpaceRGB, colors); err != nil {
				return fmt.Errorf("send frame: %w", err)
			}
		}
	}
}

func stopEntertainmentStream(client *huesdk.Client, id string) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if _, err := client.StopEntertainmentStream(ctx, id); err != nil {
		log.Printf("stop entertainment stream: %v", err)
	}
}

func deleteEntertainmentConfiguration(client *huesdk.Client, id string) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if _, err := client.DeleteEntertainmentConfiguration(ctx, id); err != nil {
		log.Printf("delete entertainment configuration: %v", err)
	}
}
