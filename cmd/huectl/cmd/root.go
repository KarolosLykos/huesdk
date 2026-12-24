// Package cmd implements huectl's Cobra command tree.
package cmd

import (
	"github.com/spf13/cobra"
)

// Global flags accepted by every subcommand that talks to a bridge. They
// take precedence over the HUE_BRIDGE_ADDR/HUE_APP_KEY environment
// variables, which in turn take precedence over the saved config file
// from "huectl login" — see internal/config.
var (
	flagAddr   string
	flagKey    string
	flagOutput string
)

var rootCmd = &cobra.Command{
	Use:   "huectl",
	Short: "Control a Philips Hue bridge from the command line",
	Long: `huectl is a command-line client for the Philips Hue API v2 (CLIP v2),
built on github.com/karoloslykos/huesdk.

Run "huectl login" once to discover and authenticate with a bridge;
every other command then reuses that saved connection automatically.`,
	SilenceUsage:  true,
	SilenceErrors: true,
}

// SetVersion sets the version "huectl --version" prints.
func SetVersion(v string) {
	rootCmd.Version = v
}

// Execute runs the root command; it's the only thing main calls.
func Execute() error {
	return rootCmd.Execute()
}

func init() {
	rootCmd.PersistentFlags().StringVar(&flagAddr, "addr", "", "bridge address (overrides saved config and HUE_BRIDGE_ADDR)")
	rootCmd.PersistentFlags().StringVar(&flagKey, "key", "", "application key (overrides saved config and HUE_APP_KEY)")
	rootCmd.PersistentFlags().StringVarP(&flagOutput, "output", "o", "text", `output format: "text" or "json"`)
}
