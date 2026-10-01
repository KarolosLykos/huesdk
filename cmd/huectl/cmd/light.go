package cmd

import (
	"context"
	"fmt"

	"github.com/karoloslykos/huesdk"
	"github.com/spf13/cobra"
)

var lightCmd = &cobra.Command{
	Use:   "light",
	Short: "Manage lights",
}

func init() {
	rootCmd.AddCommand(lightCmd)

	lightCmd.AddCommand(resourceListCmd("list", "List lights", []string{"ID", "NAME", "ON"}, lightRow,
		func(ctx context.Context, c *huesdk.Client) ([]huesdk.Light, error) { return c.GetLights(ctx) }))

	lightCmd.AddCommand(resourceGetCmd("get", "Get a light", lightText,
		func(ctx context.Context, c *huesdk.Client, id string) (*huesdk.Light, error) {
			return c.GetLight(ctx, id)
		}))

	lightCmd.AddCommand(resourceUpdateCmd(UpdateConfig[huesdk.LightUpdate]{
		Use:          "update",
		Short:        "Update a light (on/off, brightness, color, color temperature)",
		ResourceName: "light",
		Update: func(ctx context.Context, c *huesdk.Client, id string, u huesdk.LightUpdate) (huesdk.ResourceRef, error) {
			return c.UpdateLight(ctx, id, u)
		},
		ExtraFlags: onOffFlags,
		ApplyFlags: func(cmd *cobra.Command, body *huesdk.LightUpdate) {
			applyOnOffFlag(cmd, &body.On)
		},
		Example: `  huectl light update <id> --on
  huectl light update <id> --off
  huectl light update <id> --data '{"dimming":{"brightness":40},"color_temperature":{"mirek":366}}'`,
	}))
}

func lightRow(l huesdk.Light) []string {
	return []string{l.ID, l.Metadata.Name, onOffString(l.On.On)}
}

func lightText(l huesdk.Light) string {
	s := fmt.Sprintf("ID:   %s\nName: %s\nOn:   %s", l.ID, l.Metadata.Name, onOffString(l.On.On))
	if l.Dimming != nil {
		s += fmt.Sprintf("\nBrightness: %.0f%%", l.Dimming.Brightness)
	}
	if l.ColorTemperature != nil && l.ColorTemperature.Mirek != nil {
		s += fmt.Sprintf("\nColor temperature: %d mirek", *l.ColorTemperature.Mirek)
	}
	if l.Color != nil {
		s += fmt.Sprintf("\nColor (xy): %.4f, %.4f", l.Color.XY.X, l.Color.XY.Y)
	}
	return s
}
