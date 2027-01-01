//go:build js && wasm

package fetch

import (
	"context"
	"encoding/base64"
	"errors"
	"reflect"
	"strings"
	"syscall/js"
	"testing"
	"time"

	ui "github.com/23jdd/Linear"
)

const endpoint = "/__fetch_test__/"

type testUser struct {
	Name string `json:"name"`
}

type echo struct {
	Method, Authorization, ContentType, Body string
	Query                                    [][]string
	Form                                     []struct{ Key, Value, File, Type string }
}

func TestFetchJSON(t *testing.T) {
	user, err := GetJSON[testUser](endpoint + "json")
	if err != nil || user.Name != "Tom" {
		t.Fatalf("GET: %+v %v", user, err)
	}
	for _, send := range []func(string, any) (testUser, error){PostJSON[testUser], PutJSON[testUser], PatchJSON[testUser]} {
		user, err := send(endpoint+"json", testUser{"中文🙂"})
		if err != nil || user.Name != "中文🙂" {
			t.Fatalf("JSON: %+v %v", user, err)
		}
	}
	resp, err := Get(endpoint + "redirect").Send()
	if err != nil || !resp.Redirected || !strings.HasSuffix(resp.URL, "/json") || resp.Header("X-Test-Header") != "linear" {
		t.Fatalf("redirect: %+v %v", resp, err)
	}
	resp, err = Get(endpoint + "empty").Send()
	if err != nil || resp.Status != 204 {
		t.Fatalf("204: %+v %v", resp, err)
	}
	if b, _ := resp.Bytes(); len(b) != 0 {
		t.Fatal("204 must have empty body")
	}
}

func TestFetchChain(t *testing.T) {
	result, err := SendJSON[echo](Get(endpoint+"echo?old=yes#hash").
		Bearer("test-token").Header("X-Extra", "value").Query("name", "中文 🙂&+").Query("name", "two").Credentials(Include).Mode(CORS))
	if err != nil {
		t.Fatal(err)
	}
	if result.Method != "GET" || result.Authorization != "Bearer test-token" || !reflect.DeepEqual(result.Query, [][]string{{"old", "yes"}, {"name", "中文 🙂&+"}, {"name", "two"}}) {
		t.Fatalf("chain: %+v", result)
	}
	for _, r := range []*Request{Head(endpoint + "empty"), Delete(endpoint + "empty"), Options(endpoint + "empty"), New("get", endpoint+"empty")} {
		if _, err := r.Send(); err != nil {
			t.Fatal(err)
		}
	}
	result, err = SendJSON[echo](Post(endpoint + "echo").Text("hello 中文"))
	if err != nil || result.Body != base64.StdEncoding.EncodeToString([]byte("hello 中文")) {
		t.Fatalf("text: %+v %v", result, err)
	}
	data := []byte{0, 255, 128, 1}
	req := Post(endpoint + "echo").Bytes(data)
	data[0] = 42
	result, err = SendJSON[echo](req)
	if err != nil || result.Body != "AP+AAQ==" || result.ContentType != "application/octet-stream" {
		t.Fatalf("bytes: %+v %v", result, err)
	}
	result, err = SendJSON[echo](Post(endpoint + "echo").JSON(testUser{"Tom"}))
	if err != nil || result.ContentType != "application/json" || result.Body != base64.StdEncoding.EncodeToString([]byte(`{"name":"Tom"}`)) {
		t.Fatalf("json body: %+v %v", result, err)
	}
}

func TestFetchFormFile(t *testing.T) {
	// Exercise the public OnDropFiles bridge rather than constructing ui.File's
	// private fields. The selected file remains a real browser File object.
	var files []ui.File
	box := ui.Box().ID("fetch-file-test").OnDropFiles(func(f []ui.File) { files = f })
	ui.Mount(box)
	defer box.Remove()
	g := js.Global()
	transfer := g.Get("DataTransfer").New()
	transfer.Get("items").Call("add", g.Get("File").New([]any{"hello 世界"}, "hello.txt", map[string]any{"type": "text/plain"}))
	transfer.Get("items").Call("add", g.Get("File").New([]any{"second"}, "second.txt", map[string]any{"type": "text/plain"}))
	event := g.Get("DragEvent").New("drop", map[string]any{"dataTransfer": transfer, "bubbles": true, "cancelable": true})
	g.Get("document").Call("getElementById", "fetch-file-test").Call("dispatchEvent", event)
	if len(files) != 2 {
		t.Fatalf("file handles: %d", len(files))
	}
	result, err := SendJSON[echo](Post(endpoint+"echo").JSON("replaced").Form("Name", "Tom").Form("Name", "Ana").FormFile("File", files...))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(result.ContentType, "multipart/form-data; boundary=") || len(result.Form) != 4 {
		t.Fatalf("form: %+v", result)
	}
	if result.Form[0].Value != "Tom" || result.Form[1].Value != "Ana" || result.Form[2].File != "hello.txt" || result.Form[2].Value != "hello 世界" || result.Form[3].File != "second.txt" {
		t.Fatalf("multipart fields: %+v", result.Form)
	}
}

