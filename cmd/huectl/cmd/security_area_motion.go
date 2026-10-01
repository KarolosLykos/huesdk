package cmd

import (
	"context"
	"fmt"

	"github.com/karoloslykos/huesdk"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

var securityAreaMotionCmd = &cobra.Command{
	Use:   "security-area-motion",
	Short: "Manage Hue Secure security-area motion",
}

func init() {
	rootCmd.AddCommand(securityAreaMotionCmd)

	securityAreaMotionCmd.AddCommand(resourceListCmd("list", "List security area motion reports", []string{"ID", "ENABLED", "MOTION"}, securityAreaMotionRow,
		func(ctx context.Context, c *huesdk.Client) ([]huesdk.SecurityAreaMotion, error) {
			return c.GetSecurityAreaMotions(ctx)
		}))

	securityAreaMotionCmd.AddCommand(resourceGetCmd("get", "Get a security area motion report", securityAreaMotionText,
		func(ctx context.Context, c *huesdk.Client, id string) (*huesdk.SecurityAreaMotion, error) {
			return c.GetSecurityAreaMotion(ctx, id)
		}))

	securityAreaMotionCmd.AddCommand(resourceUpdateCmd(UpdateConfig[huesdk.SecurityAreaMotionUpdate]{
		Use:          "update",
		Short:        "Enable/disable a security area or change its sensitivity",
		ResourceName: "security area motion",
		Update: func(ctx context.Context, c *huesdk.Client, id string, u huesdk.SecurityAreaMotionUpdate) (huesdk.ResourceRef, error) {
			return c.UpdateSecurityAreaMotion(ctx, id, u)
		},
		ExtraFlags: func(fs *pflag.FlagSet) {
			enabledFlags(fs)
			sensitivityFlag(fs)
		},
		ApplyFlags: func(cmd *cobra.Command, body *huesdk.SecurityAreaMotionUpdate) {
			body.Enabled = applyEnabledFlag(cmd)
			if sensitivity, ok := flagSensitivity(cmd); ok {
				body.Sensitivity = &huesdk.MotionSensitivityUpdate{Sensitivity: sensitivity}
			}
		},
	}))
}

func securityAreaMotionRow(m huesdk.SecurityAreaMotion) []string {
	motion := "-"
	if m.Motion.MotionValid {
		motion = fmt.Sprintf("%t", m.Motion.Motion)
	}
	return []string{m.ID, fmt.Sprintf("%t", m.Enabled), motion}
}

func securityAreaMotionText(m huesdk.SecurityAreaMotion) string {
	s := fmt.Sprintf("ID:      %s\nEnabled: %t", m.ID, m.Enabled)
	if m.Motion.MotionValid {
		s += fmt.Sprintf("\nMotion:  %t", m.Motion.Motion)
	}
	if m.Sensitivity != nil {
		s += fmt.Sprintf("\nSensitivity: %d/%d", m.Sensitivity.Sensitivity, m.Sensitivity.SensitivityMax)
	}
	return s
}
