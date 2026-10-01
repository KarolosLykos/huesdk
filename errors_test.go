package huesdk

import (
	"errors"
	"net/http"
	"strings"
	"testing"
)

func TestAPIError_Error(t *testing.T) {
	tests := []struct {
		name string
		err  *APIError
		want string
	}{
		{
			name: "with description",
			err:  &APIError{Description: "link button not pressed"},
			want: "huesdk: link button not pressed",
		},
		{
			name: "without description",
			err:  &APIError{StatusCode: 500},
			want: "huesdk: bridge returned status 500",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.err.Error(); got != tt.want {
				t.Errorf("Error() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestIsLinkButtonNotPressed(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want bool
	}{
		{
			name: "matching error",
			err:  &APIError{Type: linkButtonNotPressed, Description: "link button not pressed"},
			want: true,
		},
		{
			name: "different api error type",
			err:  &APIError{Type: 1, Description: "unauthorized"},
			want: false,
		},
		{
			name: "wrapped matching error",
			err:  errWrap(&APIError{Type: linkButtonNotPressed}),
			want: true,
		},
		{
			name: "unrelated error",
			err:  errors.New("boom"),
			want: false,
		},
		{
			name: "nil error",
			err:  nil,
			want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := IsLinkButtonNotPressed(tt.err); got != tt.want {
				t.Errorf("IsLinkButtonNotPressed() = %v, want %v", got, tt.want)
			}
		})
	}
}

func errWrap(err error) error {
	return errors.Join(errors.New("context"), err)
}

func TestDecodeEnvelope_Success(t *testing.T) {
	body := `{"errors":[],"data":[{"id":"1"},{"id":"2"}]}`

	env, err := decodeEnvelope[struct {
		ID string `json:"id"`
	}](strings.NewReader(body), 200)
	if err != nil {
		t.Fatalf("decodeEnvelope() error = %v", err)
	}
	if len(env.Data) != 2 {
		t.Fatalf("len(env.Data) = %d, want 2", len(env.Data))
	}
	if env.Data[0].ID != "1" || env.Data[1].ID != "2" {
		t.Errorf("env.Data = %+v, unexpected values", env.Data)
	}
}

func TestDecodeEnvelope_BridgeError(t *testing.T) {
	body := `{"errors":[{"description":"something went wrong"}],"data":[]}`

	_, err := decodeEnvelope[struct{}](strings.NewReader(body), 200)
	if err == nil {
		t.Fatal("decodeEnvelope() error = nil, want error")
	}

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("errors.As() failed to unwrap *APIError from %v", err)
	}
	if apiErr.Description != "something went wrong" {
		t.Errorf("apiErr.Description = %q, want %q", apiErr.Description, "something went wrong")
	}
}

func TestDecodeEnvelope_404IsErrNotFound(t *testing.T) {
	// Confirmed live against a real bridge: GET on a nonexistent
	// resource returns this exact shape (404, an errors array, no
	// "data" field at all) — not a 2xx with empty data, which is what
	// this package originally assumed.
	body := `{"errors":[{"description":"Not Found"}]}`

	_, err := decodeEnvelope[struct{}](strings.NewReader(body), http.StatusNotFound)
	if err == nil {
		t.Fatal("decodeEnvelope() error = nil, want error")
	}
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("errors.Is(err, ErrNotFound) = false for %v, want true", err)
	}

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("errors.As() failed to unwrap *APIError from %v", err)
	}
	if apiErr.StatusCode != http.StatusNotFound {
		t.Errorf("apiErr.StatusCode = %d, want %d", apiErr.StatusCode, http.StatusNotFound)
	}
}

func TestDecodeEnvelope_NonNotFoundErrorStaysPlainAPIError(t *testing.T) {
	body := `{"errors":[{"description":"something went wrong"}],"data":[]}`

	_, err := decodeEnvelope[struct{}](strings.NewReader(body), http.StatusBadRequest)
	if errors.Is(err, ErrNotFound) {
		t.Errorf("errors.Is(err, ErrNotFound) = true for a non-404 error, want false: %v", err)
	}
}

func TestDecodeEnvelope_MalformedJSON(t *testing.T) {
	_, err := decodeEnvelope[struct{}](strings.NewReader("not json"), 200)
	if err == nil {
		t.Fatal("decodeEnvelope() error = nil, want error")
	}

	var apiErr *APIError
	if errors.As(err, &apiErr) {
		t.Fatal("errors.As() unexpectedly matched *APIError for malformed JSON")
	}
}

func TestDecodeEnvelope_MalformedJSONWithNon2xxStatus(t *testing.T) {
	_, err := decodeEnvelope[struct{}](strings.NewReader("<html>gateway error</html>"), 502)
	if err == nil {
		t.Fatal("decodeEnvelope() error = nil, want error")
	}

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("errors.As() found no *APIError in %v, want the status code preserved", err)
	}
	if apiErr.StatusCode != 502 {
		t.Errorf("apiErr.StatusCode = %d, want 502", apiErr.StatusCode)
	}
}
