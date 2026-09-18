package huesdk

import (
	"context"
	"errors"
	"net/http"
	"testing"
)

const fixtureMotionAreaCandidate = `{
	"id": "candidate-1",
	"owner": {"rid": "camera-1", "rtype": "device"},
	"capabilities": [{"unknown_shape": true}],
	"characteristics": [{"unknown_shape": true}],
	"type": "motion_area_candidate"
}`

func TestGetMotionAreaCandidates_Success(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/clip/v2/resource/motion_area_candidate" {
			t.Errorf("request path = %q, want %q", r.URL.Path, "/clip/v2/resource/motion_area_candidate")
		}
		w.Write([]byte(`{"errors":[],"data":[` + fixtureMotionAreaCandidate + `]}`))
	})

	candidates, err := c.GetMotionAreaCandidates(context.Background())
	if err != nil {
		t.Fatalf("GetMotionAreaCandidates() error = %v", err)
	}
	if len(candidates) != 1 || len(candidates[0].Capabilities) != 1 {
		t.Errorf("candidates = %+v, unexpected values", candidates)
	}
}

func TestGetMotionAreaCandidate_NotFound(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"errors":[],"data":[]}`))
	})

	_, err := c.GetMotionAreaCandidate(context.Background(), "missing")
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("GetMotionAreaCandidate() error = %v, want ErrNotFound", err)
	}
}

func TestGetMotionAreaCandidates_MalformedJSON(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("not json"))
	})

	if _, err := c.GetMotionAreaCandidates(context.Background()); err == nil {
		t.Fatal("GetMotionAreaCandidates() error = nil, want error")
	}
}
