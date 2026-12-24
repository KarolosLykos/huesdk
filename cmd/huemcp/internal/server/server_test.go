package server

import (
	"context"
	"encoding/json"
	"io"
	"maps"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/karoloslykos/huesdk"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// The fake home: a living room (a color lamp and a white-ambiance
// ceiling light), a kitchen (an on/off plug, currently unreachable), a TV
// zone with the lamp, a dimmer switch, and three scenes, two of them
// called Relax.
var homeRoutes = map[string]string{
	"GET /clip/v2/resource/light": `[
		{"id":"l1","owner":{"rid":"dev-1","rtype":"device"},"metadata":{"name":"Desk lamp"},
		 "on":{"on":true},"dimming":{"brightness":80},
		 "color_temperature":{"mirek":null,"mirek_valid":false},
		 "color":{"xy":{"x":0.7006,"y":0.2993}}},
		{"id":"l2","owner":{"rid":"dev-2","rtype":"device"},"metadata":{"name":"Ceiling"},
		 "on":{"on":false},"dimming":{"brightness":50},
		 "color_temperature":{"mirek":370,"mirek_valid":true}},
		{"id":"l3","owner":{"rid":"dev-3","rtype":"device"},"metadata":{"name":"Plug"},
		 "on":{"on":true}}
	]`,
	"GET /clip/v2/resource/room": `[
		{"id":"room-1","metadata":{"name":"Living room"},
		 "children":[{"rid":"dev-1","rtype":"device"},{"rid":"dev-2","rtype":"device"}],
		 "services":[{"rid":"gl-1","rtype":"grouped_light"}]},
		{"id":"room-2","metadata":{"name":"Kitchen"},
		 "children":[{"rid":"dev-3","rtype":"device"}],
		 "services":[{"rid":"gl-2","rtype":"grouped_light"}]}
	]`,
	"GET /clip/v2/resource/zone": `[
		{"id":"zone-1","metadata":{"name":"TV zone"},
		 "children":[{"rid":"l1","rtype":"light"}],
		 "services":[{"rid":"gl-3","rtype":"grouped_light"}]}
	]`,
	"GET /clip/v2/resource/grouped_light": `[{"id":"gl-1"},{"id":"gl-2"},{"id":"gl-3"},{"id":"gl-all"}]`,
	"GET /clip/v2/resource/device": `[
		{"id":"dev-1","metadata":{"name":"Desk lamp"},"product_data":{"product_archetype":"sultan_bulb"}},
		{"id":"dev-2","metadata":{"name":"Ceiling"},"product_data":{"product_archetype":"ceiling_round"}},
		{"id":"dev-3","metadata":{"name":"Plug"},"product_data":{"product_archetype":"plug"}},
		{"id":"dev-sw","metadata":{"name":"Dimmer switch"},"product_data":{"product_archetype":"unknown_archetype"}},
		{"id":"dev-b","metadata":{"name":"Hue Bridge"},"product_data":{"product_archetype":"bridge_v2"}}
	]`,
	"GET /clip/v2/resource/zigbee_connectivity": `[
		{"id":"z1","owner":{"rid":"dev-1","rtype":"device"},"status":"connected"},
		{"id":"z3","owner":{"rid":"dev-3","rtype":"device"},"status":"connectivity_issue"}
	]`,
	"GET /clip/v2/resource/bridge_home": `[{"id":"bh","children":[],"services":[{"rid":"gl-all","rtype":"grouped_light"}]}]`,
	"GET /clip/v2/resource/bridge":      `[{"id":"br","owner":{"rid":"dev-b","rtype":"device"}}]`,
	"GET /clip/v2/resource/scene": `[
		{"id":"sc1","metadata":{"name":"Relax"},"group":{"rid":"room-1","rtype":"room"},
		 "actions":[{"target":{"rid":"l1","rtype":"light"},"action":{"on":{"on":true}}}],"status":{"active":"static"}},
		{"id":"sc2","metadata":{"name":"Relax"},"group":{"rid":"room-2","rtype":"room"},"actions":[],"status":{"active":"inactive"}},
		{"id":"sc3","metadata":{"name":"Bright"},"group":{"rid":"room-1","rtype":"room"},"actions":[]}
	]`,
	"GET /clip/v2/resource/smart_scene": `[
		{"id":"ss1","metadata":{"name":"Weekday mornings"},"group":{"rid":"room-1","rtype":"room"},"week_timeslots":[],"state":"active"}
	]`,
	"GET /clip/v2/resource/behavior_instance": `[
		{"id":"bi1","script_id":"script-sleep","enabled":true,"configuration":{},"metadata":{"name":"Go to sleep"},"status":"running"}
	]`,
	"GET /clip/v2/resource/behavior_script": `[{"id":"script-sleep","metadata":{"name":"Go to sleep"}}]`,
	"GET /clip/v2/resource/button": `[
		{"id":"b1","owner":{"rid":"dev-sw","rtype":"device"},"metadata":{"control_id":1},
		 "button":{"button_report":{"updated":"2026-12-24T10:00:00Z","event":"short_release"}}}
	]`,
	"GET /clip/v2/resource/device_power": `[
		{"id":"p1","owner":{"rid":"dev-sw","rtype":"device"},"power_state":{"battery_state":"low","battery_level":12}}
	]`,
	"GET /clip/v2/resource/temperature": `[
		{"id":"t1","owner":{"rid":"dev-sw","rtype":"device"},"enabled":true,
		 "temperature":{"temperature_report":{"changed":"2026-12-24T10:00:00Z","temperature":21.37}}}
	]`,
	// No motion, light level or contact sensors: those return 404, like a
	// bridge without them.
}

type fakeRequest struct{ method, path, body string }

type fakeBridge struct {
	mu       sync.Mutex
	requests []fakeRequest
}

// mutations returns the requests that weren't GETs.
func (fb *fakeBridge) mutations() []fakeRequest {
	fb.mu.Lock()
	defer fb.mu.Unlock()
	var out []fakeRequest
	for _, r := range fb.requests {
		if r.method != http.MethodGet {
			out = append(out, r)
		}
	}
	return out
}

// newFakeBridge serves routes ("METHOD /path" → the JSON data array; a
// value prefixed "RAW 207 " is a whole body sent as a 207). Unknown GETs
// are 404s; other unknown requests succeed with a resource reference.
func newFakeBridge(t *testing.T, extra map[string]string) (*huesdk.Client, *fakeBridge) {
	t.Helper()
	routes := maps.Clone(homeRoutes)
	maps.Copy(routes, extra)
	fb := &fakeBridge{}
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		fb.mu.Lock()
		fb.requests = append(fb.requests, fakeRequest{r.Method, r.URL.Path, string(body)})
		fb.mu.Unlock()
		data, ok := routes[r.Method+" "+r.URL.Path]
		if raw, isRaw := strings.CutPrefix(data, "RAW 207 "); ok && isRaw {
			w.WriteHeader(http.StatusMultiStatus)
			_, _ = w.Write([]byte(raw))
			return
		}
		if !ok {
			if r.Method == http.MethodGet {
				w.WriteHeader(http.StatusNotFound)
				_, _ = w.Write([]byte(`{"errors":[{"description":"Not Found"}]}`))
				return
			}
			data = `[{"rid":"new-id","rtype":"x"}]`
		}
		_, _ = w.Write([]byte(`{"errors":[],"data":` + data + `}`))
	}))
	t.Cleanup(srv.Close)
	return huesdk.New(strings.TrimPrefix(srv.URL, "https://"), huesdk.WithHTTPClient(srv.Client())), fb
}

