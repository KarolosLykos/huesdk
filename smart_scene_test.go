package huesdk

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
)

const fixtureSmartScene = `{
	"id": "smart-scene-1",
	"metadata": {"name": "Weekday Routine"},
	"group": {"rid": "room-1", "rtype": "room"},
	"week_timeslots": [
		{
			"timeslots": [
				{
					"start_time": {"kind": "time", "time": {"hour": 7, "minute": 0, "second": 0}},
					"target": {"rid": "scene-1", "rtype": "scene"}
				}
			],
			"recurrence": ["monday", "tuesday", "wednesday", "thursday", "friday"]
		}
	],
	"transition_duration": 400,
	"state": "active",
	"active_timeslot": {"timeslot_id": 0, "weekday": "monday"},
	"type": "smart_scene"
}`

func TestGetSmartScenes_Success(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/clip/v2/resource/smart_scene" {
			t.Errorf("request path = %q, want %q", r.URL.Path, "/clip/v2/resource/smart_scene")
		}
		w.Write([]byte(`{"errors":[],"data":[` + fixtureSmartScene + `]}`))
	})

	scenes, err := c.GetSmartScenes(context.Background())
	if err != nil {
		t.Fatalf("GetSmartScenes() error = %v", err)
	}
	if len(scenes) != 1 {
		t.Fatalf("len(scenes) = %d, want 1", len(scenes))
	}
	s := scenes[0]
	if s.ID != "smart-scene-1" || s.Metadata.Name != "Weekday Routine" || s.State != "active" {
		t.Errorf("scenes[0] = %+v, unexpected values", s)
	}
	if len(s.WeekTimeslots) != 1 || len(s.WeekTimeslots[0].Timeslots) != 1 {
		t.Errorf("scenes[0].WeekTimeslots = %+v, unexpected shape", s.WeekTimeslots)
	}
	slot := s.WeekTimeslots[0].Timeslots[0]
	if slot.StartTime.Kind != "time" || slot.StartTime.Time == nil || slot.StartTime.Time.Hour != 7 {
		t.Errorf("timeslot.StartTime = %+v, unexpected values", slot.StartTime)
	}
	if slot.Target.RID != "scene-1" {
		t.Errorf("timeslot.Target = %+v, want rid scene-1", slot.Target)
	}
	if s.ActiveTimeslot == nil || s.ActiveTimeslot.Weekday != "monday" {
		t.Errorf("scenes[0].ActiveTimeslot = %+v, want weekday monday", s.ActiveTimeslot)
	}
}

func TestGetSmartScene_NotFound(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"errors":[],"data":[]}`))
	})

	_, err := c.GetSmartScene(context.Background(), "missing")
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("GetSmartScene() error = %v, want ErrNotFound", err)
	}
}

func TestCreateSmartScene_Success(t *testing.T) {
	var gotMethod, gotPath string
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		w.Write([]byte(`{"errors":[],"data":[{"rid":"smart-scene-1","rtype":"smart_scene"}]}`))
	})

	ref, err := c.CreateSmartScene(context.Background(), SmartSceneCreate{
		Metadata: SceneMetadata{Name: "Weekday Routine"},
		Group:    ResourceRef{RID: "room-1", RType: "room"},
		WeekTimeslots: []SmartSceneDayTimeslots{{
			Timeslots: []SmartSceneTimeslot{{
				StartTime: SmartSceneTimePoint{Kind: "sunset"},
				Target:    ResourceRef{RID: "scene-1", RType: "scene"},
			}},
			Recurrence: []string{"monday"},
		}},
	})
	if err != nil {
		t.Fatalf("CreateSmartScene() error = %v", err)
	}
	if want := (ResourceRef{RID: "smart-scene-1", RType: "smart_scene"}); ref != want {
		t.Errorf("ref = %+v, want %+v", ref, want)
	}
	if gotMethod != http.MethodPost {
		t.Errorf("method = %q, want POST", gotMethod)
	}
	if gotPath != "/clip/v2/resource/smart_scene" {
		t.Errorf("path = %q, want %q", gotPath, "/clip/v2/resource/smart_scene")
	}
}

func TestCreateSmartScene_BridgeErrorEnvelope(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"errors":[{"description":"invalid group"}],"data":[]}`))
	})

	_, err := c.CreateSmartScene(context.Background(), SmartSceneCreate{Metadata: SceneMetadata{Name: "x"}})
	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("CreateSmartScene() error = %v, want *APIError", err)
	}
}

