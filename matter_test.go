package huesdk

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
)

const fixtureMatter = `{
	"id": "matter-1",
	"max_fabrics": 5,
	"has_qr_code": true,
	"software_version_string": "1.2.3",
	"type": "matter"
}`

func TestGetMatters_Success(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/clip/v2/resource/matter" {
			t.Errorf("request path = %q, want %q", r.URL.Path, "/clip/v2/resource/matter")
		}
		w.Write([]byte(`{"errors":[],"data":[` + fixtureMatter + `]}`))
	})

	matters, err := c.GetMatters(context.Background())
	if err != nil {
		t.Fatalf("GetMatters() error = %v", err)
	}
	if len(matters) != 1 || matters[0].MaxFabrics != 5 || !matters[0].HasQRCode {
		t.Errorf("matters = %+v, unexpected values", matters)
	}
}

func TestGetMatter_NotFound(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"errors":[],"data":[]}`))
	})

	_, err := c.GetMatter(context.Background(), "missing")
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("GetMatter() error = %v, want ErrNotFound", err)
	}
}

func TestResetMatter_Success(t *testing.T) {
	var gotMethod, gotPath, gotBody string
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		buf, _ := io.ReadAll(r.Body)
		gotBody = string(buf)
		w.Write([]byte(`{"errors":[],"data":[{"rid":"matter-1","rtype":"matter"}]}`))
	})

	ref, err := c.ResetMatter(context.Background(), "matter-1")
	if err != nil {
		t.Fatalf("ResetMatter() error = %v", err)
	}
	if want := (ResourceRef{RID: "matter-1", RType: "matter"}); ref != want {
		t.Errorf("ref = %+v, want %+v", ref, want)
	}
	if gotMethod != http.MethodPut {
		t.Errorf("method = %q, want PUT", gotMethod)
	}
	if gotPath != "/clip/v2/resource/matter/matter-1" {
		t.Errorf("path = %q, want %q", gotPath, "/clip/v2/resource/matter/matter-1")
	}
	if !strings.Contains(gotBody, `"action":"matter_reset"`) {
		t.Errorf("request body = %q, want it to contain the reset action", gotBody)
	}
}

func TestGetMatters_MalformedJSON(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("not json"))
	})

	if _, err := c.GetMatters(context.Background()); err == nil {
		t.Fatal("GetMatters() error = nil, want error")
	}
}
