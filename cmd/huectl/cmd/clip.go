package cmd

import (
	"context"
	"fmt"
	"strings"

	"github.com/karoloslykos/huesdk"
	"github.com/spf13/cobra"
)

var clipCmd = &cobra.Command{
	Use:   "clip",
	Short: "Read which CLIP v2 resource types this bridge publicly exposes (read-only: no mutable fields)",
}

func init() {
	rootCmd.AddCommand(clipCmd)

	clipCmd.AddCommand(resourceListCmd("list", "List clip resources", []string{"ID", "RESOURCES"}, clipRow,
		func(ctx context.Context, c *huesdk.Client) ([]huesdk.ClipResource, error) {
			return c.GetClipResources(ctx)
		}))

	clipCmd.AddCommand(resourceGetCmd("get", "Get a clip resource", clipText,
		func(ctx context.Context, c *huesdk.Client, id string) (*huesdk.ClipResource, error) {
			return c.GetClipResource(ctx, id)
		}))
}

func clipRow(cr huesdk.ClipResource) []string {
	return []string{cr.ID, strings.Join(cr.Resources, ",")}
}

func clipText(cr huesdk.ClipResource) string {
	return fmt.Sprintf("ID: %s\nResources: %s", cr.ID, strings.Join(cr.Resources, ", "))
}
