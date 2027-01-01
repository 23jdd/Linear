//go:build js && wasm

package fetch

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strings"
	"time"

	ui "github.com/23jdd/Linear"
)

// CredentialMode controls whether the browser includes cookies and credentials.
type CredentialMode string

const (
	Omit       CredentialMode = "omit"
	SameOrigin CredentialMode = "same-origin"
	Include    CredentialMode = "include"
)

// RequestMode controls browser cross-origin request handling.
type RequestMode string

const (
	CORS           RequestMode = "cors"
	NoCORS         RequestMode = "no-cors"
	ModeSameOrigin RequestMode = "same-origin"
)

type bodyKind uint8

const (
	noBody bodyKind = iota
	jsonBody
	textBody
	bytesBody
	formBody
)

type pair struct{ key, value string }

type formField struct {
	key, text string
	file      *ui.File
}

// Request is a reusable browser Fetch API builder. Send and SendAsync snapshot
// its configuration. Do not modify one builder concurrently across goroutines.
type Request struct {
	method, url string
	headers     map[string]string
	query       []pair
	credentials CredentialMode
	mode        RequestMode
	bodyKind    bodyKind
	body        []byte
	form        []formField
	bodyErr     error
	timeout     time.Duration
	ctx         context.Context
	onSuccess   func(*Response)
	onError     func(error)
	onFinally   func()
}

// New creates an HTTP request builder. Relative URLs resolve against the page.
// No network operation occurs until Send or SendAsync.
func New(method, url string) *Request {
	return &Request{method: strings.ToUpper(method), url: url, headers: make(map[string]string)}
}

// Get creates a GET request.
func Get(url string) *Request { return New("GET", url) }

// Post creates a POST request.
func Post(url string) *Request { return New("POST", url) }

// Put creates a PUT request.
func Put(url string) *Request { return New("PUT", url) }

// Patch creates a PATCH request.
func Patch(url string) *Request { return New("PATCH", url) }

// Delete creates a DELETE request.
func Delete(url string) *Request { return New("DELETE", url) }

// Head creates a HEAD request.
func Head(url string) *Request { return New("HEAD", url) }

// Options creates an OPTIONS request.
func Options(url string) *Request { return New("OPTIONS", url) }

// Header sets a request header, replacing its previous value case-insensitively.
// Browser security restrictions on forbidden headers still apply.
func (r *Request) Header(key, value string) *Request {
	if r.headers == nil {
		r.headers = make(map[string]string)
	}
	r.headers[strings.ToLower(key)] = value
	return r
}

// Query appends a URL query parameter, preserving existing and repeated keys.
func (r *Request) Query(key, value string) *Request {
	r.query = append(r.query, pair{key, value})
	return r
}

// Bearer sets the Authorization header to a Bearer token.
func (r *Request) Bearer(token string) *Request { return r.Header("Authorization", "Bearer "+token) }

// Credentials sets the Fetch credentials mode. The browser default is same-origin.
func (r *Request) Credentials(mode CredentialMode) *Request { r.credentials = mode; return r }

// Mode sets the Fetch request mode. The browser enforces CORS restrictions.
func (r *Request) Mode(mode RequestMode) *Request { r.mode = mode; return r }

// Timeout sets a total timeout for the request and response body. Non-positive
// durations disable the additional timeout.
func (r *Request) Timeout(duration time.Duration) *Request { r.timeout = duration; return r }

// Context sets a cancellation context. Nil means context.Background().
func (r *Request) Context(ctx context.Context) *Request { r.ctx = ctx; return r }

func (r *Request) resetBody(kind bodyKind) {
	r.bodyKind, r.body, r.form, r.bodyErr = kind, nil, nil, nil
}

// JSON replaces the request body with encoded JSON. Encoding errors are returned
// by Send or reported to OnError by SendAsync.
func (r *Request) JSON(data any) *Request {
	r.resetBody(jsonBody)
	r.body, r.bodyErr = json.Marshal(data)
	return r
}

// Text replaces the request body with a UTF-8 string.
func (r *Request) Text(text string) *Request {
	r.resetBody(textBody)
	r.body = []byte(text)
	return r
}

// Bytes replaces the request body with a copy of the binary data.
func (r *Request) Bytes(data []byte) *Request {
	r.resetBody(bytesBody)
	r.body = slices.Clone(data)
	return r
}

func (r *Request) ensureForm() {
	if r.bodyKind != formBody {
		r.resetBody(formBody)
	}
}

