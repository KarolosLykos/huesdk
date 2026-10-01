// Command entertainment-streaming demonstrates the full Hue Entertainment
// API flow end to end: locating and registering with a bridge, finding
// entertainment-capable lights, creating a temporary
// entertainment_configuration, starting a streaming session, opening the
// DTLS connection, and sending real-time color frames to it.
//
// Usage:
//
//	go run ./examples/library/entertainment-streaming [bridge-ip]
//
// If bridge-ip is omitted, the example tries mDNS and cloud discovery
// first. Press the bridge's physical link button before running this
// command, since registration requires it — unless HUE_APP_KEY is set in
// the environment, in which case that key is used directly and
// registration is skipped (set HUE_CLIENT_KEY too, or streaming can't
// start; both are printed the first time you register).
//
// The example streams a smooth color pulse around the hue wheel to every
// entertainment-capable light it finds until interrupted (Ctrl+C or
// SIGTERM), then restores each light to its pre-stream state and deletes
// the entertainment_configuration it created.
//
// Ctrl+C triggers that cleanup, but a hard kill — SIGKILL, or many
// debuggers' "stop" button — can't be caught by any Go program, so
// cleanup never runs and a light or entertainment_configuration can be
// left behind. Recover from that with:
//
//	go run ./examples/library/entertainment-streaming -cleanup [bridge-ip]
//
// For the same flow without writing any Go, see
// "huectl entertainment-configuration stream" in cmd/huectl.
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"math"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/karoloslykos/huesdk"
)

// exampleConfigName tags the entertainment_configuration this example
// creates, so -cleanup can find it (and only it) again later.
const exampleConfigName = "huesdk-example"

func main() {
	cleanup := flag.Bool("cleanup", false, "delete any leftover huesdk-example entertainment configuration, restore its lights, and exit")
	flag.Parse()

	var err error
	if *cleanup {
		err = runCleanup(flag.Args())
	} else {
		err = run(flag.Args())
	}
	if err != nil {
		log.Fatal(err)
	}
}

func run(args []string) error {
	// runCtx is canceled on Ctrl+C or SIGTERM, which ends the streaming
	// loop and triggers the deferred cleanup below. Neither this nor any
	// other Go program can catch SIGKILL (some debuggers' "stop" button
	// uses it) — that skips cleanup entirely; use -cleanup afterward.
	runCtx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	discoverCtx, discoverCancel := context.WithTimeout(runCtx, 30*time.Second)
	defer discoverCancel()

	client, clientKey, err := connectClient(discoverCtx, args)
	if err != nil {
		return err
	}
	if clientKey == "" {
		return fmt.Errorf("HUE_CLIENT_KEY must be set alongside HUE_APP_KEY to open a streaming session (it's not needed for -cleanup)")
	}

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
	// Deferred cleanup runs LIFO: stream.Close() first (stop sending
	// frames), then stopEntertainmentStream (release the bridge's direct
	// render control back to normal light state, without which the
	// restore below may silently not take effect), then restoreLights,
	// then delete.
	defer deleteEntertainmentConfiguration(client, ref.RID)
	defer restoreLights(client, lights)

	config, err := startAndWaitActive(setupCtx, client, ref.RID)
	if err != nil {
		return fmt.Errorf("start entertainment stream: %w", err)
	}
	defer stopEntertainmentStream(client, ref.RID)

	// DialEntertainmentStream's ctx only bounds the ApplicationID lookup
	// that precedes the DTLS handshake, not the handshake itself.
	stream, err := client.DialEntertainmentStream(setupCtx, clientKey)
	if err != nil {
		return fmt.Errorf("dial entertainment stream: %w", err)
	}
	defer stream.Close()

	fmt.Println("streaming a color pulse around the hue wheel; press Ctrl+C to stop")
	if err := streamPulse(runCtx, stream, ref.RID, config.Channels); err != nil {
		return err
	}
	fmt.Println("stopping and cleaning up...")
	return nil
}

