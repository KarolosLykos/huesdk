package huesdk

import (
	"context"
	"errors"
	"net/http"
	"testing"
)

const fixtureSpeaker = `{
	"id": "speaker-1",
	"owner": {"rid": "device-1", "rtype": "device"},
	"alarm": {"sound_values": ["no_sound", "alert"], "status": {"sound": "no_sound"}},
	"type": "speaker"
}`

func TestGetSpeakers_Success(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/clip/v2/resource/speaker" {
			t.Errorf("request path = %q, want %q", r.URL.Path, "/clip/v2/resource/speaker")
		}
		w.Write([]byte(`{"errors":[],"data":[` + fixtureSpeaker + `]}`))
	})

	speakers, err := c.GetSpeakers(context.Background())
	if err != nil {
		t.Fatalf("GetSpeakers() error = %v", err)
	}
	if len(speakers) != 1 || speakers[0].Alarm == nil || speakers[0].Alarm.Status.Sound != "no_sound" {
		t.Errorf("speakers = %+v, unexpected values", speakers)
	}
}

func TestGetSpeaker_NotFound(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"errors":[],"data":[]}`))
	})

	_, err := c.GetSpeaker(context.Background(), "missing")
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("GetSpeaker() error = %v, want ErrNotFound", err)
	}
}

func TestUpdateSpeaker_Success(t *testing.T) {
	var gotMethod, gotPath string
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		w.Write([]byte(`{"errors":[],"data":[{"rid":"speaker-1","rtype":"speaker"}]}`))
	})

	ref, err := c.UpdateSpeaker(context.Background(), "speaker-1", SpeakerUpdate{
		Alarm: &SpeakerAlarmUpdate{Sound: "alert", Volume: &SpeakerVolume{Level: 80}},
	})
	if err != nil {
		t.Fatalf("UpdateSpeaker() error = %v", err)
	}
	if want := (ResourceRef{RID: "speaker-1", RType: "speaker"}); ref != want {
		t.Errorf("ref = %+v, want %+v", ref, want)
	}
	if gotMethod != http.MethodPut {
		t.Errorf("method = %q, want PUT", gotMethod)
	}
	if gotPath != "/clip/v2/resource/speaker/speaker-1" {
		t.Errorf("path = %q, want %q", gotPath, "/clip/v2/resource/speaker/speaker-1")
	}
}

func TestGetSpeakers_MalformedJSON(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("not json"))
	})

	if _, err := c.GetSpeakers(context.Background()); err == nil {
		t.Fatal("GetSpeakers() error = nil, want error")
	}
}
