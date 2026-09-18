package huesdk

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestNew_DefaultsToInsecureSkipVerify(t *testing.T) {
	c := New("192.0.2.1")

	transport, ok := c.httpClient.Transport.(*http.Transport)
	if !ok {
		t.Fatalf("httpClient.Transport is %T, want *http.Transport", c.httpClient.Transport)
	}
	if transport.TLSClientConfig == nil || !transport.TLSClientConfig.InsecureSkipVerify {
		t.Error("expected default transport to skip TLS certificate verification")
	}
}

func TestWithHTTPClient_Overrides(t *testing.T) {
	custom := &http.Client{}
	c := New("192.0.2.1", WithHTTPClient(custom))

	if c.httpClient != custom {
		t.Error("WithHTTPClient did not override the client's http.Client")
	}
}

func TestWithApplicationKey(t *testing.T) {
	c := New("192.0.2.1", WithApplicationKey("secret"))

	if c.appKey != "secret" {
		t.Errorf("appKey = %q, want %q", c.appKey, "secret")
	}
}

func TestSetApplicationKey(t *testing.T) {
	c := New("192.0.2.1")
	c.SetApplicationKey("secret")

	if c.appKey != "secret" {
		t.Errorf("appKey = %q, want %q", c.appKey, "secret")
	}
}

// newTestClient starts a TLS test server and returns a Client wired to
// talk to it, bypassing the "192.0.2.1"-style placeholder addresses used
// in the option tests above.
func newTestClient(t *testing.T, handler http.HandlerFunc) (*Client, *httptest.Server) {
	t.Helper()
	server := httptest.NewTLSServer(handler)
	t.Cleanup(server.Close)

	addr := strings.TrimPrefix(server.URL, "https://")
	c := New(addr, WithHTTPClient(server.Client()))
	return c, server
}

func TestDoJSON_SetsApplicationKeyHeader(t *testing.T) {
	var gotKey string
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotKey = r.Header.Get("hue-application-key")
		w.Write([]byte(`{"errors":[],"data":[]}`))
	})
	c.SetApplicationKey("secret-key")

	_, err := doJSON[struct{}](context.Background(), c, http.MethodGet, "/clip/v2/resource/light", nil)
	if err != nil {
		t.Fatalf("doJSON() error = %v", err)
	}
	if gotKey != "secret-key" {
		t.Errorf("hue-application-key header = %q, want %q", gotKey, "secret-key")
	}
}

func TestDoJSON_SetsContentTypeForBody(t *testing.T) {
	var gotContentType string
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotContentType = r.Header.Get("Content-Type")
		w.Write([]byte(`{"errors":[],"data":[]}`))
	})

	_, err := doJSON[struct{}](context.Background(), c, http.MethodPost, "/api", map[string]string{"devicetype": "x"})
	if err != nil {
		t.Fatalf("doJSON() error = %v", err)
	}
	if gotContentType != "application/json" {
		t.Errorf("Content-Type header = %q, want %q", gotContentType, "application/json")
	}
}

func TestDoJSON_NonJSONBody(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("not json"))
	})

	_, err := doJSON[struct{}](context.Background(), c, http.MethodGet, "/clip/v2/resource/light", nil)
	if err == nil {
		t.Fatal("doJSON() error = nil, want error for malformed JSON body")
	}
}

func TestDoJSON_NonJSONBodyWithNon2xxStatusPreservesStatusCode(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		w.Write([]byte("<html>unauthorized</html>"))
	})

	_, err := doJSON[struct{}](context.Background(), c, http.MethodGet, "/clip/v2/resource/light", nil)
	if err == nil {
		t.Fatal("doJSON() error = nil, want error for non-JSON 401 body")
	}
	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("errors.As() found no *APIError in %v, want the status code preserved", err)
	}
	if apiErr.StatusCode != http.StatusUnauthorized {
		t.Errorf("apiErr.StatusCode = %d, want %d", apiErr.StatusCode, http.StatusUnauthorized)
	}
}

func TestDoJSON_Non2xxStatus(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(`{"errors":[],"data":[]}`))
	})

	_, err := doJSON[struct{}](context.Background(), c, http.MethodGet, "/clip/v2/resource/light", nil)
	if err == nil {
		t.Fatal("doJSON() error = nil, want error for 500 status")
	}
}

func TestDoJSON_RespectsCanceledContext(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"errors":[],"data":[]}`))
	})

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := doJSON[struct{}](ctx, c, http.MethodGet, "/clip/v2/resource/light", nil)
	if err == nil {
		t.Fatal("doJSON() error = nil, want error for canceled context")
	}
}

func TestBaseURL(t *testing.T) {
	c := New("192.0.2.1")
	if got, want := c.baseURL(), "https://192.0.2.1"; got != want {
		t.Errorf("baseURL() = %q, want %q", got, want)
	}
}
