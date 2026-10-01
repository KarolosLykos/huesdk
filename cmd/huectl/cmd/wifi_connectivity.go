package cmd

import (
	"context"
	"fmt"

	"github.com/karoloslykos/huesdk"
	"github.com/spf13/cobra"
)

var wifiConnectivityCmd = &cobra.Command{
	Use:   "wifi-connectivity",
	Short: "Read the bridge's Wi-Fi status (read-only: no mutable fields)",
}

func init() {
	rootCmd.AddCommand(wifiConnectivityCmd)

	wifiConnectivityCmd.AddCommand(resourceListCmd("list", "List Wi-Fi connectivity states", []string{"ID", "STATUS", "HAS SSID"}, wifiConnectivityRow,
		func(ctx context.Context, c *huesdk.Client) ([]huesdk.WifiConnectivity, error) {
			return c.GetWifiConnectivities(ctx)
		}))

	wifiConnectivityCmd.AddCommand(resourceGetCmd("get", "Get a Wi-Fi connectivity state", wifiConnectivityText,
		func(ctx context.Context, c *huesdk.Client, id string) (*huesdk.WifiConnectivity, error) {
			return c.GetWifiConnectivity(ctx, id)
		}))
}

func wifiConnectivityRow(w huesdk.WifiConnectivity) []string {
	return []string{w.ID, w.Status, fmt.Sprintf("%t", w.HasSSID)}
}

func wifiConnectivityText(w huesdk.WifiConnectivity) string {
	return fmt.Sprintf("ID:       %s\nStatus:   %s\nHas SSID: %t", w.ID, w.Status, w.HasSSID)
}
