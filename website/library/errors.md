# Errors

Bridge-reported errors are returned as `*huesdk.APIError`, which you can
match with `errors.As`:

```go
_, err := client.GetLight(ctx, "missing-id")
if errors.Is(err, huesdk.ErrNotFound) {
	// no such resource
}

var apiErr *huesdk.APIError
if errors.As(err, &apiErr) {
	fmt.Println(apiErr.Description)
}
```

During registration, use `huesdk.IsLinkButtonNotPressed(err)` to detect
the specific "please press the link button" error.