// connectClient locates a bridge and returns an authenticated Client. If
// HUE_APP_KEY is set, it's used directly (skipping the link-button
// flow); HUE_CLIENT_KEY, if also set, is returned as the second value.
// Otherwise this registers a new application key via the link-button
// flow and returns the fresh client key.
func connectClient(ctx context.Context, args []string) (client *huesdk.Client, clientKey string, err error) {
	addr, err := findBridge(ctx, args)
	if err != nil {
		return nil, "", fmt.Errorf("find bridge: %w", err)
	}
	fmt.Printf("using bridge at %s\n", addr)

	client = huesdk.New(addr)

	if key := os.Getenv("HUE_APP_KEY"); key != "" {
		client.SetApplicationKey(key)
		fmt.Println("using application key from HUE_APP_KEY")
		return client, os.Getenv("HUE_CLIENT_KEY"), nil
	}

	// Register applies its own default 60s timeout internally, so it
	// gets its own context rather than sharing ctx's budget.
	fmt.Println("press the link button on your Hue Bridge now...")
	reg, err := client.Register(context.Background(), "huesdk-example", "entertainment-streaming")
	if err != nil {
		return nil, "", fmt.Errorf("register: %w", err)
	}
	fmt.Printf("registered application key: %s\n", reg.Username)
	// Unlike the application key, the bridge cannot re-issue a lost
	// client key. Save both as HUE_APP_KEY/HUE_CLIENT_KEY to skip this
	// link-button flow on future runs.
	fmt.Printf("client key (save this for streaming): %s\n", reg.ClientKey)
	return client, reg.ClientKey, nil
}

