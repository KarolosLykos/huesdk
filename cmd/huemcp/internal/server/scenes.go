package server

import (
	"context"
	"fmt"
	"sort"
	"strings"

	"github.com/karoloslykos/huesdk"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// SceneInfo is one scene.
type SceneInfo struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Group  string `json:"group" jsonschema:"the room or zone the scene belongs to"`
	Active bool   `json:"active" jsonschema:"whether the scene is the one currently showing"`
	Lights int    `json:"lights" jsonschema:"how many lights the scene sets"`
}

// ListScenesInput is the list_scenes arguments.
type ListScenesInput struct {
	Group string `json:"group,omitempty" jsonschema:"only scenes for this room or zone (name or ID)"`
}

// ListScenesOutput is the list_scenes result.
type ListScenesOutput struct {
	Scenes []SceneInfo `json:"scenes"`
}

func (s *Server) listScenes(ctx context.Context, _ *mcp.CallToolRequest, in ListScenesInput) (*mcp.CallToolResult, *ListScenesOutput, error) {
	c, err := s.bridge()
	if err != nil {
		return nil, nil, err
	}
	h, err := fetchHome(ctx, c)
	if err != nil {
		return nil, nil, err
	}
	scenes, err := c.GetScenes(ctx)
	if err != nil {
		return nil, nil, fmt.Errorf("get scenes: %w", err)
	}
	groupID := ""
	if in.Group != "" {
		if _, groupID, _, _, err = h.resolveGroup(in.Group); err != nil {
			return nil, nil, err
		}
	}
	out := &ListScenesOutput{Scenes: []SceneInfo{}}
	for _, sc := range scenes {
		if groupID != "" && sc.Group.RID != groupID {
			continue
		}
		out.Scenes = append(out.Scenes, sceneInfo(sc, h))
	}
	sort.Slice(out.Scenes, func(i, j int) bool {
		if out.Scenes[i].Group != out.Scenes[j].Group {
			return out.Scenes[i].Group < out.Scenes[j].Group
		}
		return out.Scenes[i].Name < out.Scenes[j].Name
	})

	var b strings.Builder
	fmt.Fprintf(&b, "%d scene%s.", len(out.Scenes), plural(len(out.Scenes)))
	last := "\x00"
	for _, sc := range out.Scenes {
		if sc.Group != last {
			fmt.Fprintf(&b, "\n%s:", orNone(sc.Group))
			last = sc.Group
		}
		active := ""
		if sc.Active {
			active = " (active)"
		}
		fmt.Fprintf(&b, " %s%s;", sc.Name, active)
	}
	return text("%s", strings.TrimSuffix(b.String(), ";")), out, nil
}

func sceneInfo(sc huesdk.Scene, h *home) SceneInfo {
	return SceneInfo{
		ID:     sc.ID,
		Name:   sc.Metadata.Name,
		Group:  h.groupName(sc.Group),
		Active: sc.Status != nil && sc.Status.Active != "" && sc.Status.Active != "inactive",
		Lights: len(sc.Actions),
	}
}

func orNone(s string) string {
	if s == "" {
		return "(no room)"
	}
	return s
}

// findScene resolves a scene by name (or ID), optionally within one room
// or zone.
func findScene(h *home, scenes []huesdk.Scene, name, group string) (*huesdk.Scene, error) {
	groupID := ""
	if group != "" {
		var err error
		if _, groupID, _, _, err = h.resolveGroup(group); err != nil {
			return nil, err
		}
	}
	var cands []candidate
	for _, sc := range scenes {
		if groupID != "" && sc.Group.RID != groupID {
			continue
		}
		detail := ""
		if g := h.groupName(sc.Group); g != "" {
			detail = "in " + g
		}
		cands = append(cands, candidate{id: sc.ID, name: sc.Metadata.Name, kind: "scene", detail: detail})
	}
	m, err := match(name, cands, "scene")
	if err != nil {
		if group == "" {
			return nil, fmt.Errorf("%w (pass group to pick a room or zone)", err)
		}
		return nil, err
	}
	for i := range scenes {
		if scenes[i].ID == m.id {
			return &scenes[i], nil
		}
	}
	return nil, fmt.Errorf("scene %q not found", name)
}

// RecallSceneInput is the recall_scene arguments.
type RecallSceneInput struct {
	Scene      string   `json:"scene" jsonschema:"the scene's name or ID"`
	Group      string   `json:"group,omitempty" jsonschema:"the room or zone, when several have a scene with that name"`
	Brightness *float64 `json:"brightness,omitempty" jsonschema:"optional brightness in percent (1-100) to recall the scene at"`
}

// RecallSceneOutput is the recall_scene result.
type RecallSceneOutput struct {
	Scene   string `json:"scene"`
	Group   string `json:"group"`
	Warning string `json:"warning,omitempty"`
}

