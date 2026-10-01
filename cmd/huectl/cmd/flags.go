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
