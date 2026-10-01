package cmd

import (
	"context"
	"fmt"

	"github.com/karoloslykos/huesdk"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

var powerOutputConfigurationCmd = &cobra.Command{
	Use:   "power-output-configuration",
	Short: "Manage a smart plug's power output mode",
}

func init() {
	rootCmd.AddCommand(powerOutputConfigurationCmd)

	powerOutputConfigurationCmd.AddCommand(resourceListCmd("list", "List power output configurations", []string{"ID", "MODE"}, powerOutputConfigurationRow,
		func(ctx context.Context, c *huesdk.Client) ([]huesdk.PowerOutputConfiguration, error) {
			return c.GetPowerOutputConfigurations(ctx)
		}))

	powerOutputConfigurationCmd.AddCommand(resourceGetCmd("get", "Get a power output configuration", powerOutputConfigurationText,
		func(ctx context.Context, c *huesdk.Client, id string) (*huesdk.PowerOutputConfiguration, error) {
			return c.GetPowerOutputConfiguration(ctx, id)
		}))

	powerOutputConfigurationCmd.AddCommand(resourceUpdateCmd(UpdateConfig[huesdk.PowerOutputConfigurationUpdate]{
		Use:          "update",
		Short:        "Change a smart plug's power output mode",
		ResourceName: "power output configuration",
		Update: func(ctx context.Context, c *huesdk.Client, id string, u huesdk.PowerOutputConfigurationUpdate) (huesdk.ResourceRef, error) {
			return c.UpdatePowerOutputConfiguration(ctx, id, u)
		},
		ExtraFlags: func(fs *pflag.FlagSet) {
			fs.String("mode", "", `"controllable" or "always_on"`)
		},
		ApplyFlags: func(cmd *cobra.Command, body *huesdk.PowerOutputConfigurationUpdate) {
			if v, _ := cmd.Flags().GetString("mode"); cmd.Flags().Changed("mode") {
				body.OutputMode = &huesdk.PowerOutputModeUpdate{Mode: v}
			}
		},
	}))
}

func powerOutputConfigurationRow(p huesdk.PowerOutputConfiguration) []string {
	mode := "-"
	if p.OutputMode != nil {
		mode = p.OutputMode.Mode
	}
	return []string{p.ID, mode}
}

func powerOutputConfigurationText(p huesdk.PowerOutputConfiguration) string {
	s := "ID: " + p.ID
	if p.OutputMode != nil {
		s += fmt.Sprintf("\nMode: %s (%s)\nAvailable modes: %v", p.OutputMode.Mode, p.OutputMode.Status, p.OutputMode.ModeValues)
	}
	return s
}
