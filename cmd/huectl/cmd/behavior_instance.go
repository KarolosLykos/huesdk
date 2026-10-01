package cmd

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/karoloslykos/huesdk"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

var behaviorInstanceCmd = &cobra.Command{
	Use:   "behavior-instance",
	Short: "Manage automation instances (configured behavior-script runs)",
}

func init() {
	rootCmd.AddCommand(behaviorInstanceCmd)

	behaviorInstanceCmd.AddCommand(resourceListCmd("list", "List behavior instances", []string{"ID", "NAME", "SCRIPT", "ENABLED", "STATUS"}, behaviorInstanceRow,
		func(ctx context.Context, c *huesdk.Client) ([]huesdk.BehaviorInstance, error) {
			return c.GetBehaviorInstances(ctx)
		}))

	behaviorInstanceCmd.AddCommand(resourceGetCmd("get", "Get a behavior instance", behaviorInstanceText,
		func(ctx context.Context, c *huesdk.Client, id string) (*huesdk.BehaviorInstance, error) {
			return c.GetBehaviorInstance(ctx, id)
		}))

	createCmd := resourceCreateCmd(CreateConfig[huesdk.BehaviorInstanceCreate]{
		Use:          "create",
		Short:        "Create an automation instance from a behavior script",
		ResourceName: "behavior instance",
		Create: func(ctx context.Context, c *huesdk.Client, body huesdk.BehaviorInstanceCreate) (huesdk.ResourceRef, error) {
			return c.CreateBehaviorInstance(ctx, body)
		},
		ExtraFlags: func(fs *pflag.FlagSet) {
			fs.String("script-id", "", "id of the behavior_script or behavior_script_formula to instantiate")
			nameFlag(fs)
			enabledFlags(fs)
			fs.String("configuration", "", "JSON configuration, shaped per the script's configuration_schema")
		},
		ApplyFlags: func(cmd *cobra.Command, body *huesdk.BehaviorInstanceCreate) {
			if v, _ := cmd.Flags().GetString("script-id"); cmd.Flags().Changed("script-id") {
				body.ScriptID = v
			}
			if cmd.Flags().Changed("disable") {
				body.Enabled = false
			} else if cmd.Flags().Changed("enable") {
				body.Enabled = true
			}
			if name, ok := flagName(cmd); ok {
				body.Metadata = &huesdk.BehaviorInstanceMetadata{Name: name}
			}
			if v, _ := cmd.Flags().GetString("configuration"); cmd.Flags().Changed("configuration") {
				body.Configuration = json.RawMessage(v)
			}
		},
	})
	createCmd.Long = `Create an automation instance from a behavior script.

Configuration's shape is defined by the script's own configuration_schema
(see "huectl behavior-script get <script-id>"), so --configuration takes
raw JSON rather than per-field flags, e.g.:

  huectl behavior-instance create --script-id <script-id> --name "Wake up" \
      --configuration '{"wake_time":"07:00"}'`
	behaviorInstanceCmd.AddCommand(createCmd)

	updateCmd := resourceUpdateCmd(UpdateConfig[huesdk.BehaviorInstanceUpdate]{
		Use:          "update",
		Short:        "Update a behavior instance",
		ResourceName: "behavior instance",
		Update: func(ctx context.Context, c *huesdk.Client, id string, u huesdk.BehaviorInstanceUpdate) (huesdk.ResourceRef, error) {
			return c.UpdateBehaviorInstance(ctx, id, u)
		},
		ExtraFlags: func(fs *pflag.FlagSet) {
			nameFlag(fs)
			enabledFlags(fs)
			fs.String("configuration", "", "JSON configuration, shaped per the script's configuration_schema")
		},
		ApplyFlags: func(cmd *cobra.Command, body *huesdk.BehaviorInstanceUpdate) {
			body.Enabled = applyEnabledFlag(cmd)
			if name, ok := flagName(cmd); ok {
				body.Metadata = &huesdk.BehaviorInstanceMetadata{Name: name}
			}
			if v, _ := cmd.Flags().GetString("configuration"); cmd.Flags().Changed("configuration") {
				body.Configuration = json.RawMessage(v)
			}
		},
	})
	behaviorInstanceCmd.AddCommand(updateCmd)

	behaviorInstanceCmd.AddCommand(resourceDeleteCmd("delete", "Delete a behavior instance", "behavior instance",
		func(ctx context.Context, c *huesdk.Client, id string) (huesdk.ResourceRef, error) {
			return c.DeleteBehaviorInstance(ctx, id)
		}))
}

func behaviorInstanceRow(b huesdk.BehaviorInstance) []string {
	return []string{b.ID, b.Metadata.Name, b.ScriptID, fmt.Sprintf("%t", b.Enabled), b.Status}
}

func behaviorInstanceText(b huesdk.BehaviorInstance) string {
	s := fmt.Sprintf("ID:      %s\nName:    %s\nScript:  %s\nEnabled: %t\nStatus:  %s", b.ID, b.Metadata.Name, b.ScriptID, b.Enabled, b.Status)
	if b.LastError != "" {
		s += "\nError:   " + b.LastError
	}
	return s
}
