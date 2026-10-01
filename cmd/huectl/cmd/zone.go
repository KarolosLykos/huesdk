package cmd

import (
	"context"
	"fmt"

	"github.com/karoloslykos/huesdk"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

var zoneCmd = &cobra.Command{
	Use:   "zone",
	Short: "Manage zones",
}

func init() {
	rootCmd.AddCommand(zoneCmd)

	zoneCmd.AddCommand(resourceListCmd("list", "List zones", []string{"ID", "NAME", "ARCHETYPE"}, zoneRow,
		func(ctx context.Context, c *huesdk.Client) ([]huesdk.Zone, error) { return c.GetZones(ctx) }))

	zoneCmd.AddCommand(resourceGetCmd("get", "Get a zone", zoneText,
		func(ctx context.Context, c *huesdk.Client, id string) (*huesdk.Zone, error) {
			return c.GetZone(ctx, id)
		}))

	zoneCmd.AddCommand(resourceCreateCmd(CreateConfig[huesdk.ZoneCreate]{
		Use:          "create",
		Short:        "Create a zone",
		ResourceName: "zone",
		Create: func(ctx context.Context, c *huesdk.Client, body huesdk.ZoneCreate) (huesdk.ResourceRef, error) {
			return c.CreateZone(ctx, body)
		},
		ExtraFlags: func(fs *pflag.FlagSet) {
			nameFlag(fs)
			archetypeFlag(fs)
			childrenFlag(fs)
		},
		ApplyFlags: func(cmd *cobra.Command, body *huesdk.ZoneCreate) {
			applyMetadataFlags(cmd, &body.Metadata)
			if children := flagChildren(cmd); len(children) > 0 {
				body.Children = children
			}
		},
	}))

	zoneCmd.AddCommand(resourceUpdateCmd(UpdateConfig[huesdk.ZoneUpdate]{
		Use:          "update",
		Short:        "Update a zone",
		ResourceName: "zone",
		Update: func(ctx context.Context, c *huesdk.Client, id string, u huesdk.ZoneUpdate) (huesdk.ResourceRef, error) {
			return c.UpdateZone(ctx, id, u)
		},
		ExtraFlags: func(fs *pflag.FlagSet) {
			nameFlag(fs)
			archetypeFlag(fs)
			childrenFlag(fs)
		},
		ApplyFlags: func(cmd *cobra.Command, body *huesdk.ZoneUpdate) {
			meta := huesdk.Metadata{}
			if body.Metadata != nil {
				meta = *body.Metadata
			}
			if applyMetadataFlags(cmd, &meta) {
				body.Metadata = &meta
			}
			if children := flagChildren(cmd); len(children) > 0 {
				body.Children = children
			}
		},
	}))

	zoneCmd.AddCommand(resourceDeleteCmd("delete", "Delete a zone", "zone",
		func(ctx context.Context, c *huesdk.Client, id string) (huesdk.ResourceRef, error) {
			return c.DeleteZone(ctx, id)
		}))
}

func zoneRow(z huesdk.Zone) []string {
	return []string{z.ID, z.Metadata.Name, z.Metadata.Archetype}
}

func zoneText(z huesdk.Zone) string {
	s := fmt.Sprintf("ID:        %s\nName:      %s\nArchetype: %s\nChildren:  %d", z.ID, z.Metadata.Name, z.Metadata.Archetype, len(z.Children))
	for _, child := range z.Children {
		s += fmt.Sprintf("\n  - %s (%s)", child.RID, child.RType)
	}
	return s
}
