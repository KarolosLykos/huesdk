package cmd

import (
	"context"
	"fmt"

	"github.com/karoloslykos/huesdk"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

var zigbeeDeviceDiscoveryCmd = &cobra.Command{
	Use:   "zigbee-device-discovery",
	Short: "Manage Zigbee device commissioning",
}

func init() {
	rootCmd.AddCommand(zigbeeDeviceDiscoveryCmd)

	zigbeeDeviceDiscoveryCmd.AddCommand(resourceListCmd("list", "List zigbee device discovery states", []string{"ID", "STATUS"}, zigbeeDeviceDiscoveryRow,
		func(ctx context.Context, c *huesdk.Client) ([]huesdk.ZigbeeDeviceDiscovery, error) {
			return c.GetZigbeeDeviceDiscoveries(ctx)
		}))

	zigbeeDeviceDiscoveryCmd.AddCommand(resourceGetCmd("get", "Get a zigbee device discovery state", zigbeeDeviceDiscoveryText,
		func(ctx context.Context, c *huesdk.Client, id string) (*huesdk.ZigbeeDeviceDiscovery, error) {
			return c.GetZigbeeDeviceDiscovery(ctx, id)
		}))

	zigbeeDeviceDiscoveryCmd.AddCommand(resourceUpdateCmd(UpdateConfig[huesdk.ZigbeeDeviceSearchAction]{
		Use:          "search",
		Short:        "Put the bridge into Zigbee commissioning mode to pair a new device",
		ResourceName: "zigbee device discovery",
		Update: func(ctx context.Context, c *huesdk.Client, id string, a huesdk.ZigbeeDeviceSearchAction) (huesdk.ResourceRef, error) {
			return c.SearchForZigbeeDevices(ctx, id, a)
		},
		ExtraFlags: func(fs *pflag.FlagSet) {
			fs.String("action-type", "search", `"search" or "search_allow_default_link_key"`)
		},
		ApplyFlags: func(cmd *cobra.Command, body *huesdk.ZigbeeDeviceSearchAction) {
			v, _ := cmd.Flags().GetString("action-type")
			body.ActionType = v
		},
	}))
}

func zigbeeDeviceDiscoveryRow(z huesdk.ZigbeeDeviceDiscovery) []string {
	return []string{z.ID, z.Status}
}

func zigbeeDeviceDiscoveryText(z huesdk.ZigbeeDeviceDiscovery) string {
	return fmt.Sprintf("ID:     %s\nStatus: %s", z.ID, z.Status)
}
