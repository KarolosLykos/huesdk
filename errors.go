package huesdk

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
)

// linkButtonNotPressed is the legacy numeric error type the bridge returns
// from the /api registration endpoint when the link button has not been
// pressed yet.
const linkButtonNotPressed = 101

// ErrNotFound is returned when a requested resource does not exist on
// the bridge. Confirmed live against a real bridge: a GET on a
// syntactically valid but nonexistent resource ID returns HTTP 404 with
// an error envelope ({"errors":[{"description":"Not Found"}]}, no "data"
// field at all), not the 2xx-with-empty-data response this package
// originally assumed — decodeEnvelope detects the 404 case; each GetX
// method's own empty-data check remains as a second detection path for
// endpoints that do respond with a 2xx/empty-data shape instead.
var ErrNotFound = errors.New("huesdk: resource not found")

// APIError represents an error returned by the bridge itself, either from
// the CLIP v2 resource API's error envelope or from the legacy /api
// registration endpoint.
type APIError struct {
	// Description is the bridge-supplied human-readable message.
	Description string
	// Type is the legacy numeric error code from the /api registration
	// endpoint (e.g. 101 for "link button not pressed"). It is 0 for
	// errors reported by the CLIP v2 resource API, which does not use
	// numeric codes.
	Type int
	// StatusCode is the HTTP status code of the response, or 0 if the
	// error was reported inside a 2xx envelope.
	StatusCode int
}

func (e *APIError) Error() string {
	if e.Description == "" {
		return fmt.Sprintf("huesdk: bridge returned status %d", e.StatusCode)
	}
	return fmt.Sprintf("huesdk: %s", e.Description)
}

// IsLinkButtonNotPressed reports whether err represents the bridge's
// "link button not pressed" registration error. Callers driving their own
// registration polling loop can use this to distinguish "keep retrying"
// from a genuine failure.
func IsLinkButtonNotPressed(err error) bool {
	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		return false
	}
	return apiErr.Type == linkButtonNotPressed
}

// envelope is the generic CLIP v2 resource API response wrapper:
//
//	{"errors": [{"description": "..."}], "data": [...]}
type envelope[T any] struct {
	Errors []struct {
		Description string `json:"description"`
	} `json:"errors"`
	Data []T `json:"data"`
}

// decodeEnvelope reads and decodes r into an envelope[T]. It returns a
// wrapped *APIError when the envelope's errors array is non-empty, and a
// wrapped decoding error if the body is not valid JSON.
func decodeEnvelope[T any](r io.Reader, statusCode int) (envelope[T], error) {
	var env envelope[T]
	if err := json.NewDecoder(r).Decode(&env); err != nil {
		if statusCode < 200 || statusCode >= 300 {
			return envelope[T]{}, fmt.Errorf("huesdk: decode response: %w", &APIError{StatusCode: statusCode})
		}
		return envelope[T]{}, fmt.Errorf("huesdk: decode response: %w", err)
	}
	if len(env.Errors) > 0 {
		apiErr := &APIError{
			Description: env.Errors[0].Description,
			StatusCode:  statusCode,
		}
		if statusCode == http.StatusNotFound {
			return envelope[T]{}, fmt.Errorf("huesdk: bridge error: %w: %w", ErrNotFound, apiErr)
		}
		return envelope[T]{}, fmt.Errorf("huesdk: bridge error: %w", apiErr)
	}
	return env, nil
}
