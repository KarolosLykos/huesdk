package cmd

import (
	"context"
	"fmt"

	"github.com/karoloslykos/huesdk"
	"github.com/spf13/cobra"
)

var behaviorScriptCmd = &cobra.Command{
	Use:   "behavior-script",
	Short: "Discover firmware-embedded automation scripts (read-only: scripts ship with the bridge)",
}

func init() {
	rootCmd.AddCommand(behaviorScriptCmd)

	behaviorScriptCmd.AddCommand(resourceListCmd("list", "List behavior scripts", []string{"ID", "NAME", "CATEGORY"}, behaviorScriptRow,
		func(ctx context.Context, c *huesdk.Client) ([]huesdk.BehaviorScript, error) {
			return c.GetBehaviorScripts(ctx)
		}))

	behaviorScriptCmd.AddCommand(resourceGetCmd("get", "Get a behavior script", behaviorScriptText,
		func(ctx context.Context, c *huesdk.Client, id string) (*huesdk.BehaviorScript, error) {
			return c.GetBehaviorScript(ctx, id)
		}))
}

func behaviorScriptRow(b huesdk.BehaviorScript) []string {
	return []string{b.ID, b.Metadata.Name, b.Metadata.Category}
}

func behaviorScriptText(b huesdk.BehaviorScript) string {
	return fmt.Sprintf("ID:          %s\nName:        %s\nCategory:    %s\nDescription: %s\nVersion:     %s",
		b.ID, b.Metadata.Name, b.Metadata.Category, b.Description, b.Version)
}
