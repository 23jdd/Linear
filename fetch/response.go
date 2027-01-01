package fetch

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
)

// Response contains browser-exposed metadata and a buffered response body.
// Body readers may be called multiple times without consuming the response.
type Response struct {
	Status     int
	StatusText string
	Headers    map[string]string // Keys are lower-case HTTP header names.
	URL        string
	Redirected bool
	body       []byte
}

// OK reports whether the status is 2xx.
func (r *Response) OK() bool { return r.Status >= 200 && r.Status < 300 }

// Header returns a response header case-insensitively, or an empty string if
// absent or hidden by the browser's CORS rules.
func (r *Response) Header(key string) string { return r.Headers[strings.ToLower(key)] }

// Text returns the buffered body as a UTF-8 string. Use Bytes for binary data.
func (r *Response) Text() (string, error) { return string(r.body), nil }

// Bytes returns a copy of the buffered response body.
func (r *Response) Bytes() ([]byte, error) { return slices.Clone(r.body), nil }

// JSON decodes the response body into dest, which must be a pointer.
func (r *Response) JSON(dest any) error { return json.Unmarshal(r.body, dest) }

// HTTPError reports a non-2xx response. Its Response includes the server's body
// and headers so applications can inspect detailed error information.
type HTTPError struct {
	Status   int
	Response *Response
}

// Error implements the error interface.
func (e *HTTPError) Error() string {
	if e.Status == 0 {
		return "fetch: HTTP status unavailable (opaque response)"
	}
	if e.Response != nil && e.Response.StatusText != "" {
		return fmt.Sprintf("fetch: HTTP %d %s", e.Status, e.Response.StatusText)
	}
	return fmt.Sprintf("fetch: HTTP %d", e.Status)
}
