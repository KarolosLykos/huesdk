package cmd

import (
	"context"
	"fmt"

	"github.com/karoloslykos/huesdk"
	"github.com/spf13/cobra"
)

var temperatureCmd = &cobra.Command{
	Use:   "temperature",
	Short: "Manage temperature sensors",
}

func init() {
	rootCmd.AddCommand(temperatureCmd)

	temperatureCmd.AddCommand(resourceListCmd("list", "List temperature sensors", []string{"ID", "ENABLED", "TEMPERATURE"}, temperatureRow,
		func(ctx context.Context, c *huesdk.Client) ([]huesdk.Temperature, error) {
			return c.GetTemperatureSensors(ctx)
		}))

	temperatureCmd.AddCommand(resourceGetCmd("get", "Get a temperature sensor", temperatureText,
		func(ctx context.Context, c *huesdk.Client, id string) (*huesdk.Temperature, error) {
			return c.GetTemperatureSensor(ctx, id)
		}))

	temperatureCmd.AddCommand(resourceUpdateCmd(UpdateConfig[huesdk.EnabledUpdate]{
		Use:          "update",
		Short:        "Enable/disable a temperature sensor",
		ResourceName: "temperature sensor",
		Update: func(ctx context.Context, c *huesdk.Client, id string, u huesdk.EnabledUpdate) (huesdk.ResourceRef, error) {
			return c.UpdateTemperatureSensor(ctx, id, u)
		},
		ExtraFlags: enabledFlags,
		ApplyFlags: enabledUpdateApplyFlags,
	}))
}

func temperatureRow(t huesdk.Temperature) []string {
	temp := "-"
	if t.Temperature.Report != nil {
		temp = fmt.Sprintf("%.1f", t.Temperature.Report.Temperature)
	}
	return []string{t.ID, fmt.Sprintf("%t", t.Enabled), temp}
}

func temperatureText(t huesdk.Temperature) string {
	s := fmt.Sprintf("ID:      %s\nEnabled: %t", t.ID, t.Enabled)
	if t.Temperature.Report != nil {
		s += fmt.Sprintf("\nTemperature: %.1f (changed %s)", t.Temperature.Report.Temperature, t.Temperature.Report.Changed)
	}
	return s
}
