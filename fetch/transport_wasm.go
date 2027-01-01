//go:build js && wasm

package fetch

import (
	"context"
	"fmt"
	"strings"
	"syscall/js"
)

// requestInit assembles native URLSearchParams, Headers and FormData objects.
// Let the browser set the multipart boundary rather than synthesizing one.
func (r *Request) requestInit(controller js.Value) (string, js.Value, error) {
	if r.bodyErr != nil {
		return "", js.Undefined(), fmt.Errorf("fetch: request body: %w", r.bodyErr)
	}
	if (r.method == "GET" || r.method == "HEAD") && r.bodyKind != noBody {
		return "", js.Undefined(), fmt.Errorf("fetch: %s requests cannot carry a body", r.method)
	}
	if r.bodyKind == formBody {
		if _, exists := r.headers["content-type"]; exists {
			return "", js.Undefined(), fmt.Errorf("fetch: do not set Content-Type for FormData; the browser supplies the multipart boundary")
		}
	}
	url := r.url
	init, err := browserCall(func() js.Value {
		g := js.Global()
		if len(r.query) > 0 {
			base := g.Get("location").Get("href")
			if doc := g.Get("document"); !doc.IsUndefined() && !doc.IsNull() {
				base = doc.Get("baseURI")
			}
			u := g.Get("URL").New(url, base)
			params := u.Get("searchParams")
			for _, p := range r.query {
				params.Call("append", p.key, p.value)
			}
			url = u.Get("href").String()
		}
		options := g.Get("Object").New()
		options.Set("method", r.method)
		options.Set("signal", controller.Get("signal"))
		headers := g.Get("Headers").New()
		for key, value := range r.headers {
			headers.Call("set", key, value)
		}
		switch r.bodyKind {
		case jsonBody, textBody:
			options.Set("body", string(r.body))
			if r.bodyKind == jsonBody && !headers.Call("has", "content-type").Bool() {
				headers.Call("set", "content-type", "application/json")
			}
		case bytesBody:
			data := g.Get("Uint8Array").New(len(r.body))
			js.CopyBytesToJS(data, r.body)
			options.Set("body", data)
			if !headers.Call("has", "content-type").Bool() {
				headers.Call("set", "content-type", "application/octet-stream")
			}
		case formBody:
			form := g.Get("FormData").New()
			for _, field := range r.form {
				if field.file != nil {
					form.Call("append", field.key, field.file.JSValue())
				} else {
					form.Call("append", field.key, field.text)
				}
			}
			options.Set("body", form)
		}
		options.Set("headers", headers)
		if r.credentials != "" {
			options.Set("credentials", string(r.credentials))
		}
		if r.mode != "" {
			options.Set("mode", string(r.mode))
		}
		return options
	})
	return url, init, err
}

func (r *Request) execute(ctx context.Context) (*Response, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	g := js.Global()
	if g.Get("fetch").Type() != js.TypeFunction || g.Get("AbortController").Type() != js.TypeFunction {
		return nil, fmt.Errorf("fetch: browser Fetch API or AbortController is unavailable")
	}
	controller, err := browserCall(func() js.Value { return g.Get("AbortController").New() })
	if err != nil {
		return nil, err
	}
	url, init, err := r.requestInit(controller)
	if err != nil {
		return nil, err
	}
	stop, watcherDone := make(chan struct{}), make(chan struct{})
	go func() {
		defer close(watcherDone)
		select {
		case <-ctx.Done():
			_, _ = browserCall(func() js.Value { return controller.Call("abort") })
		case <-stop:
		}
	}()
	defer func() { close(stop); <-watcherDone }()
	native, err := awaitCall(func() js.Value { return g.Call("fetch", url, init) })
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	if err != nil {
		return nil, err
	}
	resp := &Response{
		Status: native.Get("status").Int(), StatusText: native.Get("statusText").String(),
		URL: native.Get("url").String(), Redirected: native.Get("redirected").Bool(),
		Headers: make(map[string]string),
	}
	// Headers.entries() includes only the headers exposed by browser CORS rules.
	_, err = browserCall(func() js.Value {
		iter := native.Get("headers").Call("entries")
		for {
			next := iter.Call("next")
			if next.Get("done").Bool() {
				break
			}
			pair := next.Get("value")
			resp.Headers[strings.ToLower(pair.Index(0).String())] = pair.Index(1).String()
		}
		return js.Undefined()
	})
	if err != nil {
		return nil, err
	}
	buffer, err := awaitCall(func() js.Value { return native.Call("arrayBuffer") })
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	if err != nil {
		return nil, err
	}
	_, err = browserCall(func() js.Value {
		view := g.Get("Uint8Array").New(buffer)
		resp.body = make([]byte, view.Length())
		js.CopyBytesToGo(resp.body, view)
		return js.Undefined()
	})
	if err != nil {
		return nil, err
	}
	if !resp.OK() {
		return resp, &HTTPError{Status: resp.Status, Response: resp}
	}
	return resp, nil
}

// browserCall translates synchronous JavaScript exceptions into Go errors,
// while leaving ordinary Go programming panics untouched.
func browserCall(fn func() js.Value) (result js.Value, err error) {
	defer func() {
		if p := recover(); p != nil {
			if exception, ok := p.(js.Error); ok {
				err = browserError(exception.Value)
			} else {
				panic(p)
			}
		}
	}()
	return fn(), nil
}

func browserError(v js.Value) error {
	if v.Type() == js.TypeObject && !v.IsNull() {
		name, message := v.Get("name"), v.Get("message")
		if message.Type() == js.TypeString {
			if name.Type() == js.TypeString && name.String() != "" {
				return fmt.Errorf("fetch: %s: %s", name.String(), message.String())
			}
			return fmt.Errorf("fetch: %s", message.String())
		}
	}
	return fmt.Errorf("fetch: %s", v.String())
}

type promiseResult struct {
	value js.Value
	err   error
}

// awaitCall attaches both Promise handlers before yielding. Its buffered channel
// allows JS callbacks to return immediately, and it releases both js.Funcs on
// fulfillment or rejection. Only a Go goroutine may wait on the result.
func awaitCall(fn func() js.Value) (js.Value, error) {
	promise, err := browserCall(fn)
	if err != nil {
		return js.Undefined(), err
	}
	result := make(chan promiseResult, 1)
	var resolve, reject js.Func
	finish := func(r promiseResult) {
		resolve.Release()
		reject.Release()
		result <- r
	}
	resolve = js.FuncOf(func(_ js.Value, args []js.Value) any {
		finish(promiseResult{value: args[0]})
		return nil
	})
	reject = js.FuncOf(func(_ js.Value, args []js.Value) any {
		finish(promiseResult{err: browserError(args[0])})
		return nil
	})
	if _, err := browserCall(func() js.Value { return promise.Call("then", resolve, reject) }); err != nil {
		resolve.Release()
		reject.Release()
		return js.Undefined(), err
	}
	r := <-result
	return r.value, r.err
}
