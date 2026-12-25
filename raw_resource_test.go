package huesdk

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"testing"
)

func TestGetRawResources(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/clip/v2/resource/motion" {
			t.Errorf("request = %s %s, want GET /clip/v2/resource/motion", r.Method, r.URL.Path)
		}
		w.Write([]byte(`{"errors":[],"data":[{"id":"m1","enabled":true},{"id":"m2","enabled":false}]}`))
	})
	got, err := c.GetRawResources(context.Background(), "motion")
	if err != nil {
		t.Fatalf("GetRawResources() error = %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("got %d resources, want 2", len(got))
	}
	var first struct {
		ID      string `json:"id"`
		Enabled bool   `json:"enabled"`
	}
	if err := json.Unmarshal(got[0], &first); err != nil || first.ID != "m1" || !first.Enabled {
		t.Errorf("first resource = %s, want id m1 enabled", got[0])
	}
}

func TestGetRawResource(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/clip/v2/resource/light/abc-123" {
			t.Errorf("path = %q", r.URL.Path)
		}
		w.Write([]byte(`{"errors":[],"data":[{"id":"abc-123"}]}`))
	})
	got, err := c.GetRawResource(context.Background(), "light", "abc-123")
	if err != nil {
		t.Fatalf("GetRawResource() error = %v", err)
	}
	if string(got) != `{"id":"abc-123"}` {
		t.Errorf("got %s", got)
	}
}

func TestGetRawResource_NotFound(t *testing.T) {
	for name, handler := range map[string]http.HandlerFunc{
		"404": func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusNotFound)
			w.Write([]byte(`{"errors":[{"description":"Not Found"}]}`))
		},
		"empty data": func(w http.ResponseWriter, r *http.Request) {
			w.Write([]byte(`{"errors":[],"data":[]}`))
		},
	} {
		t.Run(name, func(t *testing.T) {
			c, _ := newTestClient(t, handler)
			_, err := c.GetRawResource(context.Background(), "light", "missing")
			if !errors.Is(err, ErrNotFound) {
				t.Errorf("error = %v, want ErrNotFound", err)
			}
		})
	}
}

func TestRawMutations(t *testing.T) {
	tests := []struct {
		name       string
		call       func(c *Client) (ResourceRef, error)
		wantMethod string
		wantPath   string
		wantBody   string
	}{
		{
			name: "create",
			call: func(c *Client) (ResourceRef, error) {
				return c.CreateRawResource(context.Background(), "geofence_client", map[string]any{"name": "Phone"})
			},
			wantMethod: http.MethodPost, wantPath: "/clip/v2/resource/geofence_client", wantBody: `{"name":"Phone"}`,
		},
		{
			name: "update with raw JSON",
			call: func(c *Client) (ResourceRef, error) {
				return c.UpdateRawResource(context.Background(), "motion", "m1", json.RawMessage(`{"enabled":false}`))
			},
			wantMethod: http.MethodPut, wantPath: "/clip/v2/resource/motion/m1", wantBody: `{"enabled":false}`,
		},
		{
			name: "delete",
			call: func(c *Client) (ResourceRef, error) {
				return c.DeleteRawResource(context.Background(), "scene", "s1")
			},
			wantMethod: http.MethodDelete, wantPath: "/clip/v2/resource/scene/s1", wantBody: "",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				body, _ := io.ReadAll(r.Body)
				if r.Method != tt.wantMethod || r.URL.Path != tt.wantPath {
					t.Errorf("request = %s %s, want %s %s", r.Method, r.URL.Path, tt.wantMethod, tt.wantPath)
				}
				if string(body) != tt.wantBody {
					t.Errorf("body = %q, want %q", body, tt.wantBody)
				}
				w.Write([]byte(`{"errors":[],"data":[{"rid":"new-id","rtype":"x"}]}`))
			})
			ref, err := tt.call(c)
			if err != nil {
				t.Fatalf("error = %v", err)
			}
			if ref.RID != "new-id" {
				t.Errorf("ref = %+v, want rid new-id", ref)
			}
		})
	}
}

func TestRawResource_RejectsUnsafePaths(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
	})
	ctx := context.Background()
	cases := []struct {
		name string
		err  error
	}{
		{"type with slash", func() error { _, err := c.GetRawResources(ctx, "light/../bridge"); return err }()},
		{"uppercase type", func() error { _, err := c.GetRawResources(ctx, "Light"); return err }()},
		{"empty type", func() error { _, err := c.GetRawResources(ctx, ""); return err }()},
		{"id with slash", func() error { _, err := c.GetRawResource(ctx, "light", "a/b"); return err }()},
		{"id with query", func() error { _, err := c.UpdateRawResource(ctx, "light", "a?x=1", nil); return err }()},
		{"update without id", func() error { _, err := c.UpdateRawResource(ctx, "light", "", nil); return err }()},
		{"delete without id", func() error { _, err := c.DeleteRawResource(ctx, "light", ""); return err }()},
	}
	for _, tc := range cases {
		if tc.err == nil {
			t.Errorf("%s: error = nil, want a rejection", tc.name)
		}
	}
}
