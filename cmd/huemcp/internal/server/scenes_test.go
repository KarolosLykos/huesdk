package server

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestListScenes(t *testing.T) {
	cs, _ := setup(t, nil, Options{})
	text, out := mustCall(t, cs, "list_scenes", nil)
	scenes := out["scenes"].([]any)
	if len(scenes) != 3 {
		t.Fatalf("got %d scenes, want 3", len(scenes))
	}
	if !strings.Contains(text, "Living room: Bright; Relax (active)") {
		t.Errorf("text = %q", text)
	}

	_, out = mustCall(t, cs, "list_scenes", map[string]any{"group": "kitchen"})
	scenes = out["scenes"].([]any)
	if len(scenes) != 1 || scenes[0].(map[string]any)["id"] != "sc2" {
		t.Errorf("kitchen scenes = %v, want only sc2", scenes)
	}
}

func TestRecallScene(t *testing.T) {
	cs, fb := setup(t, nil, Options{})
	text, _ := mustCall(t, cs, "recall_scene", map[string]any{"scene": "relax", "group": "kitchen", "brightness": 60})
	req := onlyMutation(t, fb)
	if req.path != "/clip/v2/resource/scene/sc2" {
		t.Errorf("path = %s, want the kitchen's Relax", req.path)
	}
	jsonEqual(t, req.body, `{"recall":{"action":"active","dimming":{"brightness":60}}}`)
	if !strings.Contains(text, "Recalled Relax in Kitchen") {
		t.Errorf("text = %q", text)
	}
}

func TestRecallScene_AmbiguousNameAsksForGroup(t *testing.T) {
	cs, fb := setup(t, nil, Options{})
	mustFail(t, cs, "recall_scene", map[string]any{"scene": "Relax"}, "more than one scene", "in Kitchen", "in Living room", "pass group")
	if len(fb.mutations()) != 0 {
		t.Error("sent a command for an ambiguous scene")
	}
}

func TestRecallScene_UniqueNameNeedsNoGroup(t *testing.T) {
	cs, fb := setup(t, nil, Options{})
	mustCall(t, cs, "recall_scene", map[string]any{"scene": "bright"})
	if req := onlyMutation(t, fb); req.path != "/clip/v2/resource/scene/sc3" {
		t.Errorf("path = %s", req.path)
	}
}

func TestSaveScene_New(t *testing.T) {
	cs, fb := setup(t, nil, Options{})
	text, out := mustCall(t, cs, "save_scene", map[string]any{"name": "Movie", "group": "Living room"})
	req := onlyMutation(t, fb)
	if req.method != "POST" || req.path != "/clip/v2/resource/scene" {
		t.Fatalf("request = %s %s, want POST /clip/v2/resource/scene", req.method, req.path)
	}
	// The lamp is on in red at 80%; the ceiling light is off.
	jsonEqual(t, req.body, `{
		"actions":[
			{"target":{"rid":"l1","rtype":"light"},"action":{"on":{"on":true},"dimming":{"brightness":80},"color":{"xy":{"x":0.7006,"y":0.2993}}}},
			{"target":{"rid":"l2","rtype":"light"},"action":{"on":{"on":false}}}
		],
		"metadata":{"name":"Movie"},
		"group":{"rid":"room-1","rtype":"room"}
	}`)
	if out["created"] != true || out["lights"] != float64(2) {
		t.Errorf("output = %v", out)
	}
	if !strings.Contains(text, "Saved Movie in Living room") {
		t.Errorf("text = %q", text)
	}
}

func TestSaveScene_ExistingNeedsOverwrite(t *testing.T) {
	cs, fb := setup(t, nil, Options{})
	mustFail(t, cs, "save_scene", map[string]any{"name": "bright", "group": "Living room"}, "already has a scene", "overwrite")
	if len(fb.mutations()) != 0 {
		t.Fatal("changed a scene without overwrite")
	}

	_, out := mustCall(t, cs, "save_scene", map[string]any{"name": "bright", "group": "Living room", "overwrite": true})
	req := onlyMutation(t, fb)
	if req.method != "PUT" || req.path != "/clip/v2/resource/scene/sc3" {
		t.Errorf("request = %s %s, want PUT on the existing scene", req.method, req.path)
	}
	var body map[string]json.RawMessage
	_ = json.Unmarshal([]byte(req.body), &body)
	if _, ok := body["actions"]; !ok || len(body) != 1 {
		t.Errorf("body = %s, want only the new actions", req.body)
	}
	if out["created"] != false || out["name"] != "Bright" {
		t.Errorf("output = %v", out)
	}
}