func TestFetchErrors(t *testing.T) {
	resp, err := Get(endpoint + "error").Send()
	var httpErr *HTTPError
	if !errors.As(err, &httpErr) || resp == nil || httpErr.Response != resp || httpErr.Status != 404 {
		t.Fatalf("HTTP error: %+v %v", resp, err)
	}
	var detail map[string]string
	if err := resp.JSON(&detail); err != nil || detail["error"] != "not found" {
		t.Fatalf("body: %+v %v", detail, err)
	}
	for _, r := range []*Request{Get(endpoint + "echo").JSON(1), Head(endpoint + "echo").Text("bad"), Post(endpoint + "echo").JSON(make(chan int)), Post(endpoint+"echo").Form("x", "y").Header("Content-Type", "multipart/form-data"), Post(endpoint+"echo").FormFile("file", ui.File{}), Get(endpoint+"echo").Header("bad header", "x"), Get(endpoint + "disconnect")} {
		if _, err := r.Send(); err == nil {
			t.Fatal("expected request error")
		}
	}
	if _, err := GetJSON[testUser]("data:text/plain,not-json"); err == nil {
		t.Fatal("expected decoding error")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := Get(endpoint + "echo").Context(ctx).Send(); !errors.Is(err, context.Canceled) {
		t.Fatalf("pre-cancel: %v", err)
	}
	for _, route := range []string{"slow", "slow-body"} {
		if _, err := Get(endpoint + route).Timeout(75 * time.Millisecond).Send(); !errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("timeout %s: %v", route, err)
		}
	}
}

func TestFetchAsync(t *testing.T) {
	var order []string
	var gotErr error
	request := Get(endpoint + "json").OnSuccess(func(r *Response) {
		order = append(order, "success")
		var u testUser
		gotErr = r.JSON(&u)
		if u.Name != "Tom" {
			t.Errorf("user: %+v", u)
		}
	}).OnError(func(e error) { gotErr = e; order = append(order, "error") }).OnFinally(func() { order = append(order, "finally") })
	task := request.SendAsync()
	request.OnSuccess(nil).OnFinally(nil) // the in-flight request uses a snapshot
	<-task.Done()
	if gotErr != nil || !reflect.DeepEqual(order, []string{"success", "finally"}) {
		t.Fatalf("callbacks: %v %v", order, gotErr)
	}
	order = nil
	gotErr = nil
	task = Get(endpoint + "error").OnSuccess(func(*Response) { order = append(order, "success") }).OnError(func(e error) { order = append(order, "error"); gotErr = e }).OnFinally(func() { order = append(order, "finally") }).SendAsync()
	<-task.Done()
	var httpErr *HTTPError
	if !errors.As(gotErr, &httpErr) || !reflect.DeepEqual(order, []string{"error", "finally"}) {
		t.Fatalf("async failure: %v %v", order, gotErr)
	}
	// Observe the exact native AbortSignal, then cancel while Fetch is in flight.
	g := js.Global()
	original := g.Get("fetch")
	started := make(chan js.Value, 1)
	spy := js.FuncOf(func(_ js.Value, args []js.Value) any {
		started <- args[1].Get("signal")
		return original.Invoke(args[0], args[1])
	})
	g.Set("fetch", spy)
	defer func() { g.Set("fetch", original); spy.Release() }()
	gotErr = nil
	order = nil
	task = Get(endpoint + "slow").OnError(func(e error) { gotErr = e; order = append(order, "error") }).OnFinally(func() { order = append(order, "finally") }).SendAsync()
	signal := <-started
	task.Cancel()
	task.Cancel()
	<-task.Done()
	if !signal.Get("aborted").Bool() || !errors.Is(gotErr, context.Canceled) || !reflect.DeepEqual(order, []string{"error", "finally"}) {
		t.Fatalf("cancel: %v %v", order, gotErr)
	}
}
