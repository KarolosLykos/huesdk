// flags.go holds convenience flags shared by multiple resource command
// files (on/off, name/archetype, device children), each wired up via a
// resource.go factory's ExtraFlags/ApplyFlags hooks.
package cmd

import (
	"github.com/karoloslykos/huesdk"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

// onOffFlags registers --on/--off, shared by every resource whose
// Update type has an *huesdk.OnState field.
func onOffFlags(fs *pflag.FlagSet) {
	fs.Bool("on", false, "turn on")
	fs.Bool("off", false, "turn off")
}

// applyOnOffFlag sets *target from --on/--off if either was given,
// --off taking precedence if both were.
func applyOnOffFlag(cmd *cobra.Command, target **huesdk.OnState) {
	if cmd.Flags().Changed("off") {
		*target = &huesdk.OnState{On: false}
		return
	}
	if cmd.Flags().Changed("on") {
		*target = &huesdk.OnState{On: true}
	}
}

// onOffString renders a bool as "on"/"off" for table output.
func onOffString(on bool) string {
	if on {
		return "on"
	}
	return "off"
}

// nameFlag registers --name, shared by every resource whose
// Create/Update type has a Metadata.Name field.
func nameFlag(fs *pflag.FlagSet) {
	fs.String("name", "", "name")
}

func flagName(cmd *cobra.Command) (string, bool) {
	name, _ := cmd.Flags().GetString("name")
	return name, cmd.Flags().Changed("name")
}

// archetypeFlag registers --archetype, shared by every resource whose
// Create/Update type has a Metadata.Archetype field.
func archetypeFlag(fs *pflag.FlagSet) {
	fs.String("archetype", "", "archetype icon (e.g. living_room, classic_bulb)")
}

func flagArchetype(cmd *cobra.Command) (string, bool) {
	archetype, _ := cmd.Flags().GetString("archetype")
	return archetype, cmd.Flags().Changed("archetype")
}

// applyMetadataFlags merges --name/--archetype into *meta, starting
// from meta's existing value (so a --name-only flag doesn't clobber an
// Archetype that came from --data/--file). It reports whether either
// flag was given.
func applyMetadataFlags(cmd *cobra.Command, meta *huesdk.Metadata) bool {
	name, nameOK := flagName(cmd)
	archetype, archOK := flagArchetype(cmd)
	if !nameOK && !archOK {
		return false
	}
	if nameOK {
		meta.Name = name
	}
	if archOK {
		meta.Archetype = archetype
	}
	return true
}

// enabledFlags registers --enable/--disable, shared by every sensor
// resource whose Update type has an *bool Enabled field.
func enabledFlags(fs *pflag.FlagSet) {
	fs.Bool("enable", false, "enable the sensor")
	fs.Bool("disable", false, "disable the sensor")
}

// applyEnabledFlag returns a non-nil *bool from --enable/--disable if
// either was given (--disable taking precedence if both were), else nil.
func applyEnabledFlag(cmd *cobra.Command) *bool {
	if cmd.Flags().Changed("disable") {
		v := false
		return &v
	}
	if cmd.Flags().Changed("enable") {
		v := true
		return &v
	}
	return nil
}

// enabledUpdateApplyFlags is the ApplyFlags hook for every resource
// whose entire Update type is huesdk.EnabledUpdate (temperature,
// light_level, contact, grouped_motion, grouped_light_level). Pair with
// enabledFlags as ExtraFlags.
func enabledUpdateApplyFlags(cmd *cobra.Command, body *huesdk.EnabledUpdate) {
	body.Enabled = applyEnabledFlag(cmd)
}

// sensitivityFlag registers --sensitivity, shared by motion-reporting
// sensors that support a configurable sensitivity level.
func sensitivityFlag(fs *pflag.FlagSet) {
	fs.Int("sensitivity", -1, "sensitivity level (0 to the sensor's reported sensitivity_max)")
}

func flagSensitivity(cmd *cobra.Command) (int, bool) {
	v, _ := cmd.Flags().GetInt("sensitivity")
	return v, cmd.Flags().Changed("sensitivity")
}

// childrenFlag registers --device, repeatable, shared by every resource
// (room, zone) whose Create/Update type groups device ResourceRefs.
func childrenFlag(fs *pflag.FlagSet) {
	fs.StringSlice("device", nil, "device id to include (repeatable)")
}

func flagChildren(cmd *cobra.Command) []huesdk.ResourceRef {
	ids, _ := cmd.Flags().GetStringSlice("device")
	if len(ids) == 0 {
		return nil
	}
	refs := make([]huesdk.ResourceRef, len(ids))
	for i, id := range ids {
		refs[i] = huesdk.ResourceRef{RID: id, RType: "device"}
	}
	return refs
}
