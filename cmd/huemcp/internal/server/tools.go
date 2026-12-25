package server

import (
	"fmt"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func readOnly(title string) *mcp.ToolAnnotations {
	return &mcp.ToolAnnotations{Title: title, ReadOnlyHint: true, OpenWorldHint: ptr(false)}
}

func changes(title string, idempotent, destructive bool) *mcp.ToolAnnotations {
	return &mcp.ToolAnnotations{Title: title, IdempotentHint: idempotent, DestructiveHint: ptr(destructive), OpenWorldHint: ptr(false)}
}

func (s *Server) addReadTools(srv *mcp.Server) {
	mcp.AddTool(srv, &mcp.Tool{
		Name:        "get_home",
		Description: "Overview of the home: every room and zone with its lights, and every light's state (on/off, brightness, color, whether it's reachable). Call this first to learn the names to use with the other tools.",
		Annotations: readOnly("Get home overview"),
	}, s.getHome)

	mcp.AddTool(srv, &mcp.Tool{
		Name:        "list_scenes",
		Description: "List the saved scenes, optionally for one room or zone, and which one is active.",
		Annotations: readOnly("List scenes"),
	}, s.listScenes)

	mcp.AddTool(srv, &mcp.Tool{
		Name:        "get_sensors",
		Description: "Read every sensor: motion, temperature (°C), light level (lux), door/window contacts, the last button press on each switch, and battery levels.",
		Annotations: readOnly("Read sensors"),
	}, s.getSensors)

	mcp.AddTool(srv, &mcp.Tool{
		Name:        "list_automations",
		Description: "List smart scenes (weekly schedules that switch scenes at set times) and automations (bridge routines like wake up, go to sleep and timers), and whether each is on.",
		Annotations: readOnly("List automations"),
	}, s.listAutomations)

	mcp.AddTool(srv, &mcp.Tool{
		Name: "get_resource",
		Description: "Low-level: get any Hue CLIP v2 resource as raw JSON, by type (and optionally ID). Use it for things the other tools don't cover. Types: " +
			strings.Join(resourceTypes, ", ") + ".",
		Annotations: readOnly("Get raw resource"),
	}, s.getResource)
}

func (s *Server) addWriteTools(srv *mcp.Server) {
	mcp.AddTool(srv, &mcp.Tool{
		Name: "set_lights",
		Description: "Change a light, a room, a zone, or every light (target \"all\"): on/off, brightness, color or white color temperature. A room or zone changes all its lights in one command. " +
			fmt.Sprintf("Color names: %s; or #rrggbb.", colorNames()),
		Annotations: changes("Set lights", true, false),
	}, s.setLights)

	mcp.AddTool(srv, &mcp.Tool{
		Name:        "identify",
		Description: "Blink a light or device so the user can find it.",
		Annotations: changes("Identify (blink)", true, false),
	}, s.identify)

	mcp.AddTool(srv, &mcp.Tool{
		Name:        "recall_scene",
		Description: "Activate a saved scene, optionally at a given brightness.",
		Annotations: changes("Recall scene", true, false),
	}, s.recallScene)

	mcp.AddTool(srv, &mcp.Tool{
		Name:        "save_scene",
		Description: "Save the current state of a room's or zone's lights as a scene, like the Hue app's \"save current state\". To make a new mood, set the lights first with set_lights, then save. With overwrite, replaces an existing scene of the same name.",
		Annotations: changes("Save scene", false, true),
	}, s.saveScene)

	mcp.AddTool(srv, &mcp.Tool{
		Name:        "set_automation",
		Description: "Turn a smart scene or an automation on or off.",
		Annotations: changes("Turn automation on/off", true, false),
	}, s.setAutomation)

	mcp.AddTool(srv, &mcp.Tool{
		Name:        "update_resource",
		Description: "Low-level: change any Hue CLIP v2 resource by sending its API's PUT body (for example a motion sensor's sensitivity, or a device's name). Use get_resource first to see its current fields. Resetting HomeKit or Matter, changing the Zigbee channel and Zigbee device search are blocked.",
		Annotations: changes("Update raw resource", true, true),
	}, s.updateResource)

	mcp.AddTool(srv, &mcp.Tool{
		Name:        "create_resource",
		Description: "Low-level: create a Hue CLIP v2 resource (room, zone, geofence_client, entertainment_configuration, ...) from its API's POST body. For scenes, prefer save_scene.",
		Annotations: changes("Create raw resource", false, false),
	}, s.createResource)

	if s.opts.AllowDelete {
		mcp.AddTool(srv, &mcp.Tool{
			Name:        "delete_resource",
			Description: "Delete a Hue CLIP v2 resource (a scene, room, zone, automation, ...). This can't be undone; confirm with the user first. Removing the bridge or a Matter fabric is blocked.",
			Annotations: changes("Delete resource", true, true),
		}, s.deleteResource)
	}
}
