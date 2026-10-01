package cmd

import (
	"bytes"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type fakeRoundTripper struct {
	resp *http.Response
	err  error
}

func (rt *fakeRoundTripper) RoundTrip(*http.Request) (*http.Response, error) {
	return rt.resp, rt.err
}

func TestVerboseRoundTripper_DumpsRequestAndResponse(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"ok":true}`))
	}))
	defer server.Close()

	var buf bytes.Buffer
	client := &http.Client{Transport: &verboseRoundTripper{next: http.DefaultTransport, out: &buf}}

	req, err := http.NewRequest(http.MethodGet, server.URL+"/clip/v2/resource/light", nil)
	if err != nil {
		t.Fatalf("NewRequest() error = %v", err)
	}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("Do() error = %v", err)
	}
	defer resp.Body.Close()

	out := buf.String()
	if !strings.Contains(out, "GET /clip/v2/resource/light") {
		t.Errorf("output = %q, want it to dump the request line", out)
	}
	if !strings.Contains(out, `{"ok":true}`) {
		t.Errorf("output = %q, want it to dump the response body", out)
	}
}

func TestVerboseRoundTripper_PropagatesAndLogsTransportError(t *testing.T) {
	var buf bytes.Buffer
	wantErr := errors.New("connection refused")
	rt := &verboseRoundTripper{next: &fakeRoundTripper{err: wantErr}, out: &buf}

	req, err := http.NewRequest(http.MethodGet, "https://192.0.2.1/clip/v2/resource/light", nil)
	if err != nil {
		t.Fatalf("NewRequest() error = %v", err)
	}

	_, err = rt.RoundTrip(req)
	if !errors.Is(err, wantErr) {
		t.Errorf("RoundTrip() error = %v, want %v", err, wantErr)
	}
	if !strings.Contains(buf.String(), "connection refused") {
		t.Errorf("output = %q, want it to mention the transport error", buf.String())
	}
}
