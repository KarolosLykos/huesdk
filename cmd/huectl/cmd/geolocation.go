package cmd

import (
	"context"
	"fmt"

	"github.com/karoloslykos/huesdk"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

var geolocationCmd = &cobra.Command{
	Use:   "geolocation",
	Short: "Manage the bridge's location (used for sunset-based automations)",
}

func init() {
	rootCmd.AddCommand(geolocationCmd)

	geolocationCmd.AddCommand(resourceListCmd("list", "List geolocation resources", []string{"ID", "CONFIGURED"}, geolocationRow,
		func(ctx context.Context, c *huesdk.Client) ([]huesdk.Geolocation, error) {
			return c.GetGeolocations(ctx)
		}))

	geolocationCmd.AddCommand(resourceGetCmd("get", "Get the geolocation resource", geolocationText,
		func(ctx context.Context, c *huesdk.Client, id string) (*huesdk.Geolocation, error) {
			return c.GetGeolocation(ctx, id)
		}))

	geolocationCmd.AddCommand(resourceUpdateCmd(UpdateConfig[huesdk.GeolocationUpdate]{
		Use:          "update",
		Short:        "Set the bridge's latitude/longitude",
		ResourceName: "geolocation",
		Update: func(ctx context.Context, c *huesdk.Client, id string, u huesdk.GeolocationUpdate) (huesdk.ResourceRef, error) {
			return c.UpdateGeolocation(ctx, id, u)
		},
		ExtraFlags: func(fs *pflag.FlagSet) {
			fs.Float64("latitude", 0, "latitude")
			fs.Float64("longitude", 0, "longitude")
		},
		ApplyFlags: func(cmd *cobra.Command, body *huesdk.GeolocationUpdate) {
			if v, _ := cmd.Flags().GetFloat64("latitude"); cmd.Flags().Changed("latitude") {
				body.Latitude = v
			}
			if v, _ := cmd.Flags().GetFloat64("longitude"); cmd.Flags().Changed("longitude") {
				body.Longitude = v
			}
		},
	}))
}

func geolocationRow(g huesdk.Geolocation) []string {
	return []string{g.ID, fmt.Sprintf("%t", g.IsConfigured)}
}

func geolocationText(g huesdk.Geolocation) string {
	s := fmt.Sprintf("ID:          %s\nConfigured:  %t", g.ID, g.IsConfigured)
	if g.SunToday != nil {
		s += fmt.Sprintf("\nSunset today: %s (%s)", g.SunToday.SunsetTime, g.SunToday.DayType)
	}
	return s
}
