package cmd

import (
	"context"
	"fmt"

	"github.com/karoloslykos/huesdk"
	"github.com/spf13/cobra"
)

var motionAreaCandidateCmd = &cobra.Command{
	Use:   "motion-area-candidate",
	Short: "Read cameras eligible to join a motion area (read-only: no mutable fields)",
}

func init() {
	rootCmd.AddCommand(motionAreaCandidateCmd)

	motionAreaCandidateCmd.AddCommand(resourceListCmd("list", "List motion area candidates", []string{"ID", "OWNER"}, motionAreaCandidateRow,
		func(ctx context.Context, c *huesdk.Client) ([]huesdk.MotionAreaCandidate, error) {
			return c.GetMotionAreaCandidates(ctx)
		}))

	motionAreaCandidateCmd.AddCommand(resourceGetCmd("get", "Get a motion area candidate", motionAreaCandidateText,
		func(ctx context.Context, c *huesdk.Client, id string) (*huesdk.MotionAreaCandidate, error) {
			return c.GetMotionAreaCandidate(ctx, id)
		}))
}

func motionAreaCandidateRow(m huesdk.MotionAreaCandidate) []string {
	return []string{m.ID, m.Owner.RID}
}

func motionAreaCandidateText(m huesdk.MotionAreaCandidate) string {
	// Capabilities/Characteristics are raw JSON (the official reference
	// never documents their item shape); use --output json to see them.
	return fmt.Sprintf("ID:    %s\nOwner: %s (%s)", m.ID, m.Owner.RID, m.Owner.RType)
}
