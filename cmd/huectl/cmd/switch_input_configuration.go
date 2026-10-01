package cmd

import (
	"context"
	"fmt"

	"github.com/karoloslykos/huesdk"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

var switchInputConfigurationCmd = &cobra.Command{
	Use:   "switch-input-configuration",
	Short: "Manage a configurable switch device's button layout mode",
}

func init() {
	rootCmd.AddCommand(switchInputConfigurationCmd)

	switchInputConfigurationCmd.AddCommand(resourceListCmd("list", "List switch input configurations", []string{"ID", "MODE"}, switchInputConfigurationRow,
		func(ctx context.Context, c *huesdk.Client) ([]huesdk.SwitchInputConfiguration, error) {
			return c.GetSwitchInputConfigurations(ctx)
		}))

	switchInputConfigurationCmd.AddCommand(resourceGetCmd("get", "Get a switch input configuration", switchInputConfigurationText,
		func(ctx context.Context, c *huesdk.Client, id string) (*huesdk.SwitchInputConfiguration, error) {
			return c.GetSwitchInputConfiguration(ctx, id)
		}))

	switchInputConfigurationCmd.AddCommand(resourceUpdateCmd(UpdateConfig[huesdk.SwitchInputConfigurationUpdate]{
		Use:          "update",
		Short:        "Change a switch device's button layout mode",
		ResourceName: "switch input configuration",
		Update: func(ctx context.Context, c *huesdk.Client, id string, u huesdk.SwitchInputConfigurationUpdate) (huesdk.ResourceRef, error) {
			return c.UpdateSwitchInputConfiguration(ctx, id, u)
		},
		ExtraFlags: func(fs *pflag.FlagSet) {
			fs.String("mode", "", `switch mode, e.g. "switch_single_rocker", "switch_single_pushbutton", "switch_dual_rocker"`)
		},
		ApplyFlags: func(cmd *cobra.Command, body *huesdk.SwitchInputConfigurationUpdate) {
			if v, _ := cmd.Flags().GetString("mode"); cmd.Flags().Changed("mode") {
				body.SwitchMode = &huesdk.SwitchModeUpdate{Mode: v}
			}
		},
	}))
}

func switchInputConfigurationRow(s huesdk.SwitchInputConfiguration) []string {
	mode := "-"
	if s.SwitchMode != nil {
		mode = s.SwitchMode.Mode
	}
	return []string{s.ID, mode}
}

func switchInputConfigurationText(s huesdk.SwitchInputConfiguration) string {
	str := "ID: " + s.ID
	if s.SwitchMode != nil {
		str += fmt.Sprintf("\nMode: %s (%s)\nAvailable modes: %v", s.SwitchMode.Mode, s.SwitchMode.Status, s.SwitchMode.ModeValues)
	}
	return str
}
