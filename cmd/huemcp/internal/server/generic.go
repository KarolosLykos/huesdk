package server

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"github.com/karoloslykos/huesdk"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// resourceTypes are the CLIP v2 resource types the bridge serves.
var resourceTypes = []string{
	"behavior_instance", "behavior_script", "bell_button", "bridge", "bridge_home", "button",
	"camera_motion", "contact", "convenience_area_motion", "device", "device_power",
	"device_software_update", "entertainment", "entertainment_configuration", "geofence_client",
	"geolocation", "grouped_light", "grouped_light_level", "grouped_motion", "homekit", "light",
	"light_level", "matter", "matter_fabric", "motion", "motion_area_candidate",
	"motion_area_configuration", "power_output_configuration", "relative_rotary", "room", "scene",
	"security_area_motion", "service_group", "smart_scene", "speaker", "switch_input_configuration",
	"tamper", "temperature", "wifi_connectivity", "zgp_connectivity", "zigbee_connectivity",
	"zigbee_device_discovery", "zone",
}

// Operations that can lock the user out of their own home or disrupt every
// device on the bridge are never available, same as in huetui. They're for
// the Hue app or huectl, where a person does them on purpose.
var (
	blockedUpdates = map[string]string{
		"homekit":                 "resetting HomeKit",
		"matter":                  "resetting Matter",
		"zigbee_connectivity":     "changing the Zigbee channel",
		"zigbee_device_discovery": "starting a Zigbee device search",
	}
	blockedDeletes = map[string]string{
		"matter_fabric": "removing a Matter fabric",
		"bridge":        "removing the bridge",
		"bridge_home":   "removing the bridge's home",
	}
)

func checkType(rtype string) error {
	if !slices.Contains(resourceTypes, rtype) {
		return fmt.Errorf("unknown resource type %q; one of: %s", rtype, strings.Join(resourceTypes, ", "))
	}
	return nil
}

func blocked(what string) error {
	return fmt.Errorf("%s isn't available through huemcp, because it can disconnect devices or lock you out; do it in the Hue app or with huectl", what)
}

// GetResourceInput is the get_resource arguments.
type GetResourceInput struct {
	Type string `json:"type" jsonschema:"the CLIP v2 resource type, e.g. light, motion, device_power"`
	ID   string `json:"id,omitempty" jsonschema:"a resource ID; leave out to list every resource of the type"`
}

func (s *Server) getResource(ctx context.Context, _ *mcp.CallToolRequest, in GetResourceInput) (*mcp.CallToolResult, any, error) {
	c, err := s.bridge()
	if err != nil {
		return nil, nil, err
	}
	if err := checkType(in.Type); err != nil {
		return nil, nil, err
	}
	var data any
	if in.ID == "" {
		list, err := c.GetRawResources(ctx, in.Type)
		if err != nil {
			return nil, nil, err
		}
		data = list
	} else {
		one, err := c.GetRawResource(ctx, in.Type, in.ID)
		if err != nil {
			return nil, nil, err
		}
		data = one
	}
	b, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return nil, nil, err
	}
	return text("%s", b), nil, nil
}

// UpdateResourceInput is the update_resource arguments.
type UpdateResourceInput struct {
	Type string         `json:"type" jsonschema:"the CLIP v2 resource type"`
	ID   string         `json:"id" jsonschema:"the resource ID"`
	Body map[string]any `json:"body" jsonschema:"the fields to change, as the CLIP v2 API's PUT body for this type; only the fields given are changed"`
}

// MutationOutput is the result of a generic create, update or delete.
type MutationOutput struct {
	Type    string `json:"type"`
	ID      string `json:"id"`
	Warning string `json:"warning,omitempty"`
}

