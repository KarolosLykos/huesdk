package huesdk

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestDiscoverCloud_Success(t *testing.T) {
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`[{"id":"001788fffe100491","internalipaddress":"192.168.2.23","port":443},{"id":"001788fffe09a168","internalipaddress":"192.168.88.252"}]`))
	}))
	defer server.Close()

	bridges, err := discoverCloud(context.Background(), server.Client(), server.URL)
	if err != nil {
		t.Fatalf("discoverCloud() error = %v", err)
	}
	if len(bridges) != 2 {
		t.Fatalf("len(bridges) = %d, want 2", len(bridges))
	}

	if want := (DiscoveredBridge{ID: "001788fffe100491", IP: "192.168.2.23", Port: 443}); bridges[0] != want {
		t.Errorf("bridges[0] = %+v, want %+v", bridges[0], want)
	}
	// Missing "port" in the source JSON should default to 443.
	if want := (DiscoveredBridge{ID: "001788fffe09a168", IP: "192.168.88.252", Port: 443}); bridges[1] != want {
		t.Errorf("bridges[1] = %+v, want %+v", bridges[1], want)
	}
}

func TestDiscoverCloud_EmptyResult(t *testing.T) {
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`[]`))
	}))
	defer server.Close()

	bridges, err := discoverCloud(context.Background(), server.Client(), server.URL)
	if err != nil {
		t.Fatalf("discoverCloud() error = %v", err)
	}
	if len(bridges) != 0 {
		t.Errorf("len(bridges) = %d, want 0", len(bridges))
	}
}

func TestDiscoverCloud_MalformedJSON(t *testing.T) {
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("not json"))
	}))
	defer server.Close()

	if _, err := discoverCloud(context.Background(), server.Client(), server.URL); err == nil {
		t.Fatal("discoverCloud() error = nil, want error")
	}
}

func TestDiscoverCloud_Non2xxStatus(t *testing.T) {
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer server.Close()

	if _, err := discoverCloud(context.Background(), server.Client(), server.URL); err == nil {
		t.Fatal("discoverCloud() error = nil, want error")
	}
}

func TestDiscoverCloud_CanceledContext(t *testing.T) {
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`[]`))
	}))
	defer server.Close()

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if _, err := discoverCloud(ctx, server.Client(), server.URL); err == nil {
		t.Fatal("discoverCloud() error = nil, want error for canceled context")
	}
}
