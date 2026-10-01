package cmd

import (
	"context"
	"fmt"

	"github.com/karoloslykos/huesdk"
	"github.com/spf13/cobra"
)

var lightLevelCmd = &cobra.Command{
	Use:   "light-level",
	Short: "Manage light level sensors",
}

func init() {
	rootCmd.AddCommand(lightLevelCmd)

	lightLevelCmd.AddCommand(resourceListCmd("list", "List light level sensors", []string{"ID", "ENABLED", "LEVEL"}, lightLevelRow,
		func(ctx context.Context, c *huesdk.Client) ([]huesdk.LightLevel, error) {
			return c.GetLightLevelSensors(ctx)
		}))

	lightLevelCmd.AddCommand(resourceGetCmd("get", "Get a light level sensor", lightLevelText,
		func(ctx context.Context, c *huesdk.Client, id string) (*huesdk.LightLevel, error) {
			return c.GetLightLevelSensor(ctx, id)
		}))

	lightLevelCmd.AddCommand(resourceUpdateCmd(UpdateConfig[huesdk.EnabledUpdate]{
		Use:          "update",
		Short:        "Enable/disable a light level sensor",
		ResourceName: "light level sensor",
		Update: func(ctx context.Context, c *huesdk.Client, id string, u huesdk.EnabledUpdate) (huesdk.ResourceRef, error) {
			return c.UpdateLightLevelSensor(ctx, id, u)
		},
		ExtraFlags: enabledFlags,
		ApplyFlags: enabledUpdateApplyFlags,
	}))
}

func lightLevelRow(l huesdk.LightLevel) []string {
	level := "-"
	if l.Light.Report != nil {
		level = fmt.Sprintf("%d", l.Light.Report.LightLevel)
	}
	return []string{l.ID, fmt.Sprintf("%t", l.Enabled), level}
}

func lightLevelText(l huesdk.LightLevel) string {
	s := fmt.Sprintf("ID:      %s\nEnabled: %t", l.ID, l.Enabled)
	if l.Light.Report != nil {
		s += fmt.Sprintf("\nLight level: %d (10000*log10(lux)+1, changed %s)", l.Light.Report.LightLevel, l.Light.Report.Changed)
	}
	return s
}
