package ui

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/karoloslykos/huesdk"
)

// fakeRequest is one request the fake bridge received.
type fakeRequest struct {
	method, path, body string
}

// fakeBridge is a TLS test server standing in for a Hue bridge, so a
// command's real HTTP round trip can be tested without hardware. Each
// route maps "METHOD /path" to the JSON "data" array it returns (or,
// prefixed "RAW 207 ", to a whole response body sent as a 207); any
// other request gets a 404, like a resource type the bridge doesn't
// have.
type fakeBridge struct {
	mu       sync.Mutex
	requests []fakeRequest
}

func newFakeBridge(t *testing.T, routes map[string]string) (*huesdk.Client, *fakeBridge) {
	t.Helper()
	fb := &fakeBridge{}
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		fb.mu.Lock()
		fb.requests = append(fb.requests, fakeRequest{r.Method, r.URL.Path, string(body)})
		fb.mu.Unlock()

		data, ok := routes[r.Method+" "+r.URL.Path]
		if raw, isRaw := strings.CutPrefix(data, "RAW 207 "); ok && isRaw {
			// A whole response body, sent as a 207 Multi-Status -- what the
			// bridge does when it accepts a command with a warning.
			w.WriteHeader(http.StatusMultiStatus)
			_, _ = w.Write([]byte(raw))
			return
		}
		if !ok {
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"errors":[{"description":"resource not found"}],"data":[]}`))
			return
		}
		_, _ = w.Write([]byte(`{"errors":[],"data":` + data + `}`))
	}))
	t.Cleanup(srv.Close)
	client := huesdk.New(strings.TrimPrefix(srv.URL, "https://"), huesdk.WithHTTPClient(srv.Client()))
	return client, fb
}

// last returns the most recent request, failing the test if there's none.
func (fb *fakeBridge) last(t *testing.T) fakeRequest {
	t.Helper()
	fb.mu.Lock()
	defer fb.mu.Unlock()
	if len(fb.requests) == 0 {
		t.Fatal("fake bridge received no requests")
	}
	return fb.requests[len(fb.requests)-1]
}

func typeName(v any) string { return fmt.Sprintf("%T", v) }
