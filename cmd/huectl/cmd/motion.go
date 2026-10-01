package cmd

import (
	"context"
	"fmt"

	"github.com/karoloslykos/huesdk"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

var motionCmd = &cobra.Command{
	Use:   "motion",
	Short: "Manage motion sensors",
}

func init() {
	rootCmd.AddCommand(motionCmd)

	motionCmd.AddCommand(resourceListCmd("list", "List motion sensors", []string{"ID", "ENABLED", "MOTION"}, motionRow,
		func(ctx context.Context, c *huesdk.Client) ([]huesdk.Motion, error) { return c.GetMotionSensors(ctx) }))

	motionCmd.AddCommand(resourceGetCmd("get", "Get a motion sensor", motionText,
		func(ctx context.Context, c *huesdk.Client, id string) (*huesdk.Motion, error) {
			return c.GetMotionSensor(ctx, id)
		}))

	motionCmd.AddCommand(resourceUpdateCmd(UpdateConfig[huesdk.MotionUpdate]{
		Use:          "update",
		Short:        "Enable/disable a motion sensor or change its sensitivity",
		ResourceName: "motion sensor",
		Update: func(ctx context.Context, c *huesdk.Client, id string, u huesdk.MotionUpdate) (huesdk.ResourceRef, error) {
			return c.UpdateMotionSensor(ctx, id, u)
		},
		ExtraFlags: func(fs *pflag.FlagSet) {
			enabledFlags(fs)
			sensitivityFlag(fs)
		},
		ApplyFlags: func(cmd *cobra.Command, body *huesdk.MotionUpdate) {
			body.Enabled = applyEnabledFlag(cmd)
			if sensitivity, ok := flagSensitivity(cmd); ok {
				body.Sensitivity = &huesdk.MotionSensitivityUpdate{Sensitivity: sensitivity}
			}
		},
	}))
}

func motionRow(m huesdk.Motion) []string {
	motion := "-"
	if m.Motion.Report != nil {
		motion = fmt.Sprintf("%t", m.Motion.Report.Motion)
	}
	return []string{m.ID, fmt.Sprintf("%t", m.Enabled), motion}
}

func motionText(m huesdk.Motion) string {
	s := fmt.Sprintf("ID:      %s\nEnabled: %t", m.ID, m.Enabled)
	if m.Motion.Report != nil {
		s += fmt.Sprintf("\nMotion:  %t (changed %s)", m.Motion.Report.Motion, m.Motion.Report.Changed)
	}
	if m.Sensitivity != nil {
		s += fmt.Sprintf("\nSensitivity: %d/%d", m.Sensitivity.Sensitivity, m.Sensitivity.SensitivityMax)
	}
	return s
}
