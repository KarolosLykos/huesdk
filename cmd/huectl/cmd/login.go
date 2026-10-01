package cmd

import (
	"context"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/karoloslykos/huesdk"
	"github.com/karoloslykos/huesdk/cmd/huectl/internal/config"
	"github.com/spf13/cobra"
)

var loginCmd = &cobra.Command{
	Use:   "login",
	Short: "Discover and authenticate with a bridge, or save an already-known one",
	Long: `login finds a Hue bridge and obtains an application key for it, then
saves both to a local config file so every other huectl command can use
them automatically.

With --addr and --key already known (e.g. from a previous registration),
login just saves them directly -- no discovery or link-button press
needed.

Without --key, login discovers a bridge (using --addr directly if given,
otherwise trying mDNS, then cloud discovery) and walks through the
link-button registration flow, which requires physically pressing the
bridge's link button within the printed window.`,
	Example: `  huectl login
  huectl login --addr 192.168.1.10
  huectl login --addr 192.168.1.10 --key <application-key>`,
	RunE: runLogin,
}

func init() {
	rootCmd.AddCommand(loginCmd)
}

func runLogin(cmd *cobra.Command, _ []string) error {
	if flagKey != "" {
		return loginWithKey(cmd, flagAddr, flagKey)
	}
	return loginWithRegistration(cmd, flagAddr)
}

// loginWithKey saves an already-known bridge connection directly, with
// no network calls.
func loginWithKey(cmd *cobra.Command, addr, key string) error {
	if addr == "" {
		return fmt.Errorf("--addr is required alongside --key")
	}
	if err := config.Save(&config.Config{Addr: addr, AppKey: key}); err != nil {
		return fmt.Errorf("save config: %w", err)
	}
	return printSavedConnection(cmd)
}

// loginWithRegistration discovers a bridge (if addr isn't already
// given) and walks through the link-button registration flow.
func loginWithRegistration(cmd *cobra.Command, addr string) error {
	out := cmd.OutOrStdout()

	addr, err := resolveBridgeAddr(cmd.Context(), out, addr)
	if err != nil {
		return err
	}
	fmt.Fprintf(out, "using bridge at %s\n", addr)

	client := huesdk.New(addr)

	// Register applies its own default 60s timeout internally, so it
	// gets its own context rather than sharing the discovery budget
	// above.
	fmt.Fprintln(out, "press the link button on your Hue Bridge now...")
	result, err := client.Register(context.Background(), "huectl", deviceName())
	if err != nil {
		return fmt.Errorf("register: %w", err)
	}

	cfg := &config.Config{Addr: addr, AppKey: result.Username, ClientKey: result.ClientKey}
	if err := config.Save(cfg); err != nil {
		return fmt.Errorf("save config: %w", err)
	}

	fmt.Fprintf(out, "registered application key: %s\n", result.Username)
	return printSavedConnection(cmd)
}

// resolveBridgeAddr returns addr unchanged if it's already set,
// otherwise tries mDNS discovery and falls back to cloud discovery.
func resolveBridgeAddr(ctx context.Context, out io.Writer, addr string) (string, error) {
	if addr != "" {
		return addr, nil
	}

	discoverCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	fmt.Fprintln(out, "no bridge address given, trying mDNS discovery...")
	mdnsBridges, err := huesdk.DiscoverMDNS(discoverCtx, 5*time.Second)
	if err == nil && len(mdnsBridges) > 0 {
		return mdnsBridges[0].IP, nil
	}

	fmt.Fprintln(out, "mDNS found nothing, trying cloud discovery...")
	cloudBridges, err := huesdk.DiscoverCloud(discoverCtx)
	if err != nil {
		return "", fmt.Errorf("cloud discovery: %w", err)
	}
	if len(cloudBridges) == 0 {
		return "", fmt.Errorf("no bridges found via mDNS or cloud discovery; pass --addr instead")
	}
	return cloudBridges[0].IP, nil
}

// deviceName returns the local hostname, truncated to the Hue API's
// 19-character devicetype device-name limit, falling back to a fixed
// name if the hostname can't be read.
func deviceName() string {
	name, err := os.Hostname()
	if err != nil || name == "" {
		return "cli"
	}
	if len(name) > 19 {
		name = name[:19]
	}
	return name
}

func printSavedConnection(cmd *cobra.Command) error {
	path, err := config.Path()
	if err != nil {
		return err
	}
	fmt.Fprintf(cmd.OutOrStdout(), "saved connection to %s\n", path)
	return nil
}
