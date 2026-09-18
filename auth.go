package huesdk

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

// defaultRegisterTimeout and defaultRegisterInterval are the polling
// parameters Register uses unless overridden via WithRegisterTimeout or
// WithRegisterInterval.
const (
	defaultRegisterTimeout  = 60 * time.Second
	defaultRegisterInterval = time.Second
)

// RegistrationResult holds the credentials returned by a successful bridge
// registration.
type RegistrationResult struct {
	// Username is the application key. Send it as the hue-application-key
	// header on subsequent requests; it does not expire.
	Username string
	// ClientKey is a 32-character hex string used for the Hue
	// Entertainment streaming API, which this SDK does not yet support.
	ClientKey string
}

// registerConfig holds Register's polling behavior, configured via
// RegisterOption functions.
type registerConfig struct {
	timeout  time.Duration
	interval time.Duration
}

// RegisterOption configures the polling behavior of Register and
// Client.Register.
type RegisterOption func(*registerConfig)

// WithRegisterTimeout bounds how long Register polls before giving up.
// The default is 60 seconds.
func WithRegisterTimeout(d time.Duration) RegisterOption {
	return func(c *registerConfig) { c.timeout = d }
}

// WithRegisterInterval sets the delay between registration attempts. The
// default is 1 second.
func WithRegisterInterval(d time.Duration) RegisterOption {
	return func(c *registerConfig) { c.interval = d }
}

type legacyRegisterRequest struct {
	DeviceType        string `json:"devicetype"`
	GenerateClientKey bool   `json:"generateclientkey"`
}

type legacyRegisterResponseItem struct {
	Success *struct {
		Username  string `json:"username"`
		ClientKey string `json:"clientkey"`
	} `json:"success"`
	Error *struct {
		Type        int    `json:"type"`
		Address     string `json:"address"`
		Description string `json:"description"`
	} `json:"error"`
}

// RegisterOnce performs a single, non-retrying registration request
// against the bridge at addr. The bridge's physical link button must have
// been pressed within the preceding ~30 seconds, or the bridge returns an
// error (check with IsLinkButtonNotPressed). Callers implementing their
// own polling loop can use this directly; most callers should use
// Register or Client.Register instead.
func RegisterOnce(ctx context.Context, hc *http.Client, addr, appName, deviceName string) (*RegistrationResult, error) {
	reqBody, err := json.Marshal(legacyRegisterRequest{
		DeviceType:        appName + "#" + deviceName,
		GenerateClientKey: true,
	})
	if err != nil {
		return nil, fmt.Errorf("huesdk: encode registration request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://"+addr+"/api", bytes.NewReader(reqBody))
	if err != nil {
		return nil, fmt.Errorf("huesdk: build registration request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := hc.Do(req)
	if err != nil {
		return nil, fmt.Errorf("huesdk: registration request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("huesdk: registration request: %w", &APIError{StatusCode: resp.StatusCode})
	}

	var items []legacyRegisterResponseItem
	if err := json.NewDecoder(resp.Body).Decode(&items); err != nil {
		return nil, fmt.Errorf("huesdk: decode registration response: %w", err)
	}
	if len(items) == 0 {
		return nil, fmt.Errorf("huesdk: registration response: %w", &APIError{})
	}

	item := items[0]
	if item.Error != nil {
		return nil, fmt.Errorf("huesdk: registration: %w", &APIError{
			Description: item.Error.Description,
			Type:        item.Error.Type,
		})
	}
	if item.Success == nil {
		return nil, fmt.Errorf("huesdk: registration response: %w", &APIError{})
	}

	return &RegistrationResult{Username: item.Success.Username, ClientKey: item.Success.ClientKey}, nil
}

// Register implements the bridge's documented registration flow: call
// this after the user has physically pressed the bridge's link button. It
// retries RegisterOnce at an interval (default 1s) until success, ctx is
// canceled, or a timeout (default 60s) elapses, returning the last error
// on failure. Override the defaults with WithRegisterTimeout and
// WithRegisterInterval.
func Register(ctx context.Context, addr, appName, deviceName string, opts ...RegisterOption) (*RegistrationResult, error) {
	return registerPoll(ctx, newInsecureBridgeHTTPClient(), addr, appName, deviceName, opts)
}

// Register is a convenience wrapper around the package-level Register that
// reuses the Client's configured address and HTTP client, and calls
// c.SetApplicationKey on success.
func (c *Client) Register(ctx context.Context, appName, deviceName string, opts ...RegisterOption) (*RegistrationResult, error) {
	result, err := registerPoll(ctx, c.httpClient, c.addr, appName, deviceName, opts)
	if err != nil {
		return nil, err
	}
	c.SetApplicationKey(result.Username)
	return result, nil
}

// registerPoll is the shared polling loop behind Register and
// Client.Register.
func registerPoll(ctx context.Context, hc *http.Client, addr, appName, deviceName string, opts []RegisterOption) (*RegistrationResult, error) {
	cfg := registerConfig{timeout: defaultRegisterTimeout, interval: defaultRegisterInterval}
	for _, opt := range opts {
		opt(&cfg)
	}
	if cfg.interval <= 0 {
		return nil, fmt.Errorf("huesdk: register interval must be positive, got %s", cfg.interval)
	}

	ctx, cancel := context.WithTimeout(ctx, cfg.timeout)
	defer cancel()

	ticker := time.NewTicker(cfg.interval)
	defer ticker.Stop()

	for {
		result, err := RegisterOnce(ctx, hc, addr, appName, deviceName)
		if err == nil {
			return result, nil
		}
		if !IsLinkButtonNotPressed(err) {
			return nil, err
		}

		select {
		case <-ctx.Done():
			if ctx.Err() == context.Canceled {
				return nil, fmt.Errorf("huesdk: registration canceled waiting for link button: %w", ctx.Err())
			}
			return nil, fmt.Errorf("huesdk: registration timed out waiting for link button: %w", err)
		case <-ticker.C:
		}
	}
}