func TestSaveScene_Errors(t *testing.T) {
	cs, _ := setup(t, nil, Options{})
	mustFail(t, cs, "save_scene", map[string]any{"name": " ", "group": "Kitchen"}, "needs a name")
	mustFail(t, cs, "save_scene", map[string]any{"name": strings.Repeat("x", 33), "group": "Kitchen"}, "32 characters")
	mustFail(t, cs, "save_scene", map[string]any{"name": "X", "group": "Desk lamp"}, "no room or zone")
}

func TestGetSensors(t *testing.T) {
	cs, _ := setup(t, nil, Options{})
	text, out := mustCall(t, cs, "get_sensors", nil)
	for _, want := range []string{"Dimmer switch: 21.4°C", "Dimmer switch battery: 12% (low)"} {
		if !strings.Contains(text, want) {
			t.Errorf("summary missing %q:\n%s", want, text)
		}
	}
	buttons := out["buttons"].([]any)
	if len(buttons) != 1 || buttons[0].(map[string]any)["event"] != "short_release" {
		t.Errorf("buttons = %v", buttons)
	}
	unavailable := map[string]bool{}
	for _, u := range out["unavailable"].([]any) {
		unavailable[u.(string)] = true
	}
	for _, want := range []string{"motion", "light_level", "contact"} {
		if !unavailable[want] {
			t.Errorf("unavailable = %v, want it to include %s", out["unavailable"], want)
		}
	}
	if m := out["motion"].([]any); len(m) != 0 {
		t.Errorf("motion = %v, want an empty list", m)
	}
}

func TestGetSensors_LightLevelToLux(t *testing.T) {
	cs, _ := setup(t, map[string]string{
		"GET /clip/v2/resource/light_level": `[{"id":"ll","owner":{"rid":"dev-sw","rtype":"device"},"enabled":true,
			"light":{"light_level_report":{"changed":"x","light_level":20001}}}]`,
	}, Options{})
	_, out := mustCall(t, cs, "get_sensors", nil)
	ll := out["light_level"].([]any)[0].(map[string]any)
	if ll["lux"] != float64(100) {
		t.Errorf("lux = %v, want 100 (light_level 20001 = 10^2)", ll["lux"])
	}
}

func TestListAutomations(t *testing.T) {
	cs, _ := setup(t, nil, Options{})
	text, out := mustCall(t, cs, "list_automations", nil)
	list := out["automations"].([]any)
	if len(list) != 2 {
		t.Fatalf("got %d, want 2", len(list))
	}
	for _, want := range []string{"Go to sleep (automation, Go to sleep): on", "Weekday mornings (smart scene, Living room): on"} {
		if !strings.Contains(text, want) {
			t.Errorf("text missing %q:\n%s", want, text)
		}
	}
}

func TestSetAutomation(t *testing.T) {
	t.Run("smart scene", func(t *testing.T) {
		cs, fb := setup(t, nil, Options{})
		mustCall(t, cs, "set_automation", map[string]any{"name": "weekday", "enabled": false})
		req := onlyMutation(t, fb)
		if req.path != "/clip/v2/resource/smart_scene/ss1" {
			t.Errorf("path = %s", req.path)
		}
		jsonEqual(t, req.body, `{"recall":{"action":"deactivate"}}`)
	})
	t.Run("automation off warns about a running fade", func(t *testing.T) {
		cs, fb := setup(t, nil, Options{})
		text, _ := mustCall(t, cs, "set_automation", map[string]any{"name": "go to sleep", "enabled": false})
		req := onlyMutation(t, fb)
		if req.path != "/clip/v2/resource/behavior_instance/bi1" {
			t.Errorf("path = %s", req.path)
		}
		jsonEqual(t, req.body, `{"enabled":false}`)
		if !strings.Contains(text, "finish that transition") {
			t.Errorf("text = %q, want the note about running fades", text)
		}
	})
	t.Run("automation on", func(t *testing.T) {
		cs, fb := setup(t, nil, Options{})
		text, _ := mustCall(t, cs, "set_automation", map[string]any{"name": "Go to sleep", "enabled": true})
		jsonEqual(t, onlyMutation(t, fb).body, `{"enabled":true}`)
		if strings.Contains(text, "transition") {
			t.Errorf("text = %q, the fade note is only for turning off", text)
		}
	})
}
