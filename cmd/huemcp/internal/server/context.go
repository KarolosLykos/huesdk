package server

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// addResources registers read-only context a client can attach to a
// conversation instead of calling a tool.
func (s *Server) addResources(srv *mcp.Server) {
	srv.AddResource(&mcp.Resource{
		URI:         "hue://home",
		Name:        "home",
		Title:       "Home overview",
		Description: "Rooms, zones and lights with their current state (the get_home result).",
		MIMEType:    "application/json",
	}, s.jsonResource(func(ctx context.Context) (any, error) {
		out, _, err := s.homeOverview(ctx)
		return out, err
	}))

	srv.AddResource(&mcp.Resource{
		URI:         "hue://sensors",
		Name:        "sensors",
		Title:       "Sensor readings",
		Description: "Motion, temperature, light level, contacts, buttons and batteries (the get_sensors result).",
		MIMEType:    "application/json",
	}, s.jsonResource(func(ctx context.Context) (any, error) {
		_, out, err := s.getSensors(ctx, nil, struct{}{})
		return out, err
	}))

	srv.AddResource(&mcp.Resource{
		URI:         "hue://automations",
		Name:        "automations",
		Title:       "Smart scenes and automations",
		Description: "Every smart scene and automation, and whether it's on.",
		MIMEType:    "application/json",
	}, s.jsonResource(func(ctx context.Context) (any, error) {
		return s.automations(ctx)
	}))

	srv.AddResourceTemplate(&mcp.ResourceTemplate{
		URITemplate: "hue://resource/{type}",
		Name:        "resources-of-type",
		Title:       "All resources of a type",
		Description: "Every CLIP v2 resource of one type, as raw JSON, e.g. hue://resource/light.",
		MIMEType:    "application/json",
	}, s.rawResource)

	srv.AddResourceTemplate(&mcp.ResourceTemplate{
		URITemplate: "hue://resource/{type}/{id}",
		Name:        "resource",
		Title:       "One resource",
		Description: "One CLIP v2 resource as raw JSON, e.g. hue://resource/light/<id>.",
		MIMEType:    "application/json",
	}, s.rawResource)
}

func (s *Server) jsonResource(get func(context.Context) (any, error)) mcp.ResourceHandler {
	return func(ctx context.Context, req *mcp.ReadResourceRequest) (*mcp.ReadResourceResult, error) {
		v, err := get(ctx)
		if err != nil {
			return nil, err
		}
		return jsonContents(req.Params.URI, v)
	}
}

func (s *Server) rawResource(ctx context.Context, req *mcp.ReadResourceRequest) (*mcp.ReadResourceResult, error) {
	uri := req.Params.URI
	parts := strings.Split(strings.TrimPrefix(uri, "hue://resource/"), "/")
	if !strings.HasPrefix(uri, "hue://resource/") || len(parts) > 2 || parts[0] == "" {
		return nil, mcp.ResourceNotFoundError(uri)
	}
	c, err := s.bridge()
	if err != nil {
		return nil, err
	}
	if err := checkType(parts[0]); err != nil {
		return nil, mcp.ResourceNotFoundError(uri)
	}
	var v any
	if len(parts) == 1 || parts[1] == "" {
		v, err = c.GetRawResources(ctx, parts[0])
	} else {
		v, err = c.GetRawResource(ctx, parts[0], parts[1])
	}
	if err != nil {
		return nil, err
	}
	return jsonContents(uri, v)
}

func jsonContents(uri string, v any) (*mcp.ReadResourceResult, error) {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return nil, err
	}
	return &mcp.ReadResourceResult{Contents: []*mcp.ResourceContents{{URI: uri, MIMEType: "application/json", Text: string(b)}}}, nil
}

// prompt is a canned request a user can pick from their client's prompt
// menu; it expands into instructions for the model.
type prompt struct {
	name, title, description string
	args                     []*mcp.PromptArgument
	text                     func(args map[string]string) string
}

