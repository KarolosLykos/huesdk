package cmd

import (
	"context"
	"fmt"
	"log"
	"math"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/karoloslykos/huesdk"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

var entertainmentConfigurationCmd = &cobra.Command{
	Use:     "entertainment-configuration",
	Aliases: []string{"entertainment-config"},
	Short:   "Manage real-time Entertainment streaming sessions",
}

func init() {
	rootCmd.AddCommand(entertainmentConfigurationCmd)

	entertainmentConfigurationCmd.AddCommand(resourceListCmd("list", "List entertainment configurations", []string{"ID", "NAME", "TYPE", "STATUS"}, entertainmentConfigurationRow,
		func(ctx context.Context, c *huesdk.Client) ([]huesdk.EntertainmentConfiguration, error) {
			return c.GetEntertainmentConfigurations(ctx)
		}))

	entertainmentConfigurationCmd.AddCommand(resourceGetCmd("get", "Get an entertainment configuration", entertainmentConfigurationText,
		func(ctx context.Context, c *huesdk.Client, id string) (*huesdk.EntertainmentConfiguration, error) {
			return c.GetEntertainmentConfiguration(ctx, id)
		}))

	createCmd := resourceCreateCmd(CreateConfig[huesdk.EntertainmentConfigurationCreate]{
		Use:          "create",
		Short:        "Create an entertainment configuration",
		ResourceName: "entertainment configuration",
		Create: func(ctx context.Context, c *huesdk.Client, body huesdk.EntertainmentConfigurationCreate) (huesdk.ResourceRef, error) {
			return c.CreateEntertainmentConfiguration(ctx, body)
		},
		ExtraFlags: func(fs *pflag.FlagSet) {
			nameFlag(fs)
			fs.String("type", "", `configuration type: "screen", "monitor", "music", "3dspace", or "other"`)
		},
		ApplyFlags: func(cmd *cobra.Command, body *huesdk.EntertainmentConfigurationCreate) {
			if name, ok := flagName(cmd); ok {
				body.Metadata.Name = name
			}
			if v, _ := cmd.Flags().GetString("type"); cmd.Flags().Changed("type") {
				body.ConfigurationType = v
			}
		},
	})
	createCmd.Long = `Create an entertainment configuration.

Locations (which lights participate and where they're positioned) is too
structured for flags, so this command only accepts it via --data/--file.
Locations must reference each light's entertainment service (RType
"entertainment", from "huectl entertainment list"), not the light
resource itself:

  huectl entertainment-configuration create --name "Living Room TV" --type screen --data '{
    "locations": {"service_locations": [
      {"service": {"rid": "<entertainment-id>", "rtype": "entertainment"}, "positions": [{"x": 0, "y": 1, "z": 0}]}
    ]}
  }'`
	entertainmentConfigurationCmd.AddCommand(createCmd)

	entertainmentConfigurationCmd.AddCommand(resourceUpdateCmd(UpdateConfig[huesdk.EntertainmentConfigurationUpdate]{
		Use:          "update",
		Short:        "Update an entertainment configuration",
		ResourceName: "entertainment configuration",
		Update: func(ctx context.Context, c *huesdk.Client, id string, u huesdk.EntertainmentConfigurationUpdate) (huesdk.ResourceRef, error) {
			return c.UpdateEntertainmentConfiguration(ctx, id, u)
		},
		ExtraFlags: func(fs *pflag.FlagSet) {
			nameFlag(fs)
			fs.String("type", "", `configuration type: "screen", "monitor", "music", "3dspace", or "other"`)
		},
		ApplyFlags: func(cmd *cobra.Command, body *huesdk.EntertainmentConfigurationUpdate) {
			if name, ok := flagName(cmd); ok {
				body.Metadata = &huesdk.EntertainmentMetadata{Name: name}
			}
			if v, _ := cmd.Flags().GetString("type"); cmd.Flags().Changed("type") {
				body.ConfigurationType = v
			}
		},
	}))

	entertainmentConfigurationCmd.AddCommand(resourceDeleteCmd("delete", "Delete an entertainment configuration", "entertainment configuration",
		func(ctx context.Context, c *huesdk.Client, id string) (huesdk.ResourceRef, error) {
			return c.DeleteEntertainmentConfiguration(ctx, id)
		}))

	entertainmentConfigurationCmd.AddCommand(resourceActionCmd("start", "Tell the bridge a client is about to stream (REST handshake only; see \"stream\" to actually send frames)", "started", "entertainment configuration",
		func(ctx context.Context, c *huesdk.Client, id string) (huesdk.ResourceRef, error) {
			return c.StartEntertainmentStream(ctx, id)
		}))

	entertainmentConfigurationCmd.AddCommand(resourceActionCmd("stop", "End a streaming session", "stopped", "entertainment configuration",
		func(ctx context.Context, c *huesdk.Client, id string) (huesdk.ResourceRef, error) {
			return c.StopEntertainmentStream(ctx, id)
		}))

	entertainmentConfigurationCmd.AddCommand(streamCmd)
}

func entertainmentConfigurationRow(e huesdk.EntertainmentConfiguration) []string {
	return []string{e.ID, e.Metadata.Name, e.ConfigurationType, e.Status}
}

func entertainmentConfigurationText(e huesdk.EntertainmentConfiguration) string {
	return fmt.Sprintf("ID:      %s\nName:    %s\nType:    %s\nStatus:  %s\nChannels: %d",
		e.ID, e.Metadata.Name, e.ConfigurationType, e.Status, len(e.Channels))
}

var streamCmd = &cobra.Command{
	Use:   "stream <id>",
	Short: "Start, stream a color pulse to, and stop an entertainment configuration until Ctrl+C",
	Long: `Start, stream a color pulse to, and stop an entertainment configuration
until Ctrl+C.

This performs the full real-time Entertainment flow end to end: the
start handshake, waiting for the bridge to report the session active,
opening the DTLS connection, sending a smooth color pulse around the hue
wheel to every channel at 25Hz, and — on Ctrl+C or SIGTERM — stopping
the session and closing the connection. It needs the DTLS client key
from registration; if "huectl login" saved one with a key you already
had via --key, re-run "huectl login" without --key to get one.

A hard kill (SIGKILL, or many debuggers' "stop" button) can't be caught
by any Go program and skips that cleanup, leaving the session active on
the bridge — run "huectl entertainment-configuration stop <id>"
afterward to recover.

This streams a fixed demo pulse; it does not implement effect
rendering, spatial mapping, or any other way to drive custom content —
see github.com/karoloslykos/huesdk's EntertainmentStream.Send if you're
building that yourself.`,
	Args: cobra.ExactArgs(1),
	RunE: runEntertainmentConfigurationStream,
}

func runEntertainmentConfigurationStream(cmd *cobra.Command, args []string) error {
	id := args[0]

	// runCtx is canceled on Ctrl+C or SIGTERM, which ends the streaming
	// loop and triggers the deferred stop/close cleanup below. Neither
	// this nor any other Go program can catch SIGKILL.
	runCtx, stop := signal.NotifyContext(cmd.Context(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	conn, err := resolveConnection(flagAddr, flagKey)
	if err != nil {
		return err
	}
	if conn.ClientKey == "" {
		return fmt.Errorf(`no client key saved; entertainment streaming needs the DTLS client key from registration -- run "huectl login" again without --key to get one`)
	}
	client := conn.Client()

	setupCtx, setupCancel := context.WithTimeout(runCtx, 30*time.Second)
	defer setupCancel()

	if _, err := client.StartEntertainmentStream(setupCtx, id); err != nil {
		return fmt.Errorf("start entertainment stream: %w", err)
	}
	defer stopEntertainmentStreamQuiet(client, id)

	config, err := waitEntertainmentConfigurationActive(setupCtx, client, id)
	if err != nil {
		return err
	}

	// DialEntertainmentStream's ctx only bounds the ApplicationID lookup
	// that precedes the DTLS handshake, not the handshake itself.
	stream, err := client.DialEntertainmentStream(setupCtx, conn.ClientKey)
	if err != nil {
		return fmt.Errorf("dial entertainment stream: %w", err)
	}
	defer stream.Close()

	fmt.Fprintln(cmd.OutOrStdout(), "streaming a color pulse around the hue wheel; press Ctrl+C to stop")
	return streamHuePulse(runCtx, stream, id, config.Channels)
}

func waitEntertainmentConfigurationActive(ctx context.Context, client *huesdk.Client, id string) (*huesdk.EntertainmentConfiguration, error) {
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

// streamHuePulse sends one frame every 40ms (25Hz), driving every
// channel smoothly around the hue color wheel at full saturation and
// brightness, until ctx is canceled.
func streamHuePulse(ctx context.Context, stream *huesdk.EntertainmentStream, configID string, channels []huesdk.EntertainmentChannel) error {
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

func stopEntertainmentStreamQuiet(client *huesdk.Client, id string) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if _, err := client.StopEntertainmentStream(ctx, id); err != nil {
		log.Printf("stop entertainment stream: %v", err)
	}
}
