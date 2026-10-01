package cmd

import (
	"context"
	"fmt"

	"github.com/karoloslykos/huesdk"
	"github.com/spf13/cobra"
)

var groupedMotionCmd = &cobra.Command{
	Use:   "grouped-motion",
	Short: "Manage aggregate motion reports across a service group",
}

func init() {
	rootCmd.AddCommand(groupedMotionCmd)

	groupedMotionCmd.AddCommand(resourceListCmd("list", "List grouped motion reports", []string{"ID", "ENABLED", "MOTION"}, groupedMotionRow,
		func(ctx context.Context, c *huesdk.Client) ([]huesdk.GroupedMotion, error) {
			return c.GetGroupedMotions(ctx)
		}))

	groupedMotionCmd.AddCommand(resourceGetCmd("get", "Get a grouped motion report", groupedMotionText,
		func(ctx context.Context, c *huesdk.Client, id string) (*huesdk.GroupedMotion, error) {
			return c.GetGroupedMotion(ctx, id)
		}))

	groupedMotionCmd.AddCommand(resourceUpdateCmd(UpdateConfig[huesdk.EnabledUpdate]{
		Use:          "update",
		Short:        "Enable/disable a grouped motion report",
		ResourceName: "grouped motion report",
		Update: func(ctx context.Context, c *huesdk.Client, id string, u huesdk.EnabledUpdate) (huesdk.ResourceRef, error) {
			return c.UpdateGroupedMotion(ctx, id, u)
		},
		ExtraFlags: enabledFlags,
		ApplyFlags: enabledUpdateApplyFlags,
	}))
}

func groupedMotionRow(g huesdk.GroupedMotion) []string {
	motion := "-"
	if g.Motion.MotionValid {
		motion = fmt.Sprintf("%t", g.Motion.Motion)
	}
	return []string{g.ID, fmt.Sprintf("%t", g.Enabled), motion}
}

func groupedMotionText(g huesdk.GroupedMotion) string {
	s := fmt.Sprintf("ID:      %s\nEnabled: %t", g.ID, g.Enabled)
	if g.Motion.MotionValid {
		s += fmt.Sprintf("\nMotion:  %t", g.Motion.Motion)
	}
	return s
}
