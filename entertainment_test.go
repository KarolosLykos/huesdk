package huesdk

import (
	"context"
	"errors"
	"net/http"
	"testing"
)

const fixtureEntertainment = `{
	"id": "entertainment-1",
	"owner": {"rid": "light-1", "rtype": "light"},
	"renderer": true,
	"proxy": false,
	"equalizer": true,
	"max_streams": 1,
	"segments": {"configurable": false, "max_segments": 1, "segments": [{"start": 0, "length": 1}]},
	"type": "entertainment"
}`

func TestGetEntertainments_Success(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/clip/v2/resource/entertainment" {
			t.Errorf("request path = %q, want %q", r.URL.Path, "/clip/v2/resource/entertainment")
		}
		w.Write([]byte(`{"errors":[],"data":[` + fixtureEntertainment + `]}`))
	})

	ents, err := c.GetEntertainments(context.Background())
	if err != nil {
		t.Fatalf("GetEntertainments() error = %v", err)
	}
	if len(ents) != 1 || !ents[0].Renderer || ents[0].Segments == nil {
		t.Errorf("ents = %+v, unexpected values", ents)
	}
}

func TestGetEntertainment_NotFound(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"errors":[],"data":[]}`))
	})

	_, err := c.GetEntertainment(context.Background(), "missing")
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("GetEntertainment() error = %v, want ErrNotFound", err)
	}
}

func TestGetEntertainments_MalformedJSON(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("not json"))
	})

	if _, err := c.GetEntertainments(context.Background()); err == nil {
		t.Fatal("GetEntertainments() error = nil, want error")
	}
}
