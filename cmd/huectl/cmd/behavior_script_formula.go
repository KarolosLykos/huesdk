package cmd

import (
	"context"
	"fmt"

	"github.com/karoloslykos/huesdk"
	"github.com/spf13/cobra"
)

var behaviorScriptFormulaCmd = &cobra.Command{
	Use:   "behavior-script-formula",
	Short: "Manage user-authored HSL automation scripts (creation is currently restricted by the bridge)",
}

func init() {
	rootCmd.AddCommand(behaviorScriptFormulaCmd)

	behaviorScriptFormulaCmd.AddCommand(resourceListCmd("list", "List behavior script formulas", []string{"ID", "NAME", "LANGUAGE"}, behaviorScriptFormulaRow,
		func(ctx context.Context, c *huesdk.Client) ([]huesdk.BehaviorScriptFormula, error) {
			return c.GetBehaviorScriptFormulas(ctx)
		}))

	behaviorScriptFormulaCmd.AddCommand(resourceGetCmd("get", "Get a behavior script formula", behaviorScriptFormulaText,
		func(ctx context.Context, c *huesdk.Client, id string) (*huesdk.BehaviorScriptFormula, error) {
			return c.GetBehaviorScriptFormula(ctx, id)
		}))

	createCmd := resourceCreateCmd(CreateConfig[huesdk.BehaviorScriptFormulaCreate]{
		Use:          "create",
		Short:        "Create a user-authored script (restricted; expect an error unless your application key has access)",
		ResourceName: "behavior script formula",
		Create: func(ctx context.Context, c *huesdk.Client, body huesdk.BehaviorScriptFormulaCreate) (huesdk.ResourceRef, error) {
			return c.CreateBehaviorScriptFormula(ctx, body)
		},
	})
	createCmd.Long = `Create a user-authored HSL script.

Per the official API reference, formula creation is currently restricted
for most application keys; expect an error unless yours has been
granted access. The body is script-defined, so this command only
accepts it via --data/--file, e.g.:

  huectl behavior-script-formula create --data '{
    "description": "...",
    "configuration_schema": {},
    "metadata": {"name": "My Formula"},
    "language": "hsl",
    "content": "..."
  }'`
	behaviorScriptFormulaCmd.AddCommand(createCmd)

	behaviorScriptFormulaCmd.AddCommand(resourceDeleteCmd("delete", "Delete a behavior script formula (also deletes any instance referencing it)", "behavior script formula",
		func(ctx context.Context, c *huesdk.Client, id string) (huesdk.ResourceRef, error) {
			return c.DeleteBehaviorScriptFormula(ctx, id)
		}))
}

func behaviorScriptFormulaRow(b huesdk.BehaviorScriptFormula) []string {
	return []string{b.ID, b.Metadata.Name, b.Language}
}

func behaviorScriptFormulaText(b huesdk.BehaviorScriptFormula) string {
	return fmt.Sprintf("ID:          %s\nName:        %s\nLanguage:    %s\nDescription: %s",
		b.ID, b.Metadata.Name, b.Language, b.Description)
}