// findBridge locates a bridge address using args[0] if given, otherwise
// trying mDNS discovery and falling back to cloud discovery.
func findBridge(ctx context.Context, args []string) (string, error) {
	if len(args) > 0 {
		return args[0], nil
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

// streamableLight pairs a light with its owning device's entertainment
// service — the resource that entertainment_configuration locations and
// channels actually reference, not the light resource itself.
type streamableLight struct {
	Light         huesdk.Light
	Entertainment huesdk.Entertainment
}

// entertainmentCapableLights returns every light whose owning device has
// a renderer-capable "entertainment" service. Not every light supports
// entertainment streaming (e.g. some smart plugs and older bulbs don't),
// so this is the same check a real application should do before
// referencing a light in an entertainment_configuration. Devices are
// matched by Owner.RID, since Entertainment (like Light) is owned by a
// device, not by the light service directly.
func entertainmentCapableLights(ctx context.Context, client *huesdk.Client) ([]streamableLight, error) {
	lights, err := client.GetLights(ctx)
	if err != nil {
		return nil, fmt.Errorf("get lights: %w", err)
	}

	entertainments, err := client.GetEntertainments(ctx)
	if err != nil {
		return nil, fmt.Errorf("get entertainment resources: %w", err)
	}
	renderableByDevice := make(map[string]huesdk.Entertainment, len(entertainments))
	for _, e := range entertainments {
		if e.Renderer {
			renderableByDevice[e.Owner.RID] = e
		}
	}

	var capable []streamableLight
	for _, l := range lights {
		if e, ok := renderableByDevice[l.Owner.RID]; ok {
			capable = append(capable, streamableLight{Light: l, Entertainment: e})
		}
	}
	return capable, nil
}

// createEntertainmentConfiguration creates a single-channel-per-light
// configuration, spreading the lights evenly along the X axis (as if
// lined up facing a screen). The bridge assigns Channels itself based on
// Locations; fetch the created resource with GetEntertainmentConfiguration
// to see them.
//
// Locations must reference each light's entertainment service (RType
// "entertainment"), not the light resource (RType "light") — the bridge
// rejects the request with "Unable to verify Entertainment Configuration
// locations" otherwise.
func createEntertainmentConfiguration(ctx context.Context, client *huesdk.Client, lights []streamableLight) (huesdk.ResourceRef, error) {
	locations := make([]huesdk.EntertainmentServiceLocation, len(lights))
	for i, l := range lights {
		x := 0.0
		if len(lights) > 1 {
			x = -1 + 2*float64(i)/float64(len(lights)-1)
		}
		locations[i] = huesdk.EntertainmentServiceLocation{
			Service:   huesdk.ResourceRef{RID: l.Entertainment.ID, RType: "entertainment"},
			Positions: []huesdk.Position{{X: x, Y: 0, Z: 0}},
		}
	}

	return client.CreateEntertainmentConfiguration(ctx, huesdk.EntertainmentConfigurationCreate{
		Metadata:          huesdk.EntertainmentMetadata{Name: exampleConfigName},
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

// hueCycleDuration is how long one full trip around the hue wheel takes.
const hueCycleDuration = 5 * time.Second

// streamPulse sends one frame every 40ms (25Hz — comfortably above the
// bridge's 10s inactivity timeout, well under the 50-60Hz the protocol
// supports), driving every channel smoothly around the hue color wheel
// (red -> yellow -> green -> cyan -> blue -> magenta -> red) at full
// saturation and brightness, until ctx is canceled.
func streamPulse(ctx context.Context, stream *huesdk.EntertainmentStream, configID string, channels []huesdk.EntertainmentChannel) error {
	colors := make([]huesdk.EntertainmentChannelColor, len(channels))
	for i, ch := range channels {
		colors[i].ChannelID = uint8(ch.ChannelID)
	}

	ticker := time.NewTicker(40 * time.Millisecond)
	defer ticker.Stop()

	start := time.Now()
	for {
		select {
		case <-ctx.Done():
			return nil
		case now := <-ticker.C:
			hue := math.Mod(now.Sub(start).Seconds()/hueCycleDuration.Seconds()*360, 360)
			r, g, b := hsvToRGB16(hue, 1, 1)
			for i := range colors {
				colors[i].C1, colors[i].C2, colors[i].C3 = r, g, b
			}
			if err := stream.Send(configID, huesdk.EntertainmentColorSpaceRGB, colors); err != nil {
				return fmt.Errorf("send frame: %w", err)
			}
		}
	}
}

// hsvToRGB16 converts a hue-wheel angle (h in [0,360)) at the given
// saturation and value (both in [0,1]) into the 16-bit RGB components
// EntertainmentColorSpaceRGB expects.
func hsvToRGB16(h, s, v float64) (r, g, b uint16) {
	c := v * s
	x := c * (1 - math.Abs(math.Mod(h/60, 2)-1))
	m := v - c

	var r1, g1, b1 float64
	switch {
	case h < 60:
		r1, g1, b1 = c, x, 0
	case h < 120:
		r1, g1, b1 = x, c, 0
	case h < 180:
		r1, g1, b1 = 0, c, x
	case h < 240:
		r1, g1, b1 = 0, x, c
	case h < 300:
		r1, g1, b1 = x, 0, c
	default:
		r1, g1, b1 = c, 0, x
	}
	return uint16((r1 + m) * 0xffff), uint16((g1 + m) * 0xffff), uint16((b1 + m) * 0xffff)
}

func stopEntertainmentStream(client *huesdk.Client, id string) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if _, err := client.StopEntertainmentStream(ctx, id); err != nil {
		log.Printf("stop entertainment stream: %v", err)
	}
}

// restoreLights sets each light back to the on/dimming/color state it
// was in before streaming started (captured in streamableLight.Light by
// entertainmentCapableLights). Entertainment streaming bypasses a
// light's normal state entirely, so without this it's left showing
// whatever color streamPulse last sent, indefinitely.
func restoreLights(client *huesdk.Client, lights []streamableLight) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	for _, l := range lights {
		if err := restoreLight(ctx, client, l.Light); err != nil {
			log.Printf("restore light %s: %v", l.Light.ID, err)
		}
	}
}

func restoreLight(ctx context.Context, client *huesdk.Client, light huesdk.Light) error {
	update := huesdk.LightUpdate{On: &huesdk.OnState{On: light.On.On}}
	if light.Dimming != nil {
		update.Dimming = &huesdk.Dimming{Brightness: light.Dimming.Brightness}
	}
	if light.Color != nil {
		update.Color = &huesdk.LightColorUpdate{XY: light.Color.XY}
	}
	_, err := client.UpdateLight(ctx, light.ID, update)
	return err
}

func deleteEntertainmentConfiguration(client *huesdk.Client, id string) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if _, err := client.DeleteEntertainmentConfiguration(ctx, id); err != nil {
		log.Printf("delete entertainment configuration: %v", err)
	}
}

// runCleanup finds any entertainment_configuration this example left
// behind (identified by exampleConfigName), stops it if still active,
// resets every light it referenced to a neutral on/white state (the
// original pre-stream state isn't recoverable across process restarts,
// unlike the normal run() cleanup path), and deletes it. Use this to
// recover after a hard kill — e.g. many debuggers' "stop" button — that
// skipped run()'s own deferred cleanup.
func runCleanup(args []string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	client, _, err := connectClient(ctx, args)
	if err != nil {
		return err
	}

	configs, err := client.GetEntertainmentConfigurations(ctx)
	if err != nil {
		return fmt.Errorf("get entertainment configurations: %w", err)
	}

	lightByEntertainmentID, err := lightsByEntertainmentID(ctx, client)
	if err != nil {
		return err
	}

	found := 0
	for _, cfg := range configs {
		if cfg.Metadata.Name != exampleConfigName {
			continue
		}
		found++
		fmt.Printf("found leftover entertainment configuration %s (status=%s)\n", cfg.ID, cfg.Status)

		if cfg.Status == "active" {
			if _, err := client.StopEntertainmentStream(ctx, cfg.ID); err != nil {
				log.Printf("stop %s: %v", cfg.ID, err)
			}
		}

		for _, ch := range cfg.Channels {
			for _, m := range ch.Members {
				light, ok := lightByEntertainmentID[m.Service.RID]
				if !ok {
					continue
				}
				if err := resetLightToNeutral(ctx, client, light.ID); err != nil {
					log.Printf("reset light %s: %v", light.ID, err)
					continue
				}
				fmt.Printf("reset light %q to a neutral white\n", light.Metadata.Name)
			}
		}

		if _, err := client.DeleteEntertainmentConfiguration(ctx, cfg.ID); err != nil {
			log.Printf("delete %s: %v", cfg.ID, err)
			continue
		}
		fmt.Printf("deleted entertainment configuration %s\n", cfg.ID)
	}

	if found == 0 {
		fmt.Printf("no leftover %q entertainment configurations found\n", exampleConfigName)
	}
	return nil
}

// lightsByEntertainmentID maps each entertainment resource's ID to the
// light on the same device, the reverse of the Owner.RID correlation
// entertainmentCapableLights does.
func lightsByEntertainmentID(ctx context.Context, client *huesdk.Client) (map[string]huesdk.Light, error) {
	lights, err := client.GetLights(ctx)
	if err != nil {
		return nil, fmt.Errorf("get lights: %w", err)
	}
	entertainments, err := client.GetEntertainments(ctx)
	if err != nil {
		return nil, fmt.Errorf("get entertainment resources: %w", err)
	}

	lightByDevice := make(map[string]huesdk.Light, len(lights))
	for _, l := range lights {
		lightByDevice[l.Owner.RID] = l
	}

	byEntertainmentID := make(map[string]huesdk.Light, len(entertainments))
	for _, e := range entertainments {
		if l, ok := lightByDevice[e.Owner.RID]; ok {
			byEntertainmentID[e.ID] = l
		}
	}
	return byEntertainmentID, nil
}

// resetLightToNeutral turns a light on to a neutral white. It's the best
// -cleanup can do for a light left in an arbitrary streamed color, since
// the pre-stream state from a killed process isn't recoverable.
func resetLightToNeutral(ctx context.Context, client *huesdk.Client, id string) error {
	_, err := client.UpdateLight(ctx, id, huesdk.LightUpdate{
		On:               &huesdk.OnState{On: true},
		Dimming:          &huesdk.Dimming{Brightness: 100},
		ColorTemperature: &huesdk.LightColorTemperatureUpdate{Mirek: 366}, // ~2700K soft white
	})
	return err
}
