package cmd

import (
	"context"
	"fmt"

	"github.com/karoloslykos/huesdk"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

var roomCmd = &cobra.Command{
	Use:   "room",
	Short: "Manage rooms",
}

func init() {
	rootCmd.AddCommand(roomCmd)

	roomCmd.AddCommand(resourceListCmd("list", "List rooms", []string{"ID", "NAME", "ARCHETYPE"}, roomRow,
		func(ctx context.Context, c *huesdk.Client) ([]huesdk.Room, error) { return c.GetRooms(ctx) }))

	roomCmd.AddCommand(resourceGetCmd("get", "Get a room", roomText,
		func(ctx context.Context, c *huesdk.Client, id string) (*huesdk.Room, error) {
			return c.GetRoom(ctx, id)
		}))

	roomCmd.AddCommand(resourceCreateCmd(CreateConfig[huesdk.RoomCreate]{
		Use:          "create",
		Short:        "Create a room",
		ResourceName: "room",
		Create: func(ctx context.Context, c *huesdk.Client, body huesdk.RoomCreate) (huesdk.ResourceRef, error) {
			return c.CreateRoom(ctx, body)
		},
		ExtraFlags: func(fs *pflag.FlagSet) {
			nameFlag(fs)
			archetypeFlag(fs)
			childrenFlag(fs)
		},
		ApplyFlags: func(cmd *cobra.Command, body *huesdk.RoomCreate) {
			applyMetadataFlags(cmd, &body.Metadata)
			if children := flagChildren(cmd); len(children) > 0 {
				body.Children = children
			}
		},
		Example: `  huectl room create --name Kitchen --archetype kitchen --device <device-id>
  huectl room create --name Kitchen --device <device-id-1> --device <device-id-2>`,
	}))

	roomCmd.AddCommand(resourceUpdateCmd(UpdateConfig[huesdk.RoomUpdate]{
		Use:          "update",
		Short:        "Update a room",
		ResourceName: "room",
		Update: func(ctx context.Context, c *huesdk.Client, id string, u huesdk.RoomUpdate) (huesdk.ResourceRef, error) {
			return c.UpdateRoom(ctx, id, u)
		},
		ExtraFlags: func(fs *pflag.FlagSet) {
			nameFlag(fs)
			archetypeFlag(fs)
			childrenFlag(fs)
		},
		ApplyFlags: func(cmd *cobra.Command, body *huesdk.RoomUpdate) {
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

	roomCmd.AddCommand(resourceDeleteCmd("delete", "Delete a room", "room",
		func(ctx context.Context, c *huesdk.Client, id string) (huesdk.ResourceRef, error) {
			return c.DeleteRoom(ctx, id)
		}))
}

func roomRow(r huesdk.Room) []string {
	return []string{r.ID, r.Metadata.Name, r.Metadata.Archetype}
}

func roomText(r huesdk.Room) string {
	s := fmt.Sprintf("ID:        %s\nName:      %s\nArchetype: %s\nChildren:  %d", r.ID, r.Metadata.Name, r.Metadata.Archetype, len(r.Children))
	for _, child := range r.Children {
		s += fmt.Sprintf("\n  - %s (%s)", child.RID, child.RType)
	}
	return s
}
