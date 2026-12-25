package server

import (
	"strings"
	"testing"
)

func TestGetHome(t *testing.T) {
	cs, _ := setup(t, nil, Options{})
	text, out := mustCall(t, cs, "get_home", nil)

	for _, want := range []string{"2 rooms, 1 zones, 3 lights (1 on)", "Living room: 1 of 2 lights on", "Kitchen: 0 of 1 lights on, 1 unreachable", "Unreachable: Plug"} {
		if !strings.Contains(text, want) {
			t.Errorf("summary missing %q:\n%s", want, text)
		}
	}

	rooms := out["rooms"].([]any)
	if len(rooms) != 2 {
		t.Fatalf("got %d rooms, want 2", len(rooms))
	}
	kitchen := rooms[0].(map[string]any) // sorted by name: Kitchen, Living room
	if kitchen["name"] != "Kitchen" || kitchen["unreachable"] != float64(1) || kitchen["lights_on"] != float64(0) {
		t.Errorf("kitchen = %v, want 1 unreachable and none counted as on", kitchen)
	}

	lights := map[string]map[string]any{}
	for _, l := range out["lights"].([]any) {
		m := l.(map[string]any)
		lights[m["name"].(string)] = m
	}
	lamp := lights["Desk lamp"]
	if lamp["color"] != "#ff0000" || lamp["room"] != "Living room" || lamp["reachable"] != true {
		t.Errorf("desk lamp = %v, want red, in Living room, reachable", lamp)
	}
	ceiling := lights["Ceiling"]
	if ceiling["color_temperature_k"] != float64(2700) || ceiling["on"] != false {
		t.Errorf("ceiling = %v, want off at 2700K", ceiling)
	}
	plug := lights["Plug"]
	if plug["reachable"] != false || plug["brightness"] != nil {
		t.Errorf("plug = %v, want unreachable and not dimmable", plug)
	}
	if caps := plug["capabilities"].([]any); len(caps) != 1 || caps[0] != "on_off" {
		t.Errorf("plug capabilities = %v, want [on_off]", caps)
	}
}

func TestSetLights(t *testing.T) {
	tests := []struct {
		name     string
		args     map[string]any
		wantPath string
		wantBody string
		wantText string
	}{
		{
			name:     "room brightness also turns it on",
			args:     map[string]any{"target": "living room", "brightness": 40},
			wantPath: "/clip/v2/resource/grouped_light/gl-1",
			wantBody: `{"on":{"on":true},"dimming":{"brightness":40}}`,
			wantText: "Living room (room, 2 lights): brightness 40%",
		},
		{
			name:     "light by prefix, color name",
			args:     map[string]any{"target": "desk", "color": "blue"},
			wantPath: "/clip/v2/resource/light/l1",
			wantBody: `{"on":{"on":true},"color":{"xy":{"x":0.1355,"y":0.0399}}}`,
			wantText: "color blue",
		},
		{
			name:     "hex color",
			args:     map[string]any{"target": "l1", "color": "#FF0000"},
			wantPath: "/clip/v2/resource/light/l1",
			wantBody: `{"on":{"on":true},"color":{"xy":{"x":0.7006,"y":0.2993}}}`,
		},
		{
			name:     "named white becomes a color temperature",
			args:     map[string]any{"target": "Ceiling", "color": "warm white"},
			wantPath: "/clip/v2/resource/light/l2",
			wantBody: `{"on":{"on":true},"color_temperature":{"mirek":370}}`,
			wantText: "warm white (2700K)",
		},
		{
			name:     "kelvin",
			args:     map[string]any{"target": "Ceiling", "color_temperature_k": 5000},
			wantPath: "/clip/v2/resource/light/l2",
			wantBody: `{"on":{"on":true},"color_temperature":{"mirek":200}}`,
		},
		{
			name:     "all lights off",
			args:     map[string]any{"target": "all", "on": false},
			wantPath: "/clip/v2/resource/grouped_light/gl-all",
			wantBody: `{"on":{"on":false}}`,
			wantText: "all lights (all, 3 lights): off",
		},
		{
			name:     "off drops the other settings",
			args:     map[string]any{"target": "TV zone", "on": false, "brightness": 30},
			wantPath: "/clip/v2/resource/grouped_light/gl-3",
			wantBody: `{"on":{"on":false}}`,
		},
		{
			name:     "brightness 0 turns off",
			args:     map[string]any{"target": "kitchen", "brightness": 0},
			wantPath: "/clip/v2/resource/grouped_light/gl-2",
			wantBody: `{"on":{"on":false}}`,
		},
		{
			name:     "device name finds its light",
			args:     map[string]any{"target": "plug", "on": true},
			wantPath: "/clip/v2/resource/light/l3",
			wantBody: `{"on":{"on":true}}`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cs, fb := setup(t, nil, Options{})
			text, _ := mustCall(t, cs, "set_lights", tt.args)
			req := onlyMutation(t, fb)
			if req.method != "PUT" || req.path != tt.wantPath {
				t.Errorf("request = %s %s, want PUT %s", req.method, req.path, tt.wantPath)
			}
			jsonEqual(t, req.body, tt.wantBody)
			if tt.wantText != "" && !strings.Contains(text, tt.wantText) {
				t.Errorf("text = %q, want it to contain %q", text, tt.wantText)
			}
		})
	}
}

