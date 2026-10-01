package cmd

import (
	"context"
	"fmt"

	"github.com/karoloslykos/huesdk"
	"github.com/spf13/cobra"
)

var serviceGroupCmd = &cobra.Command{
	Use:   "service-group",
	Short: "Manage service groups (aggregates same-type services, e.g. several motion sensors into a grouped-motion report)",
}

func init() {
	rootCmd.AddCommand(serviceGroupCmd)

	serviceGroupCmd.AddCommand(resourceListCmd("list", "List service groups", []string{"ID", "NAME", "CHILDREN"}, serviceGroupRow,
		func(ctx context.Context, c *huesdk.Client) ([]huesdk.ServiceGroup, error) {
			return c.GetServiceGroups(ctx)
		}))

	serviceGroupCmd.AddCommand(resourceGetCmd("get", "Get a service group", serviceGroupText,
		func(ctx context.Context, c *huesdk.Client, id string) (*huesdk.ServiceGroup, error) {
			return c.GetServiceGroup(ctx, id)
		}))

	createCmd := resourceCreateCmd(CreateConfig[huesdk.ServiceGroupCreate]{
		Use:          "create",
		Short:        "Create a service group",
		ResourceName: "service group",
		Create: func(ctx context.Context, c *huesdk.Client, body huesdk.ServiceGroupCreate) (huesdk.ResourceRef, error) {
			return c.CreateServiceGroup(ctx, body)
		},
		ExtraFlags: nameFlag,
		ApplyFlags: func(cmd *cobra.Command, body *huesdk.ServiceGroupCreate) {
			if name, ok := flagName(cmd); ok {
				body.Metadata.Name = name
			}
		},
	})
	createCmd.Long = `Create a service group.

Children can be several different sensor service types (e.g. motion,
light_level), so --data/--file is the only way to specify them, each
with its own rtype:

  huectl service-group create --name "Hallway Sensors" --data '{
    "children": [
      {"rid": "<motion-sensor-id>", "rtype": "motion"},
      {"rid": "<other-motion-sensor-id>", "rtype": "motion"}
    ]
  }'`
	serviceGroupCmd.AddCommand(createCmd)

	serviceGroupCmd.AddCommand(resourceUpdateCmd(UpdateConfig[huesdk.ServiceGroupUpdate]{
		Use:          "update",
		Short:        "Update a service group",
		ResourceName: "service group",
		Update: func(ctx context.Context, c *huesdk.Client, id string, u huesdk.ServiceGroupUpdate) (huesdk.ResourceRef, error) {
			return c.UpdateServiceGroup(ctx, id, u)
		},
		ExtraFlags: nameFlag,
		ApplyFlags: func(cmd *cobra.Command, body *huesdk.ServiceGroupUpdate) {
			if name, ok := flagName(cmd); ok {
				body.Metadata = &huesdk.ServiceGroupMetadata{Name: name}
			}
		},
	}))

	serviceGroupCmd.AddCommand(resourceDeleteCmd("delete", "Delete a service group", "service group",
		func(ctx context.Context, c *huesdk.Client, id string) (huesdk.ResourceRef, error) {
			return c.DeleteServiceGroup(ctx, id)
		}))
}

func serviceGroupRow(s huesdk.ServiceGroup) []string {
	return []string{s.ID, s.Metadata.Name, fmt.Sprintf("%d", len(s.Children))}
}

func serviceGroupText(s huesdk.ServiceGroup) string {
	str := fmt.Sprintf("ID:       %s\nName:     %s\nChildren: %d", s.ID, s.Metadata.Name, len(s.Children))
	for _, child := range s.Children {
		str += fmt.Sprintf("\n  - %s (%s)", child.RID, child.RType)
	}
	str += fmt.Sprintf("\nServices: %d", len(s.Services))
	for _, svc := range s.Services {
		str += fmt.Sprintf("\n  - %s (%s)", svc.RID, svc.RType)
	}
	return str
}
