package cmd

import (
	"context"
	"fmt"

	"github.com/karoloslykos/huesdk"
	"github.com/spf13/cobra"
)

var contactCmd = &cobra.Command{
	Use:   "contact",
	Short: "Manage contact sensors",
}

func init() {
	rootCmd.AddCommand(contactCmd)

	contactCmd.AddCommand(resourceListCmd("list", "List contact sensors", []string{"ID", "ENABLED", "STATE"}, contactRow,
		func(ctx context.Context, c *huesdk.Client) ([]huesdk.Contact, error) { return c.GetContactSensors(ctx) }))

	contactCmd.AddCommand(resourceGetCmd("get", "Get a contact sensor", contactText,
		func(ctx context.Context, c *huesdk.Client, id string) (*huesdk.Contact, error) {
			return c.GetContactSensor(ctx, id)
		}))

	contactCmd.AddCommand(resourceUpdateCmd(UpdateConfig[huesdk.EnabledUpdate]{
		Use:          "update",
		Short:        "Enable/disable a contact sensor",
		ResourceName: "contact sensor",
		Update: func(ctx context.Context, c *huesdk.Client, id string, u huesdk.EnabledUpdate) (huesdk.ResourceRef, error) {
			return c.UpdateContactSensor(ctx, id, u)
		},
		ExtraFlags: enabledFlags,
		ApplyFlags: enabledUpdateApplyFlags,
	}))
}

func contactRow(c huesdk.Contact) []string {
	state := "-"
	if c.ContactReport != nil {
		state = c.ContactReport.State
	}
	return []string{c.ID, fmt.Sprintf("%t", c.Enabled), state}
}

func contactText(c huesdk.Contact) string {
	s := fmt.Sprintf("ID:      %s\nEnabled: %t", c.ID, c.Enabled)
	if c.ContactReport != nil {
		s += fmt.Sprintf("\nState:   %s (changed %s)", c.ContactReport.State, c.ContactReport.Changed)
	}
	return s
}
