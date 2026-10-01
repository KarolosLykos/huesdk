package cmd

import (
	"context"
	"fmt"

	"github.com/karoloslykos/huesdk"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

var convenienceAreaMotionCmd = &cobra.Command{
	Use:   "convenience-area-motion",
	Short: "Manage Hue Secure convenience-area motion",
}

func init() {
	rootCmd.AddCommand(convenienceAreaMotionCmd)

	convenienceAreaMotionCmd.AddCommand(resourceListCmd("list", "List convenience area motion reports", []string{"ID", "ENABLED", "MOTION"}, convenienceAreaMotionRow,
		func(ctx context.Context, c *huesdk.Client) ([]huesdk.ConvenienceAreaMotion, error) {
			return c.GetConvenienceAreaMotions(ctx)
		}))

	convenienceAreaMotionCmd.AddCommand(resourceGetCmd("get", "Get a convenience area motion report", convenienceAreaMotionText,
		func(ctx context.Context, c *huesdk.Client, id string) (*huesdk.ConvenienceAreaMotion, error) {
			return c.GetConvenienceAreaMotion(ctx, id)
		}))

	convenienceAreaMotionCmd.AddCommand(resourceUpdateCmd(UpdateConfig[huesdk.ConvenienceAreaMotionUpdate]{
		Use:          "update",
		Short:        "Enable/disable a convenience area or change its sensitivity",
		ResourceName: "convenience area motion",
		Update: func(ctx context.Context, c *huesdk.Client, id string, u huesdk.ConvenienceAreaMotionUpdate) (huesdk.ResourceRef, error) {
			return c.UpdateConvenienceAreaMotion(ctx, id, u)
		},
		ExtraFlags: func(fs *pflag.FlagSet) {
			enabledFlags(fs)
			sensitivityFlag(fs)
		},
		ApplyFlags: func(cmd *cobra.Command, body *huesdk.ConvenienceAreaMotionUpdate) {
			body.Enabled = applyEnabledFlag(cmd)
			if sensitivity, ok := flagSensitivity(cmd); ok {
				body.Sensitivity = &huesdk.MotionSensitivityUpdate{Sensitivity: sensitivity}
			}
		},
	}))
}

func convenienceAreaMotionRow(m huesdk.ConvenienceAreaMotion) []string {
	motion := "-"
	if m.Motion.MotionValid {
		motion = fmt.Sprintf("%t", m.Motion.Motion)
	}
	return []string{m.ID, fmt.Sprintf("%t", m.Enabled), motion}
}

func convenienceAreaMotionText(m huesdk.ConvenienceAreaMotion) string {
	s := fmt.Sprintf("ID:      %s\nEnabled: %t", m.ID, m.Enabled)
	if m.Motion.MotionValid {
		s += fmt.Sprintf("\nMotion:  %t", m.Motion.Motion)
	}
	if m.Sensitivity != nil {
		s += fmt.Sprintf("\nSensitivity: %d/%d", m.Sensitivity.Sensitivity, m.Sensitivity.SensitivityMax)
	}
	return s
}