func (s *Server) recallScene(ctx context.Context, _ *mcp.CallToolRequest, in RecallSceneInput) (*mcp.CallToolResult, *RecallSceneOutput, error) {
	c, err := s.bridge()
	if err != nil {
		return nil, nil, err
	}
	h, err := fetchHome(ctx, c)
	if err != nil {
		return nil, nil, err
	}
	scenes, err := c.GetScenes(ctx)
	if err != nil {
		return nil, nil, fmt.Errorf("get scenes: %w", err)
	}
	sc, err := findScene(h, scenes, in.Scene, in.Group)
	if err != nil {
		return nil, nil, err
	}
	recall := huesdk.SceneRecall{Action: "active"}
	if in.Brightness != nil {
		if *in.Brightness <= 0 || *in.Brightness > 100 {
			return nil, nil, fmt.Errorf("brightness must be 1-100")
		}
		recall.Dimming = &huesdk.Dimming{Brightness: *in.Brightness}
	}
	if err := s.groupLimit.wait(ctx); err != nil {
		return nil, nil, err
	}
	_, err = c.RecallScene(ctx, sc.ID, recall)
	warning, err := sent(err)
	if err != nil {
		return nil, nil, err
	}
	out := &RecallSceneOutput{Scene: sc.Metadata.Name, Group: h.groupName(sc.Group), Warning: warning}
	msg := fmt.Sprintf("Recalled %s in %s.", out.Scene, orNone(out.Group))
	if warning != "" {
		msg += " Warning: " + warning + "."
	}
	return text("%s", msg), out, nil
}

// SaveSceneInput is the save_scene arguments.
type SaveSceneInput struct {
	Name      string `json:"name" jsonschema:"the scene's name"`
	Group     string `json:"group" jsonschema:"the room or zone whose lights to capture (name or ID)"`
	Overwrite bool   `json:"overwrite,omitempty" jsonschema:"replace an existing scene with this name in the group; without it, an existing name is an error"`
}

// SaveSceneOutput is the save_scene result.
type SaveSceneOutput struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Group   string `json:"group"`
	Created bool   `json:"created" jsonschema:"true for a new scene, false when an existing one was overwritten"`
	Lights  int    `json:"lights"`
}

func (s *Server) saveScene(ctx context.Context, _ *mcp.CallToolRequest, in SaveSceneInput) (*mcp.CallToolResult, *SaveSceneOutput, error) {
	c, err := s.bridge()
	if err != nil {
		return nil, nil, err
	}
	name := strings.TrimSpace(in.Name)
	if name == "" {
		return nil, nil, fmt.Errorf("the scene needs a name")
	}
	if len(name) > 32 {
		return nil, nil, fmt.Errorf("scene names can be at most 32 characters")
	}
	h, err := fetchHome(ctx, c)
	if err != nil {
		return nil, nil, err
	}
	kind, groupID, groupName, children, err := h.resolveGroup(in.Group)
	if err != nil {
		return nil, nil, err
	}
	lights := h.lightsOf(children)
	if len(lights) == 0 {
		return nil, nil, fmt.Errorf("%s %q has no lights to capture", kind, groupName)
	}
	actions := make([]huesdk.SceneAction, 0, len(lights))
	for _, l := range lights {
		actions = append(actions, huesdk.SceneAction{
			Target: huesdk.ResourceRef{RID: l.ID, RType: "light"},
			Action: currentState(l),
		})
	}

	scenes, err := c.GetScenes(ctx)
	if err != nil {
		return nil, nil, fmt.Errorf("get scenes: %w", err)
	}
	var existing *huesdk.Scene
	for i := range scenes {
		if scenes[i].Group.RID == groupID && strings.EqualFold(scenes[i].Metadata.Name, name) {
			existing = &scenes[i]
			break
		}
	}
	out := &SaveSceneOutput{Name: name, Group: groupName, Lights: len(actions)}
	if existing != nil {
		if !in.Overwrite {
			return nil, nil, fmt.Errorf("%s %q already has a scene called %q; set overwrite to replace it, or pick another name", kind, groupName, existing.Metadata.Name)
		}
		if _, err := c.UpdateScene(ctx, existing.ID, huesdk.SceneUpdate{Actions: actions}); err != nil {
			return nil, nil, err
		}
		out.ID, out.Name = existing.ID, existing.Metadata.Name
		return text("Overwrote %s in %s with the current state of its %d light%s.", out.Name, groupName, out.Lights, plural(out.Lights)), out, nil
	}
	ref, err := c.CreateScene(ctx, huesdk.SceneCreate{
		Actions:  actions,
		Metadata: huesdk.SceneMetadata{Name: name},
		Group:    huesdk.ResourceRef{RID: groupID, RType: kind},
	})
	if err != nil {
		return nil, nil, err
	}
	out.ID, out.Created = ref.RID, true
	return text("Saved %s in %s from the current state of its %d light%s.", name, groupName, out.Lights, plural(out.Lights)), out, nil
}

// currentState is a light's state as a scene action: off, or on with its
// brightness and whichever of color or white temperature it's showing.
func currentState(l huesdk.Light) huesdk.SceneActionState {
	st := huesdk.SceneActionState{On: &huesdk.OnState{On: l.On.On}}
	if !l.On.On {
		return st
	}
	if l.Dimming != nil {
		st.Dimming = &huesdk.Dimming{Brightness: l.Dimming.Brightness}
	}
	switch {
	case l.ColorTemperature != nil && l.ColorTemperature.MirekValid && l.ColorTemperature.Mirek != nil:
		st.ColorTemperature = &huesdk.LightColorTemperatureUpdate{Mirek: *l.ColorTemperature.Mirek}
	case l.Color != nil:
		st.Color = &huesdk.LightColorUpdate{XY: l.Color.XY}
	}
	return st
}
