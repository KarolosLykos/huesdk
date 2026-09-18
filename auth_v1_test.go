package huesdk

import (
	"context"
	"errors"
	"net/http"
	"testing"
)

func TestApplicationID_Success(t *testing.T) {
	var gotKey, gotPath string
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotKey = r.Header.Get("hue-application-key")
		gotPath = r.URL.Path
		w.Header().Set("hue-application-id", "app-id-123")
		w.WriteHeader(http.StatusOK)
	})
	c.SetApplicationKey("secret-key")

	id, err := c.ApplicationID(context.Background())
	if err != nil {
		t.Fatalf("ApplicationID() error = %v", err)
	}
	if id != "app-id-123" {
		t.Errorf("id = %q, want %q", id, "app-id-123")
	}
	if gotKey != "secret-key" {
		t.Errorf("hue-application-key header = %q, want %q", gotKey, "secret-key")
	}
	if gotPath != "/auth/v1" {
		t.Errorf("path = %q, want %q", gotPath, "/auth/v1")
	}
}

func TestApplicationID_MissingHeader(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	_, err := c.ApplicationID(context.Background())
	if err == nil {
		t.Fatal("ApplicationID() error = nil, want error for missing hue-application-id header")
	}
	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("ApplicationID() error = %v, want *APIError", err)
	}
}

func TestApplicationID_Non2xxStatus(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
	})

	_, err := c.ApplicationID(context.Background())
	if err == nil {
		t.Fatal("ApplicationID() error = nil, want error")
	}
	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("ApplicationID() error = %v, want *APIError", err)
	}
}
