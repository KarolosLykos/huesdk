package cmd

import (
	"context"
	"fmt"

	"github.com/karoloslykos/huesdk"
	"github.com/spf13/cobra"
)

var devicePowerCmd = &cobra.Command{
	Use:   "device-power",
	Short: "Read battery status (read-only: no mutable fields)",
}

func init() {
	rootCmd.AddCommand(devicePowerCmd)

	devicePowerCmd.AddCommand(resourceListCmd("list", "List device power states", []string{"ID", "BATTERY STATE", "LEVEL"}, devicePowerRow,
		func(ctx context.Context, c *huesdk.Client) ([]huesdk.DevicePower, error) {
			return c.GetDevicePowers(ctx)
		}))

	devicePowerCmd.AddCommand(resourceGetCmd("get", "Get a device power state", devicePowerText,
		func(ctx context.Context, c *huesdk.Client, id string) (*huesdk.DevicePower, error) {
			return c.GetDevicePower(ctx, id)
		}))
}

func devicePowerRow(d huesdk.DevicePower) []string {
	level := "-"
	if d.PowerState.BatteryLevel != nil {
		level = fmt.Sprintf("%d%%", *d.PowerState.BatteryLevel)
	}
	return []string{d.ID, d.PowerState.BatteryState, level}
}

func devicePowerText(d huesdk.DevicePower) string {
	s := fmt.Sprintf("ID:            %s\nBattery state: %s", d.ID, d.PowerState.BatteryState)
	if d.PowerState.BatteryLevel != nil {
		s += fmt.Sprintf("\nBattery level: %d%%", *d.PowerState.BatteryLevel)
	}
	return s
}