func TestUpdateSmartScene_Success(t *testing.T) {
	var gotMethod, gotPath string
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		w.Write([]byte(`{"errors":[],"data":[{"rid":"smart-scene-1","rtype":"smart_scene"}]}`))
	})

	ref, err := c.UpdateSmartScene(context.Background(), "smart-scene-1", SmartSceneUpdate{
		Metadata: &SceneMetadata{Name: "Renamed"},
	})
	if err != nil {
		t.Fatalf("UpdateSmartScene() error = %v", err)
	}
	if want := (ResourceRef{RID: "smart-scene-1", RType: "smart_scene"}); ref != want {
		t.Errorf("ref = %+v, want %+v", ref, want)
	}
	if gotMethod != http.MethodPut {
		t.Errorf("method = %q, want PUT", gotMethod)
	}
	if gotPath != "/clip/v2/resource/smart_scene/smart-scene-1" {
		t.Errorf("path = %q, want %q", gotPath, "/clip/v2/resource/smart_scene/smart-scene-1")
	}
}

func TestRecallSmartScene_Success(t *testing.T) {
	var gotBody string
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		buf, _ := io.ReadAll(r.Body)
		gotBody = string(buf)
		w.Write([]byte(`{"errors":[],"data":[{"rid":"smart-scene-1","rtype":"smart_scene"}]}`))
	})

	ref, err := c.RecallSmartScene(context.Background(), "smart-scene-1", SmartSceneRecall{Action: "activate"})
	if err != nil {
		t.Fatalf("RecallSmartScene() error = %v", err)
	}
	if want := (ResourceRef{RID: "smart-scene-1", RType: "smart_scene"}); ref != want {
		t.Errorf("ref = %+v, want %+v", ref, want)
	}
	if !strings.Contains(gotBody, `"recall":{"action":"activate"}`) {
		t.Errorf("request body = %q, want it to contain the recall action", gotBody)
	}
}

func TestDeleteSmartScene_Success(t *testing.T) {
	var gotMethod, gotPath string
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		w.Write([]byte(`{"errors":[],"data":[{"rid":"smart-scene-1","rtype":"smart_scene"}]}`))
	})

	ref, err := c.DeleteSmartScene(context.Background(), "smart-scene-1")
	if err != nil {
		t.Fatalf("DeleteSmartScene() error = %v", err)
	}
	if want := (ResourceRef{RID: "smart-scene-1", RType: "smart_scene"}); ref != want {
		t.Errorf("ref = %+v, want %+v", ref, want)
	}
	if gotMethod != http.MethodDelete {
		t.Errorf("method = %q, want DELETE", gotMethod)
	}
	if gotPath != "/clip/v2/resource/smart_scene/smart-scene-1" {
		t.Errorf("path = %q, want %q", gotPath, "/clip/v2/resource/smart_scene/smart-scene-1")
	}
}

func TestGetSmartScenes_MalformedJSON(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("not json"))
	})

	if _, err := c.GetSmartScenes(context.Background()); err == nil {
		t.Fatal("GetSmartScenes() error = nil, want error")
	}
}

// TestSmartSceneClockTime_AlwaysSendsSecond guards a bug found against a
// real bridge: with omitempty, a whole-minute time (Second: 0) dropped
// "second", and the bridge rejected the request as missing a required
// field.
func TestSmartSceneClockTime_AlwaysSendsSecond(t *testing.T) {
	var body []byte
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		body, _ = io.ReadAll(r.Body)
		w.Write([]byte(`{"errors":[],"data":[{"rid":"smart-scene-1","rtype":"smart_scene"}]}`))
	})

	_, err := c.CreateSmartScene(context.Background(), SmartSceneCreate{
		Metadata: SceneMetadata{Name: "Morning"},
		Group:    ResourceRef{RID: "room-1", RType: "room"},
		WeekTimeslots: []SmartSceneDayTimeslots{{
			Timeslots: []SmartSceneTimeslot{{
				StartTime: SmartSceneTimePoint{Kind: "time", Time: &SmartSceneClockTime{Hour: 7, Minute: 30}},
				Target:    ResourceRef{RID: "scene-1", RType: "scene"},
			}},
			Recurrence: []string{"monday"},
		}},
	})
	if err != nil {
		t.Fatalf("CreateSmartScene() error = %v", err)
	}
	if !strings.Contains(string(body), `"time":{"hour":7,"minute":30,"second":0}`) {
		t.Errorf("request body = %s, want a time with hour, minute, and second", body)
	}
}
