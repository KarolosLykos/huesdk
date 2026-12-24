package huesdk

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"
)

// The raw resource methods reach any CLIP v2 resource type by its type
// name ("light", "motion", "behavior_instance", ...), passing request and
// response bodies through as JSON instead of typed structs. They're meant
// for generic tooling (command-line clients, MCP servers, debugging) that
// works across all resource types; applications should prefer the typed
// methods, which document each type's fields.
//
// Errors are reported the same way as the typed methods: bridge errors as
// *APIError, a missing resource as ErrNotFound.

var (
	rawTypePattern = regexp.MustCompile(`^[a-z][a-z0-9_]*$`)
	rawIDPattern   = regexp.MustCompile(`^[A-Za-z0-9-]+$`)
)

func rawResourcePath(rtype, id string) (string, error) {
	if !rawTypePattern.MatchString(rtype) {
		return "", fmt.Errorf("huesdk: invalid resource type %q", rtype)
	}
	path := "/clip/v2/resource/" + rtype
	if id != "" {
		if !rawIDPattern.MatchString(id) {
			return "", fmt.Errorf("huesdk: invalid resource id %q", id)
		}
		path += "/" + id
	}
	return path, nil
}

// GetRawResources returns every resource of type rtype as raw JSON objects.
func (c *Client) GetRawResources(ctx context.Context, rtype string) ([]json.RawMessage, error) {
	path, err := rawResourcePath(rtype, "")
	if err != nil {
		return nil, err
	}
	env, err := doJSON[json.RawMessage](ctx, c, http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}
	return env.Data, nil
}

// GetRawResource returns the resource of type rtype with the given ID as a
// raw JSON object. It returns ErrNotFound if no such resource exists.
func (c *Client) GetRawResource(ctx context.Context, rtype, id string) (json.RawMessage, error) {
	path, err := rawResourcePath(rtype, id)
	if err != nil {
		return nil, err
	}
	env, err := doJSON[json.RawMessage](ctx, c, http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}
	if len(env.Data) == 0 {
		return nil, fmt.Errorf("huesdk: %s %q: %w", rtype, id, ErrNotFound)
	}
	return env.Data[0], nil
}

// CreateRawResource creates a resource of type rtype from body, which is
// sent as-is (a json.RawMessage, or any value encoding/json can marshal).
func (c *Client) CreateRawResource(ctx context.Context, rtype string, body any) (ResourceRef, error) {
	path, err := rawResourcePath(rtype, "")
	if err != nil {
		return ResourceRef{}, err
	}
	return mutate(ctx, c, http.MethodPost, path, body)
}

// UpdateRawResource applies body, sent as-is, to the resource of type rtype
// with the given ID.
func (c *Client) UpdateRawResource(ctx context.Context, rtype, id string, body any) (ResourceRef, error) {
	if id == "" {
		return ResourceRef{}, fmt.Errorf("huesdk: update %s: missing resource id", rtype)
	}
	path, err := rawResourcePath(rtype, id)
	if err != nil {
		return ResourceRef{}, err
	}
	return mutate(ctx, c, http.MethodPut, path, body)
}

// DeleteRawResource deletes the resource of type rtype with the given ID.
func (c *Client) DeleteRawResource(ctx context.Context, rtype, id string) (ResourceRef, error) {
	if id == "" {
		return ResourceRef{}, fmt.Errorf("huesdk: delete %s: missing resource id", rtype)
	}
	path, err := rawResourcePath(rtype, id)
	if err != nil {
		return ResourceRef{}, err
	}
	return mutate(ctx, c, http.MethodDelete, path, nil)
}
