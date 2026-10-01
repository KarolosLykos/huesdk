package cmd

import (
	"context"
	"fmt"

	"github.com/karoloslykos/huesdk"
	"github.com/spf13/cobra"
)

var relativeRotaryCmd = &cobra.Command{
	Use:   "relative-rotary",
	Short: "Read rotary dial state (read-only: no mutable fields)",
}

func init() {
	rootCmd.AddCommand(relativeRotaryCmd)

	relativeRotaryCmd.AddCommand(resourceListCmd("list", "List rotary dials", []string{"ID", "LAST ACTION"}, relativeRotaryRow,
		func(ctx context.Context, c *huesdk.Client) ([]huesdk.RelativeRotary, error) {
			return c.GetRelativeRotaries(ctx)
		}))

	relativeRotaryCmd.AddCommand(resourceGetCmd("get", "Get a rotary dial", relativeRotaryText,
		func(ctx context.Context, c *huesdk.Client, id string) (*huesdk.RelativeRotary, error) {
			return c.GetRelativeRotary(ctx, id)
		}))
}

func relativeRotaryRow(r huesdk.RelativeRotary) []string {
	action := "-"
	if r.RelativeRotary.LastEvent != nil {
		action = r.RelativeRotary.LastEvent.Action
	}
	return []string{r.ID, action}
}

func relativeRotaryText(r huesdk.RelativeRotary) string {
	s := "ID: " + r.ID
	if e := r.RelativeRotary.LastEvent; e != nil {
		s += fmt.Sprintf("\nLast action: %s (%s, %d steps, %dms)",
			e.Action, e.Rotation.Direction, e.Rotation.Steps, e.Rotation.Duration)
	}
	return s
}