func TestSetLights_Errors(t *testing.T) {
	tests := []struct {
		name  string
		args  map[string]any
		wants []string
	}{
		{"nothing to change", map[string]any{"target": "kitchen"}, []string{"nothing to change"}},
		{"color and kelvin", map[string]any{"target": "desk", "color": "red", "color_temperature_k": 3000}, []string{"not both"}},
		{"unknown target lists options", map[string]any{"target": "garage", "on": true}, []string{`no light, room or zone named "garage"`, `room "Kitchen"`}},
		{"ambiguous target", map[string]any{"target": "in", "on": true}, []string{"matches more than one", "Living room", "Ceiling", "Use a more specific name or the ID"}},
		{"color on a white light", map[string]any{"target": "Ceiling", "color": "red"}, []string{"doesn't support colors"}},
		{"dimming a plug", map[string]any{"target": "Plug", "brightness": 50}, []string{"isn't dimmable"}},
		{"unknown color", map[string]any{"target": "desk", "color": "octarine"}, []string{"unknown color", "warm white"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cs, fb := setup(t, nil, Options{})
			mustFail(t, cs, "set_lights", tt.args, tt.wants...)
			if m := fb.mutations(); len(m) != 0 {
				t.Errorf("sent %d commands, want none: %+v", len(m), m)
			}
		})
	}
}

func TestSetLights_UnreachableIsAWarning(t *testing.T) {
	cs, _ := setup(t, map[string]string{
		"PUT /clip/v2/resource/light/l3": `RAW 207 {"errors":[{"description":"device (light) l3 has communication issues, command (.on.on) may not have effect"}],"data":[{"rid":"l3","rtype":"light"}]}`,
	}, Options{})
	text, out := mustCall(t, cs, "set_lights", map[string]any{"target": "Plug", "on": true})
	if !strings.Contains(text, "may be unreachable") {
		t.Errorf("text = %q, want an unreachable warning", text)
	}
	if w, _ := out["warning"].(string); w == "" {
		t.Errorf("structured output has no warning: %v", out)
	}
}

func TestSetLights_RealErrorFails(t *testing.T) {
	cs, _ := setup(t, map[string]string{
		"PUT /clip/v2/resource/light/l1": `RAW 207 {"errors":[{"description":"invalid value for color"}],"data":[]}`,
	}, Options{})
	mustFail(t, cs, "set_lights", map[string]any{"target": "desk", "on": true}, "invalid value for color")
}

func TestIdentify(t *testing.T) {
	cs, fb := setup(t, nil, Options{})
	text, _ := mustCall(t, cs, "identify", map[string]any{"target": "desk lamp"})
	req := onlyMutation(t, fb)
	if req.path != "/clip/v2/resource/device/dev-1" {
		t.Errorf("path = %s, want the lamp's device", req.path)
	}
	jsonEqual(t, req.body, `{"identify":{"action":"identify"}}`)
	if !strings.Contains(text, "Desk lamp is blinking") {
		t.Errorf("text = %q", text)
	}
}

func TestIdentify_SkipsTheBridge(t *testing.T) {
	cs, _ := setup(t, nil, Options{})
	mustFail(t, cs, "identify", map[string]any{"target": "Hue Bridge"}, "no light or device")
}
