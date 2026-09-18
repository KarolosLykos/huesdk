package huesdk

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func newAuthTestServer(t *testing.T, handler http.HandlerFunc) (addr string, client *http.Client, cleanup func()) {
	t.Helper()
	server := httptest.NewTLSServer(handler)
	return strings.TrimPrefix(server.URL, "https://"), server.Client(), server.Close
}

func TestRegisterOnce_Success(t *testing.T) {
	addr, hc, closeFn := newAuthTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api" {
			t.Errorf("request path = %q, want %q", r.URL.Path, "/api")
		}
		w.Write([]byte(`[{"success":{"username":"app-key","clientkey":"deadbeef"}}]`))
	})
	defer closeFn()

	result, err := RegisterOnce(context.Background(), hc, addr, "my-app", "my-device")
	if err != nil {
		t.Fatalf("RegisterOnce() error = %v", err)
	}
	if result.Username != "app-key" || result.ClientKey != "deadbeef" {
		t.Errorf("result = %+v, unexpected values", result)
	}
}

func TestRegisterOnce_LinkButtonNotPressed(t *testing.T) {
	addr, hc, closeFn := newAuthTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`[{"error":{"type":101,"address":"/","description":"link button not pressed"}}]`))
	})
	defer closeFn()

	_, err := RegisterOnce(context.Background(), hc, addr, "my-app", "my-device")
	if err == nil {
		t.Fatal("RegisterOnce() error = nil, want error")
	}
	if !IsLinkButtonNotPressed(err) {
		t.Errorf("IsLinkButtonNotPressed(%v) = false, want true", err)
	}
}

func TestRegisterOnce_MalformedJSON(t *testing.T) {
	addr, hc, closeFn := newAuthTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("not json"))
	})
	defer closeFn()

	if _, err := RegisterOnce(context.Background(), hc, addr, "my-app", "my-device"); err == nil {
		t.Fatal("RegisterOnce() error = nil, want error")
	}
}

func TestRegisterOnce_Non2xxStatus(t *testing.T) {
	addr, hc, closeFn := newAuthTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	})
	defer closeFn()

	if _, err := RegisterOnce(context.Background(), hc, addr, "my-app", "my-device"); err == nil {
		t.Fatal("RegisterOnce() error = nil, want error")
	}
}

func TestRegisterOnce_DeviceTypeFormat(t *testing.T) {
	var gotBody string
	addr, hc, closeFn := newAuthTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		buf, _ := io.ReadAll(r.Body)
		gotBody = string(buf)
		w.Write([]byte(`[{"success":{"username":"x","clientkey":"y"}}]`))
	})
	defer closeFn()

	_, err := RegisterOnce(context.Background(), hc, addr, "my-app", "my-device")
	if err != nil {
		t.Fatalf("RegisterOnce() error = %v", err)
	}
	if !strings.Contains(gotBody, `"devicetype":"my-app#my-device"`) {
		t.Errorf("request body = %q, want devicetype my-app#my-device", gotBody)
	}
}

func TestRegister_PollsUntilSuccess(t *testing.T) {
	var attempts int32
	addr, _, closeFn := newAuthTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		if atomic.AddInt32(&attempts, 1) < 3 {
			w.Write([]byte(`[{"error":{"type":101,"address":"/","description":"link button not pressed"}}]`))
			return
		}
		w.Write([]byte(`[{"success":{"username":"app-key","clientkey":"deadbeef"}}]`))
	})
	defer closeFn()

	result, err := Register(context.Background(), addr, "my-app", "my-device",
		WithRegisterTimeout(time.Second), WithRegisterInterval(5*time.Millisecond))
	if err != nil {
		t.Fatalf("Register() error = %v", err)
	}
	if result.Username != "app-key" {
		t.Errorf("result.Username = %q, want %q", result.Username, "app-key")
	}
	if got := atomic.LoadInt32(&attempts); got < 3 {
		t.Errorf("attempts = %d, want >= 3", got)
	}
}

func TestRegister_TimesOut(t *testing.T) {
	addr, _, closeFn := newAuthTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`[{"error":{"type":101,"address":"/","description":"link button not pressed"}}]`))
	})
	defer closeFn()

	_, err := Register(context.Background(), addr, "my-app", "my-device",
		WithRegisterTimeout(30*time.Millisecond), WithRegisterInterval(5*time.Millisecond))
	if err == nil {
		t.Fatal("Register() error = nil, want timeout error")
	}
}

func TestRegister_ContextCanceled(t *testing.T) {
	addr, _, closeFn := newAuthTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`[{"error":{"type":101,"address":"/","description":"link button not pressed"}}]`))
	})
	defer closeFn()

	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		time.Sleep(20 * time.Millisecond)
		cancel()
	}()

	start := time.Now()
	_, err := Register(ctx, addr, "my-app", "my-device",
		WithRegisterTimeout(time.Minute), WithRegisterInterval(5*time.Millisecond))
	elapsed := time.Since(start)

	if err == nil {
		t.Fatal("Register() error = nil, want error")
	}
	if elapsed > 500*time.Millisecond {
		t.Errorf("Register() took %v after cancellation, want prompt return", elapsed)
	}
}

func TestRegister_NonRetriableErrorReturnsImmediately(t *testing.T) {
	var attempts int32
	addr, _, closeFn := newAuthTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&attempts, 1)
		w.Write([]byte(`[{"error":{"type":1,"address":"/","description":"unauthorized user"}}]`))
	})
	defer closeFn()

	_, err := Register(context.Background(), addr, "my-app", "my-device",
		WithRegisterTimeout(time.Second), WithRegisterInterval(5*time.Millisecond))
	if err == nil {
		t.Fatal("Register() error = nil, want error")
	}
	if got := atomic.LoadInt32(&attempts); got != 1 {
		t.Errorf("attempts = %d, want exactly 1 (non-retriable error should not be polled)", got)
	}
}

func TestClientRegister_SetsApplicationKey(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`[{"success":{"username":"app-key","clientkey":"deadbeef"}}]`))
	})

	_, err := c.Register(context.Background(), "my-app", "my-device",
		WithRegisterTimeout(time.Second), WithRegisterInterval(5*time.Millisecond))
	if err != nil {
		t.Fatalf("Client.Register() error = %v", err)
	}
	if c.appKey != "app-key" {
		t.Errorf("c.appKey = %q, want %q", c.appKey, "app-key")
	}
}

func TestRegister_DefaultsAppliedWithNoOptions(t *testing.T) {
	// Register with no options must not panic or hang; validated
	// indirectly by confirming a fast success path completes quickly.
	addr, _, closeFn := newAuthTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`[{"success":{"username":"x","clientkey":"y"}}]`))
	})
	defer closeFn()

	done := make(chan error, 1)
	go func() {
		_, err := Register(context.Background(), addr, "my-app", "my-device")
		done <- err
	}()

	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("Register() error = %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("Register() with zero-value options did not complete in time")
	}
}

func TestRegister_NonPositiveIntervalReturnsError(t *testing.T) {
	addr, _, closeFn := newAuthTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`[{"error":{"type":101,"address":"/","description":"link button not pressed"}}]`))
	})
	defer closeFn()

	_, err := Register(context.Background(), addr, "my-app", "my-device", WithRegisterInterval(0))
	if err == nil {
		t.Fatal("Register() error = nil, want error for a non-positive interval")
	}
}
