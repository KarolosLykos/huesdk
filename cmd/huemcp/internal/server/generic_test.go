package server

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func TestGetResource(t *testing.T) {
	cs, _ := setup(t, map[string]string{
		"GET /clip/v2/resource/bridge/br": `[{"id":"br","owner":{"rid":"dev-b","rtype":"device"}}]`,
	}, Options{})
	text, _ := mustCall(t, cs, "get_resource", map[string]any{"type": "device_power"})
	var list []map[string]any
	if err := json.Unmarshal([]byte(text), &list); err != nil || len(list) != 1 || list[0]["id"] != "p1" {
		t.Errorf("text = %s, want the raw device_power list", text)
	}

	text, _ = mustCall(t, cs, "get_resource", map[string]any{"type": "bridge", "id": "br"})
	if !strings.Contains(text, `"id": "br"`) {
		t.Errorf("text = %s, want the bridge resource", text)
	}

	mustFail(t, cs, "get_resource", map[string]any{"type": "lights"}, "unknown resource type", "light")
}

func TestUpdateResource(t *testing.T) {
	cs, fb := setup(t, nil, Options{})
	mustCall(t, cs, "update_resource", map[string]any{
		"type": "motion", "id": "m1",
		"body": map[string]any{"enabled": false, "sensitivity": map[string]any{"sensitivity": 2}},
	})
	req := onlyMutation(t, fb)
	if req.method != "PUT" || req.path != "/clip/v2/resource/motion/m1" {
		t.Errorf("request = %s %s", req.method, req.path)
	}
	jsonEqual(t, req.body, `{"enabled":false,"sensitivity":{"sensitivity":2}}`)
}

func TestUpdateResource_Blocked(t *testing.T) {
	for _, rtype := range []string{"homekit", "matter", "zigbee_connectivity", "zigbee_device_discovery"} {
		t.Run(rtype, func(t *testing.T) {
			cs, fb := setup(t, nil, Options{})
			mustFail(t, cs, "update_resource", map[string]any{"type": rtype, "id": "x", "body": map[string]any{"action": "homekit_reset"}}, "isn't available through huemcp")
			if len(fb.mutations()) != 0 {
				t.Errorf("sent a request for a blocked %s update", rtype)
			}
		})
	}
}

func TestUpdateResource_EmptyBody(t *testing.T) {
	cs, _ := setup(t, nil, Options{})
	mustFail(t, cs, "update_resource", map[string]any{"type": "light", "id": "l1", "body": map[string]any{}}, "body is empty")
}

func TestCreateResource(t *testing.T) {
	cs, fb := setup(t, nil, Options{})
	_, out := mustCall(t, cs, "create_resource", map[string]any{"type": "geofence_client", "body": map[string]any{"name": "Phone"}})
	req := onlyMutation(t, fb)
	if req.method != "POST" || req.path != "/clip/v2/resource/geofence_client" {
		t.Errorf("request = %s %s", req.method, req.path)
	}
	if out["id"] != "new-id" {
		t.Errorf("output = %v", out)
	}
}

func TestDeleteResource(t *testing.T) {
	cs, fb := setup(t, nil, Options{AllowDelete: true})
	mustCall(t, cs, "delete_resource", map[string]any{"type": "scene", "id": "sc3"})
	if req := onlyMutation(t, fb); req.method != "DELETE" || req.path != "/clip/v2/resource/scene/sc3" {
		t.Errorf("request = %s %s", req.method, req.path)
	}
}

func TestDeleteResource_Blocked(t *testing.T) {
	cases := []map[string]any{
		{"type": "matter_fabric", "id": "f1"},
		{"type": "bridge", "id": "br"},
		{"type": "device", "id": "dev-b"}, // the bridge's own device
	}
	for _, args := range cases {
		cs, fb := setup(t, nil, Options{AllowDelete: true})
		mustFail(t, cs, "delete_resource", args, "isn't available through huemcp")
		if len(fb.mutations()) != 0 {
			t.Errorf("sent a delete for %v", args)
		}
	}
	// A normal device is fine.
	cs, fb := setup(t, nil, Options{AllowDelete: true})
	mustCall(t, cs, "delete_resource", map[string]any{"type": "device", "id": "dev-3"})
	if req := onlyMutation(t, fb); req.path != "/clip/v2/resource/device/dev-3" {
		t.Errorf("path = %s", req.path)
	}
}