// connect starts the server over an in-memory transport and returns a
// connected MCP client session.
func connect(t *testing.T, client *huesdk.Client, connErr error, opts Options) *mcp.ClientSession {
	t.Helper()
	ctx := context.Background()
	srv := New(client, connErr, opts)
	st, ct := mcp.NewInMemoryTransports()
	ss, err := srv.Connect(ctx, st, nil)
	if err != nil {
		t.Fatalf("server connect: %v", err)
	}
	t.Cleanup(func() { _ = ss.Close() })
	cs, err := mcp.NewClient(&mcp.Implementation{Name: "test", Version: "0"}, nil).Connect(ctx, ct, nil)
	if err != nil {
		t.Fatalf("client connect: %v", err)
	}
	t.Cleanup(func() { _ = cs.Close() })
	return cs
}

// setup is a server on the fake home plus its client session.
func setup(t *testing.T, extra map[string]string, opts Options) (*mcp.ClientSession, *fakeBridge) {
	t.Helper()
	client, fb := newFakeBridge(t, extra)
	return connect(t, client, nil, opts), fb
}

// call calls a tool and returns its text and structured output.
func call(t *testing.T, cs *mcp.ClientSession, name string, args map[string]any) (text string, structured map[string]any, isError bool) {
	t.Helper()
	res, err := cs.CallTool(context.Background(), &mcp.CallToolParams{Name: name, Arguments: args})
	if err != nil {
		t.Fatalf("CallTool(%s): protocol error %v", name, err)
	}
	var parts []string
	for _, c := range res.Content {
		if tc, ok := c.(*mcp.TextContent); ok {
			parts = append(parts, tc.Text)
		}
	}
	if res.StructuredContent != nil {
		b, _ := json.Marshal(res.StructuredContent)
		_ = json.Unmarshal(b, &structured)
	}
	return strings.Join(parts, "\n"), structured, res.IsError
}

// mustCall is call, failing the test on a tool error.
func mustCall(t *testing.T, cs *mcp.ClientSession, name string, args map[string]any) (string, map[string]any) {
	t.Helper()
	text, out, isErr := call(t, cs, name, args)
	if isErr {
		t.Fatalf("%s returned a tool error: %s", name, text)
	}
	return text, out
}

