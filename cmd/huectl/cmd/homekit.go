package cmd

import (
	"context"
	"fmt"

	"github.com/karoloslykos/huesdk"
	"github.com/spf13/cobra"
)

var homekitCmd = &cobra.Command{
	Use:   "homekit",
	Short: "Manage Apple HomeKit bridging",
}

func init() {
	rootCmd.AddCommand(homekitCmd)

	homekitCmd.AddCommand(resourceListCmd("list", "List homekit resources", []string{"ID", "STATUS"}, homekitRow,
		func(ctx context.Context, c *huesdk.Client) ([]huesdk.Homekit, error) { return c.GetHomekits(ctx) }))

	homekitCmd.AddCommand(resourceGetCmd("get", "Get the homekit resource", homekitText,
		func(ctx context.Context, c *huesdk.Client, id string) (*huesdk.Homekit, error) {
			return c.GetHomekit(ctx, id)
		}))

	homekitCmd.AddCommand(resourceActionCmd("reset", "Reset HomeKit pairing, requiring it to be re-paired with the Home app", "reset", "homekit",
		func(ctx context.Context, c *huesdk.Client, id string) (huesdk.ResourceRef, error) {
			return c.ResetHomekit(ctx, id)
		}))
}

func homekitRow(h huesdk.Homekit) []string {
	return []string{h.ID, h.Status}
}

func homekitText(h huesdk.Homekit) string {
	return fmt.Sprintf("ID:     %s\nStatus: %s", h.ID, h.Status)
}
