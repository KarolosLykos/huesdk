package cmd

import (
	"context"
	"fmt"

	"github.com/karoloslykos/huesdk"
	"github.com/spf13/cobra"
)

var groupedLightLevelCmd = &cobra.Command{
	Use:   "grouped-light-level",
	Short: "Manage aggregate light level reports across a service group",
}

func init() {
	rootCmd.AddCommand(groupedLightLevelCmd)

	groupedLightLevelCmd.AddCommand(resourceListCmd("list", "List grouped light level reports", []string{"ID", "ENABLED", "LEVEL"}, groupedLightLevelRow,
		func(ctx context.Context, c *huesdk.Client) ([]huesdk.GroupedLightLevel, error) {
			return c.GetGroupedLightLevels(ctx)
		}))

	groupedLightLevelCmd.AddCommand(resourceGetCmd("get", "Get a grouped light level report", groupedLightLevelText,
		func(ctx context.Context, c *huesdk.Client, id string) (*huesdk.GroupedLightLevel, error) {
			return c.GetGroupedLightLevel(ctx, id)
		}))

	groupedLightLevelCmd.AddCommand(resourceUpdateCmd(UpdateConfig[huesdk.EnabledUpdate]{
		Use:          "update",
		Short:        "Enable/disable a grouped light level report",
		ResourceName: "grouped light level report",
		Update: func(ctx context.Context, c *huesdk.Client, id string, u huesdk.EnabledUpdate) (huesdk.ResourceRef, error) {
			return c.UpdateGroupedLightLevel(ctx, id, u)
		},
		ExtraFlags: enabledFlags,
		ApplyFlags: enabledUpdateApplyFlags,
	}))
}

func groupedLightLevelRow(g huesdk.GroupedLightLevel) []string {
	level := "-"
	if g.Light.LightLevelValid {
		level = fmt.Sprintf("%d", g.Light.LightLevel)
	}
	return []string{g.ID, fmt.Sprintf("%t", g.Enabled), level}
}

func groupedLightLevelText(g huesdk.GroupedLightLevel) string {
	s := fmt.Sprintf("ID:      %s\nEnabled: %t", g.ID, g.Enabled)
	if g.Light.LightLevelValid {
		s += fmt.Sprintf("\nLight level: %d", g.Light.LightLevel)
	}
	return s
}
