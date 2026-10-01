package cmd

import (
	"context"
	"fmt"

	"github.com/karoloslykos/huesdk"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

var buttonCmd = &cobra.Command{
	Use:   "button",
	Short: "Manage buttons",
}

func init() {
	rootCmd.AddCommand(buttonCmd)

	buttonCmd.AddCommand(resourceListCmd("list", "List buttons", []string{"ID", "LAST EVENT"}, buttonRow,
		func(ctx context.Context, c *huesdk.Client) ([]huesdk.Button, error) { return c.GetButtons(ctx) }))

	buttonCmd.AddCommand(resourceGetCmd("get", "Get a button", buttonText,
		func(ctx context.Context, c *huesdk.Client, id string) (*huesdk.Button, error) {
			return c.GetButton(ctx, id)
		}))

	buttonCmd.AddCommand(resourceUpdateCmd(UpdateConfig[huesdk.ButtonUpdate]{
		Use:          "update",
		Short:        "Change a button's control ID or repeat interval",
		ResourceName: "button",
		Update: func(ctx context.Context, c *huesdk.Client, id string, u huesdk.ButtonUpdate) (huesdk.ResourceRef, error) {
			return c.UpdateButton(ctx, id, u)
		},
		ExtraFlags: func(fs *pflag.FlagSet) {
			fs.Int("control-id", -1, "control id, unique per device")
			fs.Int("repeat-interval", -1, "repeat event interval in milliseconds")
		},
		ApplyFlags: func(cmd *cobra.Command, body *huesdk.ButtonUpdate) {
			if v, _ := cmd.Flags().GetInt("control-id"); cmd.Flags().Changed("control-id") {
				body.Metadata = &huesdk.ButtonMetadataUpdate{ControlID: v}
			}
			if v, _ := cmd.Flags().GetInt("repeat-interval"); cmd.Flags().Changed("repeat-interval") {
				body.Button = &huesdk.ButtonStateUpdate{RepeatInterval: v}
			}
		},
	}))
}

func buttonRow(b huesdk.Button) []string {
	event := "-"
	if b.Button != nil && b.Button.Report != nil {
		event = b.Button.Report.Event
	}
	return []string{b.ID, event}
}

func buttonText(b huesdk.Button) string {
	s := "ID: " + b.ID
	if b.Metadata != nil {
		s += fmt.Sprintf("\nControl ID: %d", b.Metadata.ControlID)
	}
	if b.Button != nil && b.Button.Report != nil {
		s += fmt.Sprintf("\nLast event: %s (updated %s)", b.Button.Report.Event, b.Button.Report.Updated)
	}
	return s
}
