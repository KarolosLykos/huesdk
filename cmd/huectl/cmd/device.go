package cmd

import (
	"context"
	"fmt"

	"github.com/karoloslykos/huesdk"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

var deviceCmd = &cobra.Command{
	Use:   "device",
	Short: "Manage devices",
}

func init() {
	rootCmd.AddCommand(deviceCmd)

	deviceCmd.AddCommand(resourceListCmd("list", "List devices", []string{"ID", "NAME", "MODEL"}, deviceRow,
		func(ctx context.Context, c *huesdk.Client) ([]huesdk.Device, error) { return c.GetDevices(ctx) }))

	deviceCmd.AddCommand(resourceGetCmd("get", "Get a device", deviceText,
		func(ctx context.Context, c *huesdk.Client, id string) (*huesdk.Device, error) {
			return c.GetDevice(ctx, id)
		}))

	deviceCmd.AddCommand(resourceUpdateCmd(UpdateConfig[huesdk.DeviceUpdate]{
		Use:          "update",
		Short:        "Rename a device or change its archetype icon",
		ResourceName: "device",
		Update: func(ctx context.Context, c *huesdk.Client, id string, u huesdk.DeviceUpdate) (huesdk.ResourceRef, error) {
			return c.UpdateDevice(ctx, id, u)
		},
		ExtraFlags: func(fs *pflag.FlagSet) {
			nameFlag(fs)
			archetypeFlag(fs)
		},
		ApplyFlags: func(cmd *cobra.Command, body *huesdk.DeviceUpdate) {
			name, nameOK := flagName(cmd)
			archetype, archOK := flagArchetype(cmd)
			if !nameOK && !archOK {
				return
			}
			meta := huesdk.DeviceMetadataUpdate{}
			if body.Metadata != nil {
				meta = *body.Metadata
			}
			if nameOK {
				meta.Name = name
			}
			if archOK {
				meta.Archetype = archetype
			}
			body.Metadata = &meta
		},
	}))

	deviceCmd.AddCommand(resourceDeleteCmd("delete", "Remove a device from the bridge", "device",
		func(ctx context.Context, c *huesdk.Client, id string) (huesdk.ResourceRef, error) {
			return c.DeleteDevice(ctx, id)
		}))

	deviceCmd.AddCommand(deviceIdentifyCmd)
}

var deviceIdentifyCmd = &cobra.Command{
	Use:   "identify <id>",
	Short: "Trigger a device's visual identify sequence (blink/breathe)",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		format, err := resolveOutput()
		if err != nil {
			return err
		}
		conn, err := resolveConnection(flagAddr, flagKey)
		if err != nil {
			return err
		}
		ref, err := conn.Client().UpdateDevice(cmd.Context(), args[0], huesdk.DeviceUpdate{
			Identify: &huesdk.DeviceIdentify{Action: "identify"},
		})
		if err != nil {
			return err
		}
		if format == "json" {
			return writeJSON(cmd.OutOrStdout(), ref)
		}
		fmt.Fprintf(cmd.OutOrStdout(), "identifying %s\n", ref.RID)
		return nil
	},
}

func deviceRow(d huesdk.Device) []string {
	return []string{d.ID, d.Metadata.Name, d.ProductData.ProductName}
}

func deviceText(d huesdk.Device) string {
	s := fmt.Sprintf("ID:       %s\nName:     %s\nProduct:  %s\nModel:    %s\nServices: %d",
		d.ID, d.Metadata.Name, d.ProductData.ProductName, d.ProductData.ModelID, len(d.Services))
	for _, svc := range d.Services {
		s += fmt.Sprintf("\n  - %s (%s)", svc.RID, svc.RType)
	}
	return s
}
