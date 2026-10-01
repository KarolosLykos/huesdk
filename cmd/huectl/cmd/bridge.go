package cmd

import (
	"context"
	"fmt"

	"github.com/karoloslykos/huesdk"
	"github.com/spf13/cobra"
)

var bridgeCmd = &cobra.Command{
	Use:   "bridge",
	Short: "Read bridge resources (read-only: no mutable fields)",
}

func init() {
	rootCmd.AddCommand(bridgeCmd)

	bridgeCmd.AddCommand(resourceListCmd("list", "List bridge resources", []string{"ID", "BRIDGE ID", "TIME ZONE"}, bridgeRow,
		func(ctx context.Context, c *huesdk.Client) ([]huesdk.Bridge, error) { return c.GetBridges(ctx) }))

	bridgeCmd.AddCommand(resourceGetCmd("get", "Get a bridge resource", bridgeText,
		func(ctx context.Context, c *huesdk.Client, id string) (*huesdk.Bridge, error) {
			return c.GetBridge(ctx, id)
		}))
}

func bridgeRow(b huesdk.Bridge) []string {
	return []string{b.ID, b.BridgeID, b.TimeZone.TimeZone}
}

func bridgeText(b huesdk.Bridge) string {
	return fmt.Sprintf("ID:        %s\nBridge ID: %s\nTime zone: %s", b.ID, b.BridgeID, b.TimeZone.TimeZone)
}
