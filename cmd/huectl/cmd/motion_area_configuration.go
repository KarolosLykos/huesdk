package cmd

import (
	"context"
	"fmt"

	"github.com/karoloslykos/huesdk"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

var motionAreaConfigurationCmd = &cobra.Command{
	Use:   "motion-area-configuration",
	Short: "Manage Hue Secure motion areas",
}

func init() {
	rootCmd.AddCommand(motionAreaConfigurationCmd)

	motionAreaConfigurationCmd.AddCommand(resourceListCmd("list", "List motion areas", []string{"ID", "NAME", "ENABLED", "HEALTH"}, motionAreaConfigurationRow,
		func(ctx context.Context, c *huesdk.Client) ([]huesdk.MotionAreaConfiguration, error) {
			return c.GetMotionAreaConfigurations(ctx)
		}))

	motionAreaConfigurationCmd.AddCommand(resourceGetCmd("get", "Get a motion area", motionAreaConfigurationText,
		func(ctx context.Context, c *huesdk.Client, id string) (*huesdk.MotionAreaConfiguration, error) {
			return c.GetMotionAreaConfiguration(ctx, id)
		}))

	motionAreaConfigurationCmd.AddCommand(resourceCreateCmd(CreateConfig[huesdk.MotionAreaConfigurationCreate]{
		Use:          "create",
		Short:        "Create a motion area spanning one or more cameras",
		ResourceName: "motion area",
		Create: func(ctx context.Context, c *huesdk.Client, body huesdk.MotionAreaConfigurationCreate) (huesdk.ResourceRef, error) {
			return c.CreateMotionAreaConfiguration(ctx, body)
		},
		ExtraFlags: func(fs *pflag.FlagSet) {
			nameFlag(fs)
			fs.String("group", "", "zone id this area belongs to")
			fs.StringSlice("participant", nil, "candidate camera/device id to include (repeatable; see motion-area-candidate list)")
			enabledFlags(fs)
		},
		ApplyFlags: func(cmd *cobra.Command, body *huesdk.MotionAreaConfigurationCreate) {
			if name, ok := flagName(cmd); ok {
				body.Name = name
			}
			if group, _ := cmd.Flags().GetString("group"); cmd.Flags().Changed("group") {
				body.Group = huesdk.ResourceRef{RID: group, RType: "zone"}
			}
			if ids, _ := cmd.Flags().GetStringSlice("participant"); len(ids) > 0 {
				body.Participants = motionAreaParticipantRefs(ids)
			}
			body.Enabled = applyEnabledFlag(cmd)
		},
	}))

	motionAreaConfigurationCmd.AddCommand(resourceUpdateCmd(UpdateConfig[huesdk.MotionAreaConfigurationUpdate]{
		Use:          "update",
		Short:        "Update a motion area",
		ResourceName: "motion area",
		Update: func(ctx context.Context, c *huesdk.Client, id string, u huesdk.MotionAreaConfigurationUpdate) (huesdk.ResourceRef, error) {
			return c.UpdateMotionAreaConfiguration(ctx, id, u)
		},
		ExtraFlags: func(fs *pflag.FlagSet) {
			nameFlag(fs)
			fs.String("group", "", "zone id this area belongs to")
			fs.StringSlice("participant", nil, "candidate camera/device id to include (repeatable; see motion-area-candidate list)")
			enabledFlags(fs)
		},
		ApplyFlags: func(cmd *cobra.Command, body *huesdk.MotionAreaConfigurationUpdate) {
			if name, ok := flagName(cmd); ok {
				body.Name = &name
			}
			if group, _ := cmd.Flags().GetString("group"); cmd.Flags().Changed("group") {
				body.Group = &huesdk.ResourceRef{RID: group, RType: "zone"}
			}
			if ids, _ := cmd.Flags().GetStringSlice("participant"); len(ids) > 0 {
				body.Participants = motionAreaParticipantRefs(ids)
			}
			body.Enabled = applyEnabledFlag(cmd)
		},
	}))

	motionAreaConfigurationCmd.AddCommand(resourceDeleteCmd("delete", "Delete a motion area", "motion area",
		func(ctx context.Context, c *huesdk.Client, id string) (huesdk.ResourceRef, error) {
			return c.DeleteMotionAreaConfiguration(ctx, id)
		}))
}

func motionAreaParticipantRefs(ids []string) []huesdk.MotionAreaParticipantRef {
	refs := make([]huesdk.MotionAreaParticipantRef, len(ids))
	for i, id := range ids {
		refs[i] = huesdk.MotionAreaParticipantRef{Resource: huesdk.ResourceRef{RID: id, RType: "device"}}
	}
	return refs
}

func motionAreaConfigurationRow(m huesdk.MotionAreaConfiguration) []string {
	return []string{m.ID, m.Name, fmt.Sprintf("%t", m.Enabled), m.Health}
}

func motionAreaConfigurationText(m huesdk.MotionAreaConfiguration) string {
	s := fmt.Sprintf("ID:           %s\nName:         %s\nGroup:        %s (%s)\nEnabled:      %t\nHealth:       %s",
		m.ID, m.Name, m.Group.RID, m.Group.RType, m.Enabled, m.Health)
	s += fmt.Sprintf("\nParticipants: %d", len(m.Participants))
	for _, p := range m.Participants {
		s += fmt.Sprintf("\n  - %s: %s", p.Resource.RID, p.Status.Health)
	}
	return s
}
