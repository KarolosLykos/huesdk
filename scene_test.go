package huesdk

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
)

const fixtureScene = `{
	"id": "scene-1",
	"actions": [
		{
			"target": {"rid": "light-1", "rtype": "light"},
			"action": {"on": {"on": true}, "dimming": {"brightness": 80}}
		}
	],
	"metadata": {"name": "Relax"},
	"group": {"rid": "room-1", "rtype": "room"},
	"speed": 0.5,
	"auto_dynamic": false,
	"status": {"active": "inactive"},
	"type": "scene"
}`

func TestGetScenes_Success(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/clip/v2/resource/scene" {
			t.Errorf("request path = %q, want %q", r.URL.Path, "/clip/v2/resource/scene")
		}
		w.Write([]byte(`{"errors":[],"data":[` + fixtureScene + `]}`))
	})

	scenes, err := c.GetScenes(context.Background())
	if err != nil {
		t.Fatalf("GetScenes() error = %v", err)
	}
	if len(scenes) != 1 {
		t.Fatalf("len(scenes) = %d, want 1", len(scenes))
	}
	s := scenes[0]
	if s.ID != "scene-1" || s.Metadata.Name != "Relax" || s.Group.RID != "room-1" {
		t.Errorf("scenes[0] = %+v, unexpected values", s)
	}
	if len(s.Actions) != 1 || s.Actions[0].Target.RID != "light-1" {
		t.Errorf("scenes[0].Actions = %+v, unexpected values", s.Actions)
	}
	if s.Actions[0].Action.On == nil || !s.Actions[0].Action.On.On {
		t.Errorf("scenes[0].Actions[0].Action.On = %+v, want on=true", s.Actions[0].Action.On)
	}
	if s.Status == nil || s.Status.Active != "inactive" {
		t.Errorf("scenes[0].Status = %+v, want active=inactive", s.Status)
	}
}

func TestGetScene_NotFound(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"errors":[],"data":[]}`))
	})

	_, err := c.GetScene(context.Background(), "missing")
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("GetScene() error = %v, want ErrNotFound", err)
	}
}

func TestCreateScene_Success(t *testing.T) {
	var gotMethod, gotPath string
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		w.Write([]byte(`{"errors":[],"data":[{"rid":"scene-1","rtype":"scene"}]}`))
	})

	ref, err := c.CreateScene(context.Background(), SceneCreate{
		Actions: []SceneAction{{
			Target: ResourceRef{RID: "light-1", RType: "light"},
			Action: SceneActionState{On: &OnState{On: true}},
		}},
		Metadata: SceneMetadata{Name: "Relax"},
		Group:    ResourceRef{RID: "room-1", RType: "room"},
	})
	if err != nil {
		t.Fatalf("CreateScene() error = %v", err)
	}
	if want := (ResourceRef{RID: "scene-1", RType: "scene"}); ref != want {
		t.Errorf("ref = %+v, want %+v", ref, want)
	}
	if gotMethod != http.MethodPost {
		t.Errorf("method = %q, want POST", gotMethod)
	}
	if gotPath != "/clip/v2/resource/scene" {
		t.Errorf("path = %q, want %q", gotPath, "/clip/v2/resource/scene")
	}
}

func TestCreateScene_BridgeErrorEnvelope(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"errors":[{"description":"invalid group"}],"data":[]}`))
	})

	_, err := c.CreateScene(context.Background(), SceneCreate{Metadata: SceneMetadata{Name: "x"}})
	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("CreateScene() error = %v, want *APIError", err)
	}
}

func TestUpdateScene_Success(t *testing.T) {
	var gotMethod, gotPath string
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		w.Write([]byte(`{"errors":[],"data":[{"rid":"scene-1","rtype":"scene"}]}`))
	})

	ref, err := c.UpdateScene(context.Background(), "scene-1", SceneUpdate{
		Metadata: &SceneMetadata{Name: "Renamed"},
	})
	if err != nil {
		t.Fatalf("UpdateScene() error = %v", err)
	}
	if want := (ResourceRef{RID: "scene-1", RType: "scene"}); ref != want {
		t.Errorf("ref = %+v, want %+v", ref, want)
	}
	if gotMethod != http.MethodPut {
		t.Errorf("method = %q, want PUT", gotMethod)
	}
	if gotPath != "/clip/v2/resource/scene/scene-1" {
		t.Errorf("path = %q, want %q", gotPath, "/clip/v2/resource/scene/scene-1")
	}
}

func TestRecallScene_Success(t *testing.T) {
	var gotBody string
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		buf, _ := io.ReadAll(r.Body)
		gotBody = string(buf)
		w.Write([]byte(`{"errors":[],"data":[{"rid":"scene-1","rtype":"scene"}]}`))
	})

	duration := 400
	ref, err := c.RecallScene(context.Background(), "scene-1", SceneRecall{Action: "active", Duration: &duration})
	if err != nil {
		t.Fatalf("RecallScene() error = %v", err)
	}
	if want := (ResourceRef{RID: "scene-1", RType: "scene"}); ref != want {
		t.Errorf("ref = %+v, want %+v", ref, want)
	}
	if !strings.Contains(gotBody, `"recall":{"action":"active","duration":400}`) {
		t.Errorf("request body = %q, want it to contain the recall action", gotBody)
	}
}

func TestDeleteScene_Success(t *testing.T) {
	var gotMethod, gotPath string
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		w.Write([]byte(`{"errors":[],"data":[{"rid":"scene-1","rtype":"scene"}]}`))
	})

	ref, err := c.DeleteScene(context.Background(), "scene-1")
	if err != nil {
		t.Fatalf("DeleteScene() error = %v", err)
	}
	if want := (ResourceRef{RID: "scene-1", RType: "scene"}); ref != want {
		t.Errorf("ref = %+v, want %+v", ref, want)
	}
	if gotMethod != http.MethodDelete {
		t.Errorf("method = %q, want DELETE", gotMethod)
	}
	if gotPath != "/clip/v2/resource/scene/scene-1" {
		t.Errorf("path = %q, want %q", gotPath, "/clip/v2/resource/scene/scene-1")
	}
}

func TestGetScenes_MalformedJSON(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("not json"))
	})

	if _, err := c.GetScenes(context.Background()); err == nil {
		t.Fatal("GetScenes() error = nil, want error")
	}
}
