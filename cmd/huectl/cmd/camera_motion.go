package cmd

import (
	"context"
	"fmt"

	"github.com/karoloslykos/huesdk"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

var cameraMotionCmd = &cobra.Command{
	Use:   "camera-motion",
	Short: "Manage camera-based motion sensors",
}

func init() {
	rootCmd.AddCommand(cameraMotionCmd)

	cameraMotionCmd.AddCommand(resourceListCmd("list", "List camera motion sensors", []string{"ID", "ENABLED", "MOTION"}, cameraMotionRow,
		func(ctx context.Context, c *huesdk.Client) ([]huesdk.CameraMotion, error) {
			return c.GetCameraMotions(ctx)
		}))

	cameraMotionCmd.AddCommand(resourceGetCmd("get", "Get a camera motion sensor", cameraMotionText,
		func(ctx context.Context, c *huesdk.Client, id string) (*huesdk.CameraMotion, error) {
			return c.GetCameraMotion(ctx, id)
		}))

	cameraMotionCmd.AddCommand(resourceUpdateCmd(UpdateConfig[huesdk.CameraMotionUpdate]{
		Use:          "update",
		Short:        "Enable/disable a camera motion sensor or change its sensitivity",
		ResourceName: "camera motion sensor",
		Update: func(ctx context.Context, c *huesdk.Client, id string, u huesdk.CameraMotionUpdate) (huesdk.ResourceRef, error) {
			return c.UpdateCameraMotion(ctx, id, u)
		},
		ExtraFlags: func(fs *pflag.FlagSet) {
			enabledFlags(fs)
			sensitivityFlag(fs)
		},
		ApplyFlags: func(cmd *cobra.Command, body *huesdk.CameraMotionUpdate) {
			body.Enabled = applyEnabledFlag(cmd)
			if sensitivity, ok := flagSensitivity(cmd); ok {
				body.Sensitivity = &huesdk.MotionSensitivityUpdate{Sensitivity: sensitivity}
			}
		},
	}))
}

func cameraMotionRow(m huesdk.CameraMotion) []string {
	motion := "-"
	if m.Motion.Report != nil {
		motion = fmt.Sprintf("%t", m.Motion.Report.Motion)
	}
	return []string{m.ID, fmt.Sprintf("%t", m.Enabled), motion}
}

func cameraMotionText(m huesdk.CameraMotion) string {
	s := fmt.Sprintf("ID:      %s\nEnabled: %t", m.ID, m.Enabled)
	if m.Motion.Report != nil {
		s += fmt.Sprintf("\nMotion:  %t (changed %s)", m.Motion.Report.Motion, m.Motion.Report.Changed)
	}
	if m.Sensitivity != nil {
		s += fmt.Sprintf("\nSensitivity: %d/%d", m.Sensitivity.Sensitivity, m.Sensitivity.SensitivityMax)
	}
	return s
}