// mustFail is call, failing the test unless it's a tool error containing
// every one of wants.
func mustFail(t *testing.T, cs *mcp.ClientSession, name string, args map[string]any, wants ...string) {
	t.Helper()
	text, _, isErr := call(t, cs, name, args)
	if !isErr {
		t.Fatalf("%s succeeded (%q), want an error", name, text)
	}
	for _, w := range wants {
		if !strings.Contains(text, w) {
			t.Errorf("%s error = %q, want it to mention %q", name, text, w)
		}
	}
}

// onlyMutation returns the single non-GET request, failing otherwise.
func onlyMutation(t *testing.T, fb *fakeBridge) fakeRequest {
	t.Helper()
	m := fb.mutations()
	if len(m) != 1 {
		t.Fatalf("got %d mutating requests, want 1: %+v", len(m), m)
	}
	return m[0]
}

// jsonEqual compares two JSON documents ignoring formatting and key order.
func jsonEqual(t *testing.T, got, want string) {
	t.Helper()
	var g, w any
	if err := json.Unmarshal([]byte(got), &g); err != nil {
		t.Fatalf("got invalid JSON %q: %v", got, err)
	}
	if err := json.Unmarshal([]byte(want), &w); err != nil {
		t.Fatalf("want invalid JSON %q: %v", want, err)
	}
	gb, _ := json.Marshal(g)
	wb, _ := json.Marshal(w)
	if string(gb) != string(wb) {
		t.Errorf("body = %s\nwant   %s", gb, wb)
	}
}

func toolNames(t *testing.T, cs *mcp.ClientSession) map[string]*mcp.Tool {
	t.Helper()
	res, err := cs.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatalf("ListTools: %v", err)
	}
	out := map[string]*mcp.Tool{}
	for _, tool := range res.Tools {
		out[tool.Name] = tool
	}
	return out
}

func TestToolSets(t *testing.T) {
	read := []string{"get_home", "list_scenes", "get_sensors", "list_automations", "get_resource"}
	write := []string{"set_lights", "identify", "recall_scene", "save_scene", "set_automation", "update_resource", "create_resource"}

	tests := []struct {
		name    string
		opts    Options
		want    []string
		notWant []string
	}{
		{"default", Options{}, append(append([]string{}, read...), write...), []string{"delete_resource"}},
		{"allow delete", Options{AllowDelete: true}, append(append([]string{"delete_resource"}, read...), write...), nil},
		{"read only", Options{ReadOnly: true, AllowDelete: true}, read, append(append([]string{}, write...), "delete_resource")},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cs, _ := setup(t, nil, tt.opts)
			tools := toolNames(t, cs)
			for _, n := range tt.want {
				if tools[n] == nil {
					t.Errorf("tool %s missing", n)
				}
			}
			for _, n := range tt.notWant {
				if tools[n] != nil {
					t.Errorf("tool %s offered, shouldn't be", n)
				}
			}
			if len(tools) != len(tt.want) {
				t.Errorf("got %d tools, want %d", len(tools), len(tt.want))
			}
		})
	}
}

func TestToolAnnotations(t *testing.T) {
	cs, _ := setup(t, nil, Options{AllowDelete: true})
	tools := toolNames(t, cs)
	for _, n := range []string{"get_home", "list_scenes", "get_sensors", "list_automations", "get_resource"} {
		if a := tools[n].Annotations; a == nil || !a.ReadOnlyHint {
			t.Errorf("%s should be read-only", n)
		}
	}
	for _, n := range []string{"save_scene", "update_resource", "delete_resource"} {
		if a := tools[n].Annotations; a == nil || a.DestructiveHint == nil || !*a.DestructiveHint {
			t.Errorf("%s should be marked destructive", n)
		}
	}
	for _, n := range []string{"set_lights", "recall_scene", "identify"} {
		if a := tools[n].Annotations; a == nil || a.ReadOnlyHint || a.DestructiveHint == nil || *a.DestructiveHint {
			t.Errorf("%s should change things but not be destructive", n)
		}
	}
}

func TestNoConnection(t *testing.T) {
	cs := connect(t, nil, ErrNoConnection, Options{})
	if len(toolNames(t, cs)) == 0 {
		t.Fatal("no tools offered without a connection; they should still be listed")
	}
	mustFail(t, cs, "get_home", nil, "huemcp login")
}

func TestServerInstructions(t *testing.T) {
	cs, _ := setup(t, nil, Options{})
	got := cs.InitializeResult().Instructions
	for _, want := range []string{"get_home", "Deleting is turned off", "never available"} {
		if !strings.Contains(got, want) {
			t.Errorf("instructions don't mention %q:\n%s", want, got)
		}
	}
}
