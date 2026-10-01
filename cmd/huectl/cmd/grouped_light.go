package cmd

import (
	"context"
	"fmt"

	"github.com/karoloslykos/huesdk"
	"github.com/spf13/cobra"
)

var groupedLightCmd = &cobra.Command{
	Use:   "grouped-light",
	Short: "Control a whole room or zone's lights at once",
}

func init() {
	rootCmd.AddCommand(groupedLightCmd)

	groupedLightCmd.AddCommand(resourceListCmd("list", "List grouped lights", []string{"ID", "OWNER", "ON"}, groupedLightRow,
		func(ctx context.Context, c *huesdk.Client) ([]huesdk.GroupedLight, error) {
			return c.GetGroupedLights(ctx)
		}))

	groupedLightCmd.AddCommand(resourceGetCmd("get", "Get a grouped light", groupedLightText,
		func(ctx context.Context, c *huesdk.Client, id string) (*huesdk.GroupedLight, error) {
			return c.GetGroupedLight(ctx, id)
		}))

	groupedLightCmd.AddCommand(resourceUpdateCmd(UpdateConfig[huesdk.GroupedLightUpdate]{
		Use:          "update",
		Short:        "Update every light in a room or zone at once (on/off, brightness, color, color temperature)",
		ResourceName: "grouped light",
		Update: func(ctx context.Context, c *huesdk.Client, id string, u huesdk.GroupedLightUpdate) (huesdk.ResourceRef, error) {
			return c.UpdateGroupedLight(ctx, id, u)
		},
		ExtraFlags: onOffFlags,
		ApplyFlags: func(cmd *cobra.Command, body *huesdk.GroupedLightUpdate) {
			applyOnOffFlag(cmd, &body.On)
		},
	}))
}

func groupedLightRow(g huesdk.GroupedLight) []string {
	on := "-"
	if g.On != nil {
		on = onOffString(g.On.On)
	}
	return []string{g.ID, g.Owner.RID, on}
}

func groupedLightText(g huesdk.GroupedLight) string {
	s := fmt.Sprintf("ID:    %s\nOwner: %s (%s)", g.ID, g.Owner.RID, g.Owner.RType)
	if g.On != nil {
		s += fmt.Sprintf("\nOn:    %s", onOffString(g.On.On))
	}
	if g.Dimming != nil {
		s += fmt.Sprintf("\nBrightness: %.0f%%", g.Dimming.Brightness)
	}
	return s
}
