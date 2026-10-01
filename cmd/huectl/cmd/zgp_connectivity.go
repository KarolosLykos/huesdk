package cmd

import (
	"context"
	"fmt"

	"github.com/karoloslykos/huesdk"
	"github.com/spf13/cobra"
)

var zgpConnectivityCmd = &cobra.Command{
	Use:   "zgp-connectivity",
	Short: "Read Zigbee Green Power device connectivity (read-only: no mutable fields)",
}

func init() {
	rootCmd.AddCommand(zgpConnectivityCmd)

	zgpConnectivityCmd.AddCommand(resourceListCmd("list", "List Zigbee Green Power connectivity states", []string{"ID", "STATUS"}, zgpConnectivityRow,
		func(ctx context.Context, c *huesdk.Client) ([]huesdk.ZgpConnectivity, error) {
			return c.GetZgpConnectivities(ctx)
		}))

	zgpConnectivityCmd.AddCommand(resourceGetCmd("get", "Get a Zigbee Green Power connectivity state", zgpConnectivityText,
		func(ctx context.Context, c *huesdk.Client, id string) (*huesdk.ZgpConnectivity, error) {
			return c.GetZgpConnectivity(ctx, id)
		}))
}

func zgpConnectivityRow(z huesdk.ZgpConnectivity) []string {
	return []string{z.ID, z.Status}
}

func zgpConnectivityText(z huesdk.ZgpConnectivity) string {
	return fmt.Sprintf("ID:     %s\nStatus: %s\nSource: %s", z.ID, z.Status, z.SourceID)
}
