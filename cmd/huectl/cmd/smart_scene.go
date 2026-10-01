package cmd

import (
	"context"
	"fmt"

	"github.com/karoloslykos/huesdk"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

var smartSceneCmd = &cobra.Command{
	Use:   "smart-scene",
	Short: "Manage smart scenes (weekly scene schedules)",
}

func init() {
	rootCmd.AddCommand(smartSceneCmd)

	smartSceneCmd.AddCommand(resourceListCmd("list", "List smart scenes", []string{"ID", "NAME", "STATE"}, smartSceneRow,
		func(ctx context.Context, c *huesdk.Client) ([]huesdk.SmartScene, error) { return c.GetSmartScenes(ctx) }))

	smartSceneCmd.AddCommand(resourceGetCmd("get", "Get a smart scene", smartSceneText,
		func(ctx context.Context, c *huesdk.Client, id string) (*huesdk.SmartScene, error) {
			return c.GetSmartScene(ctx, id)
		}))

	createCmd := resourceCreateCmd(CreateConfig[huesdk.SmartSceneCreate]{
		Use:          "create",
		Short:        "Create a smart scene",
		ResourceName: "smart scene",
		Create: func(ctx context.Context, c *huesdk.Client, body huesdk.SmartSceneCreate) (huesdk.ResourceRef, error) {
			return c.CreateSmartScene(ctx, body)
		},
	})
	createCmd.Long = `Create a smart scene.

A smart scene's WeekTimeslots (which scenes recall at which times, on
which weekdays) is too structured for flags, so this command only
accepts it via --data/--file, e.g.:

  huectl smart-scene create --data '{
    "metadata": {"name": "Weekday Routine"},
    "group": {"rid": "<room-id>", "rtype": "room"},
    "week_timeslots": [{
      "recurrence": ["monday", "tuesday", "wednesday", "thursday", "friday"],
      "timeslots": [{
        "start_time": {"kind": "time", "time": {"hour": 7, "minute": 0}},
        "target": {"rid": "<scene-id>", "rtype": "scene"}
      }]
    }]
  }'`
	smartSceneCmd.AddCommand(createCmd)

	smartSceneCmd.AddCommand(resourceUpdateCmd(UpdateConfig[huesdk.SmartSceneUpdate]{
		Use:          "update",
		Short:        "Update a smart scene",
		ResourceName: "smart scene",
		Update: func(ctx context.Context, c *huesdk.Client, id string, u huesdk.SmartSceneUpdate) (huesdk.ResourceRef, error) {
			return c.UpdateSmartScene(ctx, id, u)
		},
		ExtraFlags: nameFlag,
		ApplyFlags: func(cmd *cobra.Command, body *huesdk.SmartSceneUpdate) {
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

	smartSceneCmd.AddCommand(resourceUpdateCmd(UpdateConfig[huesdk.SmartSceneRecall]{
		Use:          "recall",
		Short:        "Activate or deactivate a smart scene's schedule",
		ResourceName: "smart scene",
		Update: func(ctx context.Context, c *huesdk.Client, id string, r huesdk.SmartSceneRecall) (huesdk.ResourceRef, error) {
			return c.RecallSmartScene(ctx, id, r)
		},
		ExtraFlags: func(fs *pflag.FlagSet) {
			fs.String("action", "activate", `"activate" or "deactivate"`)
		},
		ApplyFlags: func(cmd *cobra.Command, body *huesdk.SmartSceneRecall) {
			action, _ := cmd.Flags().GetString("action")
			body.Action = action
		},
	}))

	smartSceneCmd.AddCommand(resourceDeleteCmd("delete", "Delete a smart scene", "smart scene",
		func(ctx context.Context, c *huesdk.Client, id string) (huesdk.ResourceRef, error) {
			return c.DeleteSmartScene(ctx, id)
		}))
}

func smartSceneRow(s huesdk.SmartScene) []string {
	return []string{s.ID, s.Metadata.Name, s.State}
}

func smartSceneText(s huesdk.SmartScene) string {
	text := fmt.Sprintf("ID:    %s\nName:  %s\nGroup: %s (%s)\nState: %s", s.ID, s.Metadata.Name, s.Group.RID, s.Group.RType, s.State)
	if s.ActiveTimeslot != nil {
		text += fmt.Sprintf("\nActive timeslot: %d (%s)", s.ActiveTimeslot.TimeslotID, s.ActiveTimeslot.Weekday)
	}
	return text
}