// Form appends a text field to a multipart/form-data body. It replaces a JSON,
// Text or Bytes body, but accumulates with subsequent Form and FormFile calls.
func (r *Request) Form(key, value string) *Request {
	r.ensureForm()
	r.form = append(r.form, formField{key: key, text: value})
	return r
}

// FormFile appends files from Linear's FileUpload, OpenFileDialog or OnDropFiles.
// It uploads the original browser File objects without copying them into Go.
func (r *Request) FormFile(key string, files ...ui.File) *Request {
	if len(files) == 0 {
		return r
	}
	r.ensureForm()
	for _, f := range files {
		v := f.JSValue()
		if v.IsUndefined() || v.IsNull() {
			r.bodyErr = fmt.Errorf("invalid file for form field %q", key)
			continue
		}
		file := f
		r.form = append(r.form, formField{key: key, file: &file})
	}
	return r
}

// OnSuccess sets the asynchronous callback for successful (2xx) responses.
func (r *Request) OnSuccess(fn func(*Response)) *Request { r.onSuccess = fn; return r }

// OnError sets the asynchronous callback for request, network, HTTP and cancellation errors.
func (r *Request) OnError(fn func(error)) *Request { r.onError = fn; return r }

// OnFinally sets a callback that runs once after OnSuccess or OnError.
func (r *Request) OnFinally(fn func()) *Request { r.onFinally = fn; return r }

func (r *Request) snapshot() Request {
	copy := *r
	copy.headers = maps.Clone(r.headers)
	copy.query = slices.Clone(r.query)
	copy.body = slices.Clone(r.body)
	copy.form = slices.Clone(r.form)
	return copy
}

func (r *Request) requestContext() (context.Context, context.CancelFunc) {
	ctx := r.ctx
	if ctx == nil {
		ctx = context.Background()
	}
	if r.timeout > 0 {
		return context.WithTimeout(ctx, r.timeout)
	}
	return context.WithCancel(ctx)
}

// Send waits for the response in the calling goroutine. On Go WASM, do not
// block a browser event callback; use SendAsync or a goroutine instead.
// Non-2xx responses return both a Response and *HTTPError.
func (r *Request) Send() (*Response, error) {
	snapshot := r.snapshot()
	ctx, cancel := snapshot.requestContext()
	defer cancel()
	return snapshot.execute(ctx)
}

// Task represents an asynchronous request, cancellable via AbortController.
type Task struct {
	cancel context.CancelFunc
	done   chan struct{}
}

// Cancel cancels an in-flight request. It is safe to call repeatedly.
func (t *Task) Cancel() { t.cancel() }

// Done closes after all asynchronous callbacks have completed.
func (t *Task) Done() <-chan struct{} { return t.done }

// SendAsync starts a request without blocking the browser. The callbacks run
// in a Go goroutine and may update Linear widgets directly.
func (r *Request) SendAsync() *Task {
	snapshot := r.snapshot()
	ctx, cancel := snapshot.requestContext()
	task := &Task{cancel: cancel, done: make(chan struct{})}
	go func() {
		defer close(task.done)
		defer cancel()
		if snapshot.onFinally != nil {
			defer snapshot.onFinally()
		}
		resp, err := snapshot.execute(ctx)
		if err != nil {
			if snapshot.onError != nil {
				snapshot.onError(err)
			}
		} else if snapshot.onSuccess != nil {
			snapshot.onSuccess(resp)
		}
	}()
	return task
}

// SendJSON sends a configured request and decodes its JSON response into T.
// Like Send it must run outside browser event callbacks.
func SendJSON[T any](r *Request) (T, error) {
	var result T
	resp, err := r.Send()
	if err != nil {
		return result, err
	}
	err = resp.JSON(&result)
	return result, err
}

// GetJSON sends a GET request and decodes the JSON response into T.
func GetJSON[T any](url string) (T, error) { return SendJSON[T](Get(url)) }

// PostJSON sends a JSON POST request and decodes the JSON response into T.
func PostJSON[T any](url string, data any) (T, error) { return SendJSON[T](Post(url).JSON(data)) }

// PutJSON sends a JSON PUT request and decodes the JSON response into T.
func PutJSON[T any](url string, data any) (T, error) { return SendJSON[T](Put(url).JSON(data)) }

// PatchJSON sends a JSON PATCH request and decodes the JSON response into T.
func PatchJSON[T any](url string, data any) (T, error) { return SendJSON[T](Patch(url).JSON(data)) }