var prompts = []prompt{
	{
		name:        "home_report",
		title:       "Home report",
		description: "A quick report on the home: lights left on, open doors and windows, low batteries, unreachable lights, and what's scheduled.",
		text: func(map[string]string) string {
			return `Give me a short report on my home. Use get_home, get_sensors and list_automations, then tell me:
- which rooms have lights on (and whether any lights are unreachable)
- any open doors or windows, and recent motion
- the temperature where there are sensors
- any batteries that are low or critical
- which smart scenes and automations are on
Keep it brief: a few lines, most important first.`
		},
	},
	{
		name:        "set_mood",
		title:       "Set a mood",
		description: "Light a room (or the whole home) for a mood or activity, like \"cozy movie night\" or \"focused work\".",
		args: []*mcp.PromptArgument{
			{Name: "mood", Description: "the mood or activity, e.g. cozy, party, focus, reading, romantic dinner", Required: true},
			{Name: "room", Description: "the room or zone to light (leave empty for the whole home)"},
		},
		text: func(a map[string]string) string {
			where := "the whole home"
			if r := strings.TrimSpace(a["room"]); r != "" {
				where = r
			}
			return fmt.Sprintf(`Set up the lights in %s for this mood: %q.

First call get_home to see which lights are there and what they support. Then choose brightness and colors that fit the mood: warm, dim light for relaxing; cooler, brighter white for focus; a few complementary colors across different lights for a party. Lights that only do white get a matching color temperature instead of a color. Apply it with set_lights (per light for a mix of colors, or the whole room for one look).

Afterwards, tell me in one or two sentences what you set, and offer to save it as a scene with save_scene.`, where, a["mood"])
		},
	},
	{
		name:        "goodnight",
		title:       "Goodnight",
		description: "Turn the lights off for the night, optionally leaving one room on, and check doors and windows.",
		args: []*mcp.PromptArgument{
			{Name: "keep_on", Description: "a room or light to leave on, dimmed (e.g. a bedroom or hallway)"},
		},
		text: func(a map[string]string) string {
			keep := strings.TrimSpace(a["keep_on"])
			step := "Turn off every light with set_lights target \"all\"."
			if keep != "" {
				step = fmt.Sprintf("Turn off every room and zone except %s with set_lights, then set %s to a warm, dim light (about 20%% brightness, warm white).", keep, keep)
			}
			return `It's bedtime. Call get_home to see what's on. ` + step + `

Then call get_sensors and tell me if any door or window is still open, or a battery is low. Finish with one short line confirming what's on and off.`
		},
	},
	{
		name:        "create_scene",
		title:       "Create a scene",
		description: "Design a new scene from a description and save it for a room or zone.",
		args: []*mcp.PromptArgument{
			{Name: "room", Description: "the room or zone the scene is for", Required: true},
			{Name: "description", Description: "what the scene should look like, e.g. \"sunset: orange and pink, dim\"", Required: true},
			{Name: "name", Description: "the scene's name (at most 32 characters); one is made up from the description if left empty"},
		},
		text: func(a map[string]string) string {
			name := strings.TrimSpace(a["name"])
			naming := "Pick a short, fitting name (at most 32 characters)."
			if name != "" {
				naming = fmt.Sprintf("Name it %q.", name)
			}
			return fmt.Sprintf(`Create a scene for %s that looks like this: %q.

1. Call get_home to see the lights in %s and what each supports.
2. Set each light with set_lights to fit the description (lights that only do white get a color temperature).
3. Save it with save_scene for %s. %s If a scene with that name already exists there, ask me before overwriting it.
4. Tell me the scene's name and what each light is set to.`, a["room"], a["description"], a["room"], a["room"], naming)
		},
	},
	{
		name:        "troubleshoot_light",
		title:       "Troubleshoot a light",
		description: "Figure out why a light isn't responding.",
		args: []*mcp.PromptArgument{
			{Name: "light", Description: "the light that isn't working", Required: true},
		},
		text: func(a map[string]string) string {
			return fmt.Sprintf(`The light %q isn't working. Help me find out why.

1. Call get_home and check that light: is it reachable, on, and at a sensible brightness?
2. If it's unreachable, explain the usual causes: switched off at the wall (most common), out of Zigbee range of the bridge and other mains-powered lights, or a dropped connection, fixed by switching it off at the wall for 10 seconds and back on.
3. If it's reachable, try turning it on at 100%% with set_lights, then blink it with identify so I can see which bulb it is.
4. Tell me what you found and what to try next.`, a["light"])
		},
	},
	{
		name:        "battery_check",
		title:       "Battery check",
		description: "List battery-powered devices (switches, sensors) and which need new batteries.",
		text: func(map[string]string) string {
			return `Call get_sensors and list every battery-powered device with its battery level, lowest first. Point out any that are low or critical (below about 20%), and say which kind of battery each needs if you know the device model. Keep it short.`
		},
	},
}

func (s *Server) addPrompts(srv *mcp.Server) {
	for _, p := range prompts {
		srv.AddPrompt(&mcp.Prompt{
			Name:        p.name,
			Title:       p.title,
			Description: p.description,
			Arguments:   p.args,
		}, func(_ context.Context, req *mcp.GetPromptRequest) (*mcp.GetPromptResult, error) {
			args := req.Params.Arguments
			for _, a := range p.args {
				if a.Required && strings.TrimSpace(args[a.Name]) == "" {
					return nil, fmt.Errorf("prompt %s needs the %q argument", p.name, a.Name)
				}
			}
			return &mcp.GetPromptResult{
				Description: p.description,
				Messages: []*mcp.PromptMessage{{
					Role:    "user",
					Content: &mcp.TextContent{Text: p.text(args)},
				}},
			}, nil
		})
	}
}
