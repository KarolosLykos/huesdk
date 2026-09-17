package huesdk

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// defaultTimeout is the request timeout used by the default HTTP client
// returned by New.
const defaultTimeout = 10 * time.Second

// Client is a Hue Bridge API client bound to a single bridge address. The
// zero value is not usable; construct one with New.
type Client struct {
	addr       string
	appKey     string
	httpClient *http.Client
}

// Option configures a Client constructed via New.
type Option func(*Client)

// WithHTTPClient overrides the default HTTP client used for requests to
// the bridge. The supplied client is used as-is, including its Transport,
// which lets advanced callers opt into strict TLS certificate verification
// instead of the default that skips it for the local bridge connection.
func WithHTTPClient(hc *http.Client) Option {
	return func(c *Client) {
		c.httpClient = hc
	}
}

// WithApplicationKey sets the hue-application-key header value sent with
// every request. Equivalent to calling SetApplicationKey after New.
func WithApplicationKey(key string) Option {
	return func(c *Client) {
		c.appKey = key
	}
}

// New creates a Client for the bridge at addr (an IP address or hostname,
// without a scheme).
//
// By default, the returned Client skips TLS certificate verification for
// requests to addr. Hue bridges present a certificate that does not
// validate against their LAN IP address under normal Go TLS verification;
// see the package documentation's Security section for details and how to
// opt into stricter verification via WithHTTPClient.
func New(addr string, opts ...Option) *Client {
	c := &Client{
		addr:       addr,
		httpClient: newInsecureBridgeHTTPClient(),
	}
	for _, opt := range opts {
		opt(c)
	}
	return c
}

// newInsecureBridgeHTTPClient returns the default *http.Client used for
// requests to a bridge's local HTTPS endpoint, which skips TLS
// certificate verification. See the package documentation's Security
// section for why this is the default and how to override it.
func newInsecureBridgeHTTPClient() *http.Client {
	return &http.Client{
		Timeout: defaultTimeout,
		Transport: &http.Transport{
			TLSClientConfig: &tls.Config{InsecureSkipVerify: true}, //nolint:gosec // bridge cert does not validate against its LAN IP; see package docs.
		},
	}
}

// SetApplicationKey updates the application key sent as the
// hue-application-key header on subsequent requests. Call this after a
// successful Register.
func (c *Client) SetApplicationKey(key string) {
	c.appKey = key
}

// baseURL returns the https://<addr> root used to build resource URLs.
func (c *Client) baseURL() string {
	return "https://" + c.addr
}

// doJSON performs an HTTP request against the bridge and decodes the CLIP
// v2 response envelope into out. body, if non-nil, is marshaled as the
// JSON request body. It returns a wrapped *APIError if the bridge reports
// an error, and a wrapped decoding error for malformed responses.
func doJSON[T any](ctx context.Context, c *Client, method, path string, body any) (envelope[T], error) {
	var reqBody io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return envelope[T]{}, fmt.Errorf("huesdk: encode request body: %w", err)
		}
		reqBody = bytes.NewReader(b)
	}

	req, err := http.NewRequestWithContext(ctx, method, c.baseURL()+path, reqBody)
	if err != nil {
		return envelope[T]{}, fmt.Errorf("huesdk: build request: %w", err)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if c.appKey != "" {
		req.Header.Set("hue-application-key", c.appKey)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return envelope[T]{}, fmt.Errorf("huesdk: request %s %s: %w", method, path, err)
	}
	defer resp.Body.Close()

	env, err := decodeEnvelope[T](resp.Body, resp.StatusCode)
	if err != nil {
		return envelope[T]{}, err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return envelope[T]{}, fmt.Errorf("huesdk: request %s %s: %w", method, path, &APIError{StatusCode: resp.StatusCode})
	}
	return env, nil
}

// mutate performs a POST/PUT/DELETE request against path and returns the
// first ResourceRef from the response envelope's data array. CLIP v2
// mutation endpoints return only resource identifiers, never full
// resource state, regardless of the request body's shape.
func mutate(ctx context.Context, c *Client, method, path string, body any) (ResourceRef, error) {
	env, err := doJSON[ResourceRef](ctx, c, method, path, body)
	if err != nil {
		return ResourceRef{}, err
	}
	if len(env.Data) == 0 {
		return ResourceRef{}, fmt.Errorf("huesdk: %s %s: %w", method, path, &APIError{})
	}
	return env.Data[0], nil
}
