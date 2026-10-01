package cmd

import (
	"context"
	"fmt"

	"github.com/karoloslykos/huesdk"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

var sceneCmd = &cobra.Command{
	Use:   "scene",
	Short: "Manage scenes",
}

func init() {
	rootCmd.AddCommand(sceneCmd)

	sceneCmd.AddCommand(resourceListCmd("list", "List scenes", []string{"ID", "NAME", "GROUP"}, sceneRow,
		func(ctx context.Context, c *huesdk.Client) ([]huesdk.Scene, error) { return c.GetScenes(ctx) }))

	sceneCmd.AddCommand(resourceGetCmd("get", "Get a scene", sceneText,
		func(ctx context.Context, c *huesdk.Client, id string) (*huesdk.Scene, error) {
			return c.GetScene(ctx, id)
		}))

	createCmd := resourceCreateCmd(CreateConfig[huesdk.SceneCreate]{
		Use:          "create",
		Short:        "Create a scene",
		ResourceName: "scene",
		Create: func(ctx context.Context, c *huesdk.Client, body huesdk.SceneCreate) (huesdk.ResourceRef, error) {
			return c.CreateScene(ctx, body)
		},
	})
	createCmd.Long = `Create a scene.

A scene's Actions (the per-light states it stores) and Group (the room
or zone it belongs to) are too structured for flags, so this command
only accepts them via --data/--file, e.g.:

  huectl scene create --data '{
    "metadata": {"name": "Movie Night"},
    "group": {"rid": "<room-id>", "rtype": "room"},
    "actions": [{"target": {"rid": "<light-id>", "rtype": "light"}, "action": {"on": {"on": true}, "dimming": {"brightness": 20}}}]
  }'`
	sceneCmd.AddCommand(createCmd)

	sceneCmd.AddCommand(resourceUpdateCmd(UpdateConfig[huesdk.SceneUpdate]{
		Use:          "update",
		Short:        "Update a scene",
		ResourceName: "scene",
		Update: func(ctx context.Context, c *huesdk.Client, id string, u huesdk.SceneUpdate) (huesdk.ResourceRef, error) {
			return c.UpdateScene(ctx, id, u)
		},
		ExtraFlags: nameFlag,
		ApplyFlags: func(cmd *cobra.Command, body *huesdk.SceneUpdate) {
			if name, ok := flagName(cmd); ok {
				meta := huesdk.SceneMetadata{}
				if body.Metadata != nil {
					meta = *body.Metadata
				}
				meta.Name = name
				body.Metadata = &meta
			}
		},
	}))

	sceneCmd.AddCommand(resourceUpdateCmd(UpdateConfig[huesdk.SceneRecall]{
		Use:          "recall",
		Short:        "Activate a scene, recalling its stored light states",
		ResourceName: "scene",
		Update: func(ctx context.Context, c *huesdk.Client, id string, r huesdk.SceneRecall) (huesdk.ResourceRef, error) {
			return c.RecallScene(ctx, id, r)
		},
		ExtraFlags: func(fs *pflag.FlagSet) {
			fs.String("action", "active", `recall action: "active", "dynamic_palette", or "static"`)
		},
		ApplyFlags: func(cmd *cobra.Command, body *huesdk.SceneRecall) {
			action, _ := cmd.Flags().GetString("action")
			body.Action = action
		},
	}))

	sceneCmd.AddCommand(resourceDeleteCmd("delete", "Delete a scene", "scene",
		func(ctx context.Context, c *huesdk.Client, id string) (huesdk.ResourceRef, error) {
			return c.DeleteScene(ctx, id)
		}))
}

func sceneRow(s huesdk.Scene) []string {
	return []string{s.ID, s.Metadata.Name, s.Group.RID}
}

func sceneText(s huesdk.Scene) string {
	text := fmt.Sprintf("ID:      %s\nName:    %s\nGroup:   %s (%s)\nActions: %d", s.ID, s.Metadata.Name, s.Group.RID, s.Group.RType, len(s.Actions))
	if s.Status != nil {
		text += fmt.Sprintf("\nStatus:  %s", s.Status.Active)
	}
	return text
}
