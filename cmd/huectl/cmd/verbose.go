package cmd

import (
	"crypto/tls"
	"fmt"
	"io"
	"net/http"
	"net/http/httputil"
	"os"
	"time"
)

// flagVerbose is a persistent flag: with it set, every HTTP request
// Client() makes against the bridge (list/get/create/update/delete
// calls, and the entertainment-configuration REST handshake) is dumped
// to stderr. It does not cover huectl login's discovery/registration
// requests, which go through huesdk's package-level functions rather
// than a *Client and so can't be given a custom http.Client.
var flagVerbose bool

func init() {
	rootCmd.PersistentFlags().BoolVarP(&flagVerbose, "verbose", "v", false, "print raw HTTP requests and responses to stderr (includes your application key -- don't share this output unredacted)")
}

// defaultClientTimeout matches huesdk's own default (see
// huesdk.newInsecureBridgeHTTPClient), since verboseHTTPClient replaces
// that default entirely rather than wrapping it.
const defaultClientTimeout = 10 * time.Second

// verboseHTTPClient returns an *http.Client that dumps every request
// and response to stderr before/after sending it. It otherwise matches
// huesdk's own default client (TLS verification skipped, since Hue
// bridge certs don't validate against their LAN IP — see the huesdk
// package's Security docs).
func verboseHTTPClient() *http.Client {
	return &http.Client{
		Timeout: defaultClientTimeout,
		Transport: &verboseRoundTripper{
			next: &http.Transport{TLSClientConfig: &tls.Config{InsecureSkipVerify: true}}, //nolint:gosec // matches huesdk's own default for the same reason
			out:  os.Stderr,
		},
	}
}

type verboseRoundTripper struct {
	next http.RoundTripper
	out  io.Writer
}

func (rt *verboseRoundTripper) RoundTrip(req *http.Request) (*http.Response, error) {
	if dump, err := httputil.DumpRequestOut(req, true); err == nil {
		fmt.Fprintf(rt.out, "> %s\n\n", dump)
	}

	resp, err := rt.next.RoundTrip(req)
	if err != nil {
		fmt.Fprintf(rt.out, "! %v\n", err)
		return resp, err
	}

	if dump, err := httputil.DumpResponse(resp, true); err == nil {
		fmt.Fprintf(rt.out, "< %s\n\n", dump)
	}
	return resp, err
}