func TestResources(t *testing.T) {
	cs, _ := setup(t, map[string]string{
		"GET /clip/v2/resource/light/l2": `[{"id":"l2","metadata":{"name":"Ceiling"},"on":{"on":false}}]`,
	}, Options{})
	ctx := context.Background()

	list, err := cs.ListResources(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	uris := map[string]bool{}
	for _, r := range list.Resources {
		uris[r.URI] = true
	}
	for _, want := range []string{"hue://home", "hue://sensors", "hue://automations"} {
		if !uris[want] {
			t.Errorf("resource %s not listed", want)
		}
	}

	read := func(uri string) string {
		t.Helper()
		res, err := cs.ReadResource(ctx, &mcp.ReadResourceParams{URI: uri})
		if err != nil {
			t.Fatalf("ReadResource(%s): %v", uri, err)
		}
		if len(res.Contents) != 1 || res.Contents[0].MIMEType != "application/json" {
			t.Fatalf("ReadResource(%s) = %+v", uri, res.Contents)
		}
		return res.Contents[0].Text
	}

	var home HomeOutput
	if err := json.Unmarshal([]byte(read("hue://home")), &home); err != nil || len(home.Lights) != 3 {
		t.Errorf("hue://home = %+v (%v), want 3 lights", home, err)
	}
	if got := read("hue://resource/light/l2"); !strings.Contains(got, `"Ceiling"`) {
		t.Errorf("hue://resource/light/l2 = %s", got)
	}
	var lights []any
	if err := json.Unmarshal([]byte(read("hue://resource/light")), &lights); err != nil || len(lights) != 3 {
		t.Errorf("hue://resource/light = %d lights (%v), want 3", len(lights), err)
	}
	if _, err := cs.ReadResource(ctx, &mcp.ReadResourceParams{URI: "hue://resource/nonsense"}); err == nil {
		t.Error("reading an unknown resource type succeeded")
	}
}

func TestPrompts(t *testing.T) {
	cs, _ := setup(t, nil, Options{})
	ctx := context.Background()
	list, err := cs.ListPrompts(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(list.Prompts) != len(prompts) {
		t.Errorf("listed %d prompts, want %d", len(list.Prompts), len(prompts))
	}

	res, err := cs.GetPrompt(ctx, &mcp.GetPromptParams{Name: "set_mood", Arguments: map[string]string{"mood": "cozy movie night", "room": "Living room"}})
	if err != nil {
		t.Fatal(err)
	}
	msg := res.Messages[0].Content.(*mcp.TextContent).Text
	for _, want := range []string{"Living room", `"cozy movie night"`, "set_lights", "save_scene"} {
		if !strings.Contains(msg, want) {
			t.Errorf("set_mood prompt missing %q:\n%s", want, msg)
		}
	}

	res, err = cs.GetPrompt(ctx, &mcp.GetPromptParams{Name: "goodnight", Arguments: map[string]string{}})
	if err != nil {
		t.Fatal(err)
	}
	if msg := res.Messages[0].Content.(*mcp.TextContent).Text; !strings.Contains(msg, `target "all"`) {
		t.Errorf("goodnight without keep_on should turn everything off:\n%s", msg)
	}

	if _, err := cs.GetPrompt(ctx, &mcp.GetPromptParams{Name: "create_scene", Arguments: map[string]string{"room": "Kitchen"}}); err == nil {
		t.Error("create_scene without its required description succeeded")
	}

	// Every prompt renders with just its required arguments.
	for _, p := range prompts {
		args := map[string]string{}
		for _, a := range p.args {
			if a.Required {
				args[a.Name] = "x"
			}
		}
		if _, err := cs.GetPrompt(ctx, &mcp.GetPromptParams{Name: p.name, Arguments: args}); err != nil {
			t.Errorf("prompt %s: %v", p.name, err)
		}
	}
}
