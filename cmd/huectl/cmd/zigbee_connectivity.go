package cmd

import (
	"context"
	"fmt"

	"github.com/karoloslykos/huesdk"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

var zigbeeConnectivityCmd = &cobra.Command{
	Use:   "zigbee-connectivity",
	Short: "Manage Zigbee network connectivity",
}

func init() {
	rootCmd.AddCommand(zigbeeConnectivityCmd)

	zigbeeConnectivityCmd.AddCommand(resourceListCmd("list", "List Zigbee connectivity states", []string{"ID", "STATUS", "MAC"}, zigbeeConnectivityRow,
		func(ctx context.Context, c *huesdk.Client) ([]huesdk.ZigbeeConnectivity, error) {
			return c.GetZigbeeConnectivities(ctx)
		}))

	zigbeeConnectivityCmd.AddCommand(resourceGetCmd("get", "Get a Zigbee connectivity state", zigbeeConnectivityText,
		func(ctx context.Context, c *huesdk.Client, id string) (*huesdk.ZigbeeConnectivity, error) {
			return c.GetZigbeeConnectivity(ctx, id)
		}))

	zigbeeConnectivityCmd.AddCommand(resourceUpdateCmd(UpdateConfig[huesdk.ZigbeeConnectivityUpdate]{
		Use:          "update",
		Short:        "Change the Zigbee network channel (bridge's own entry only)",
		ResourceName: "zigbee connectivity",
		Update: func(ctx context.Context, c *huesdk.Client, id string, u huesdk.ZigbeeConnectivityUpdate) (huesdk.ResourceRef, error) {
			return c.UpdateZigbeeConnectivity(ctx, id, u)
		},
		ExtraFlags: func(fs *pflag.FlagSet) {
			fs.String("channel", "", `zigbee channel, e.g. "channel_11", "channel_15", "channel_20", "channel_25"`)
		},
		ApplyFlags: func(cmd *cobra.Command, body *huesdk.ZigbeeConnectivityUpdate) {
			if v, _ := cmd.Flags().GetString("channel"); cmd.Flags().Changed("channel") {
				body.Channel = &huesdk.ZigbeeChannelUpdate{Value: v}
			}
		},
	}))
}

func zigbeeConnectivityRow(z huesdk.ZigbeeConnectivity) []string {
	return []string{z.ID, z.Status, z.MACAddress}
}

func zigbeeConnectivityText(z huesdk.ZigbeeConnectivity) string {
	s := fmt.Sprintf("ID:     %s\nStatus: %s\nMAC:    %s", z.ID, z.Status, z.MACAddress)
	if z.Channel != nil {
		s += fmt.Sprintf("\nChannel: %s (%s)", z.Channel.Value, z.Channel.Status)
	}
	return s
}
