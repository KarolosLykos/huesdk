package huesdk

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
)

const fixtureHomekit = `{
	"id": "homekit-1",
	"status": "paired",
	"type": "homekit"
}`

func TestGetHomekits_Success(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/clip/v2/resource/homekit" {
			t.Errorf("request path = %q, want %q", r.URL.Path, "/clip/v2/resource/homekit")
		}
		w.Write([]byte(`{"errors":[],"data":[` + fixtureHomekit + `]}`))
	})

	homekits, err := c.GetHomekits(context.Background())
	if err != nil {
		t.Fatalf("GetHomekits() error = %v", err)
	}
	if len(homekits) != 1 || homekits[0].Status != "paired" {
		t.Errorf("homekits = %+v, unexpected values", homekits)
	}
}

func TestGetHomekit_NotFound(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"errors":[],"data":[]}`))
	})

	_, err := c.GetHomekit(context.Background(), "missing")
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("GetHomekit() error = %v, want ErrNotFound", err)
	}
}

func TestResetHomekit_Success(t *testing.T) {
	var gotMethod, gotPath, gotBody string
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		buf, _ := io.ReadAll(r.Body)
		gotBody = string(buf)
		w.Write([]byte(`{"errors":[],"data":[{"rid":"homekit-1","rtype":"homekit"}]}`))
	})

	ref, err := c.ResetHomekit(context.Background(), "homekit-1")
	if err != nil {
		t.Fatalf("ResetHomekit() error = %v", err)
	}
	if want := (ResourceRef{RID: "homekit-1", RType: "homekit"}); ref != want {
		t.Errorf("ref = %+v, want %+v", ref, want)
	}
	if gotMethod != http.MethodPut {
		t.Errorf("method = %q, want PUT", gotMethod)
	}
	if gotPath != "/clip/v2/resource/homekit/homekit-1" {
		t.Errorf("path = %q, want %q", gotPath, "/clip/v2/resource/homekit/homekit-1")
	}
	if !strings.Contains(gotBody, `"action":"homekit_reset"`) {
		t.Errorf("request body = %q, want it to contain the reset action", gotBody)
	}
}

func TestGetHomekits_MalformedJSON(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("not json"))
	})

	if _, err := c.GetHomekits(context.Background()); err == nil {
		t.Fatal("GetHomekits() error = nil, want error")
	}
}
