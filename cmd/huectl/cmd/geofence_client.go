package cmd

import (
	"context"
	"fmt"

	"github.com/karoloslykos/huesdk"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

var geofenceClientCmd = &cobra.Command{
	Use:   "geofence-client",
	Short: "Manage geofencing presence clients",
}

func init() {
	rootCmd.AddCommand(geofenceClientCmd)

	geofenceClientCmd.AddCommand(resourceListCmd("list", "List geofence clients", []string{"ID", "NAME"}, geofenceClientRow,
		func(ctx context.Context, c *huesdk.Client) ([]huesdk.GeofenceClient, error) {
			return c.GetGeofenceClients(ctx)
		}))

	geofenceClientCmd.AddCommand(resourceGetCmd("get", "Get a geofence client", geofenceClientText,
		func(ctx context.Context, c *huesdk.Client, id string) (*huesdk.GeofenceClient, error) {
			return c.GetGeofenceClient(ctx, id)
		}))

	geofenceClientCmd.AddCommand(resourceCreateCmd(CreateConfig[huesdk.GeofenceClientCreate]{
		Use:          "create",
		Short:        "Register a geofence client",
		ResourceName: "geofence client",
		Create: func(ctx context.Context, c *huesdk.Client, body huesdk.GeofenceClientCreate) (huesdk.ResourceRef, error) {
			return c.CreateGeofenceClient(ctx, body)
		},
		ExtraFlags: func(fs *pflag.FlagSet) {
			nameFlag(fs)
			fs.Bool("at-home", false, "mark the client as currently within the geofence")
		},
		ApplyFlags: func(cmd *cobra.Command, body *huesdk.GeofenceClientCreate) {
			if name, ok := flagName(cmd); ok {
				body.Name = name
			}
			if v, _ := cmd.Flags().GetBool("at-home"); cmd.Flags().Changed("at-home") {
				body.IsAtHome = &v
			}
		},
	}))

	geofenceClientCmd.AddCommand(resourceUpdateCmd(UpdateConfig[huesdk.GeofenceClientUpdate]{
		Use:          "update",
		Short:        "Update a geofence client",
		ResourceName: "geofence client",
		Update: func(ctx context.Context, c *huesdk.Client, id string, u huesdk.GeofenceClientUpdate) (huesdk.ResourceRef, error) {
			return c.UpdateGeofenceClient(ctx, id, u)
		},
		ExtraFlags: func(fs *pflag.FlagSet) {
			nameFlag(fs)
			fs.Bool("at-home", false, "mark the client as currently within the geofence")
			fs.Bool("away", false, "mark the client as currently outside the geofence")
		},
		ApplyFlags: func(cmd *cobra.Command, body *huesdk.GeofenceClientUpdate) {
			if name, ok := flagName(cmd); ok {
				body.Name = &name
			}
			if cmd.Flags().Changed("away") {
				v := false
				body.IsAtHome = &v
			} else if cmd.Flags().Changed("at-home") {
				v := true
				body.IsAtHome = &v
			}
		},
	}))

	geofenceClientCmd.AddCommand(resourceDeleteCmd("delete", "Delete a geofence client", "geofence client",
		func(ctx context.Context, c *huesdk.Client, id string) (huesdk.ResourceRef, error) {
			return c.DeleteGeofenceClient(ctx, id)
		}))
}

func geofenceClientRow(g huesdk.GeofenceClient) []string {
	return []string{g.ID, g.Name}
}

func geofenceClientText(g huesdk.GeofenceClient) string {
	return fmt.Sprintf("ID:   %s\nName: %s", g.ID, g.Name)
}