func (s *Server) updateResource(ctx context.Context, _ *mcp.CallToolRequest, in UpdateResourceInput) (*mcp.CallToolResult, *MutationOutput, error) {
	c, err := s.bridge()
	if err != nil {
		return nil, nil, err
	}
	if err := checkType(in.Type); err != nil {
		return nil, nil, err
	}
	if what, ok := blockedUpdates[in.Type]; ok {
		return nil, nil, blocked(what)
	}
	if len(in.Body) == 0 {
		return nil, nil, fmt.Errorf("body is empty: give the fields to change")
	}
	if err := s.limitFor(ctx, in.Type); err != nil {
		return nil, nil, err
	}
	ref, err := c.UpdateRawResource(ctx, in.Type, in.ID, in.Body)
	warning, err := sent(err)
	if err != nil {
		return nil, nil, err
	}
	out := &MutationOutput{Type: in.Type, ID: orID(ref.RID, in.ID), Warning: warning}
	msg := fmt.Sprintf("Updated %s %s.", in.Type, out.ID)
	if warning != "" {
		msg += " Warning: " + warning + "."
	}
	return text("%s", msg), out, nil
}

// CreateResourceInput is the create_resource arguments.
type CreateResourceInput struct {
	Type string         `json:"type" jsonschema:"the CLIP v2 resource type, e.g. room, zone, geofence_client"`
	Body map[string]any `json:"body" jsonschema:"the CLIP v2 API's POST body for this type"`
}

func (s *Server) createResource(ctx context.Context, _ *mcp.CallToolRequest, in CreateResourceInput) (*mcp.CallToolResult, *MutationOutput, error) {
	c, err := s.bridge()
	if err != nil {
		return nil, nil, err
	}
	if err := checkType(in.Type); err != nil {
		return nil, nil, err
	}
	if len(in.Body) == 0 {
		return nil, nil, fmt.Errorf("body is empty")
	}
	ref, err := c.CreateRawResource(ctx, in.Type, in.Body)
	if err != nil {
		return nil, nil, err
	}
	return text("Created %s %s.", in.Type, ref.RID), &MutationOutput{Type: in.Type, ID: ref.RID}, nil
}

// DeleteResourceInput is the delete_resource arguments.
type DeleteResourceInput struct {
	Type string `json:"type" jsonschema:"the CLIP v2 resource type"`
	ID   string `json:"id" jsonschema:"the resource ID"`
}

func (s *Server) deleteResource(ctx context.Context, _ *mcp.CallToolRequest, in DeleteResourceInput) (*mcp.CallToolResult, *MutationOutput, error) {
	c, err := s.bridge()
	if err != nil {
		return nil, nil, err
	}
	if err := checkType(in.Type); err != nil {
		return nil, nil, err
	}
	if what, ok := blockedDeletes[in.Type]; ok {
		return nil, nil, blocked(what)
	}
	if in.Type == "device" {
		if err := s.checkNotBridgeDevice(ctx, c, in.ID); err != nil {
			return nil, nil, err
		}
	}
	if _, err := c.DeleteRawResource(ctx, in.Type, in.ID); err != nil {
		return nil, nil, err
	}
	return text("Deleted %s %s.", in.Type, in.ID), &MutationOutput{Type: in.Type, ID: in.ID}, nil
}

// checkNotBridgeDevice refuses to delete the bridge's own device.
func (s *Server) checkNotBridgeDevice(ctx context.Context, c *huesdk.Client, id string) error {
	bridges, err := c.GetBridges(ctx)
	if err != nil {
		return err
	}
	for _, b := range bridges {
		if b.Owner.RID == id {
			return blocked("removing the bridge")
		}
	}
	return nil
}

// limitFor applies the bridge's rate limits to generic updates of lights
// and groups.
func (s *Server) limitFor(ctx context.Context, rtype string) error {
	switch rtype {
	case "light":
		return s.lightLimit.wait(ctx)
	case "grouped_light", "scene", "smart_scene":
		return s.groupLimit.wait(ctx)
	}
	return nil
}

func orID(a, b string) string {
	if a != "" {
		return a
	}
	return b
}
