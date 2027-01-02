//go:build !js

package desktop

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/23jdd/Linear/desktop/protocol"
)

type TestUser struct {
	ID   int64
	Name string
	Tags []string
}
type TestService struct{}

func (*TestService) Get(ctx context.Context, id int64) (TestUser, error) {
	if ctx.Err() != nil {
		return TestUser{}, ctx.Err()
	}
	if id < 0 {
		return TestUser{}, errors.New("invalid ID")
	}
	return TestUser{id, "Tom", []string{"editor"}}, nil
}
func (*TestService) Panic() { panic("private native stack") }

func testAssets() fstest.MapFS {
	var content bytes.Buffer
	z := gzip.NewWriter(&content)
	_, _ = z.Write([]byte("wasm-test"))
	_ = z.Close()
	return fstest.MapFS{"assets/app.wasm.gz": {Data: content.Bytes()}, "assets/wasm_exec.js": {Data: []byte("// loader")}}
}

func TestDesktopSessionRPCAndResources(t *testing.T) {
	t.Setenv("LINEAR_DEV_ASSETS", "")
	app := New(&Options{Assets: testAssets()})
	defer app.Close()
	if err := app.RegisterService(&TestService{}); err != nil {
		t.Fatal(err)
	}
	if err := app.RegisterService(&TestService{}); err == nil {
		t.Fatal("duplicate service")
	}
	entry, err := app.Start()
	if err != nil {
		t.Fatal(err)
	}
	u, _ := url.Parse(entry)
	origin := u.Scheme + "://" + u.Host
	jar, _ := cookiejar.New(nil)
	client := &http.Client{Jar: jar, Timeout: 5 * time.Second}
	response, err := client.Get(origin + "/app.wasm")
	if err != nil {
		t.Fatal(err)
	}
	response.Body.Close()
	if response.StatusCode != 401 {
		t.Fatalf("unauthenticated: %d", response.StatusCode)
	}
	response, err = client.Get(entry)
	if err != nil {
		t.Fatal(err)
	}
	response.Body.Close()
	if response.StatusCode != 200 || response.Request.URL.Path != "/" {
		t.Fatal("bootstrap", response.StatusCode)
	}
	request, _ := http.NewRequest("GET", origin+"/app.wasm", nil)
	request.Header.Set("Accept-Encoding", "identity")
	response, err = client.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	data, _ := io.ReadAll(response.Body)
	response.Body.Close()
	if string(data) != "wasm-test" || response.Header.Get("Content-Type") != "application/wasm" {
		t.Fatal("compressed assets", string(data))
	}
	sid := protocol.ServiceID("github.com/23jdd/Linear/desktop", "TestService")
	call := func(method string, args ...any) (protocol.Response, int) {
		t.Helper()
		var input protocol.Request
		for _, a := range args {
			d, e := protocol.Encode(a)
			if e != nil {
				t.Fatal(e)
			}
			input.Args = append(input.Args, d)
		}
		body, _ := protocol.Encode(input)
		req, _ := http.NewRequest("POST", origin+protocol.RPCPath+sid+"/"+protocol.MethodID(method), bytes.NewReader(body))
		req.Header.Set("Content-Type", protocol.ContentType)
		req.Header.Set("Origin", origin)
		resp, e := client.Do(req)
		if e != nil {
			t.Fatal(e)
		}
		defer resp.Body.Close()
		var result protocol.Response
		if resp.StatusCode == 200 {
			d, _ := io.ReadAll(resp.Body)
			if e := protocol.Decode(d, &result); e != nil {
				t.Fatal(e)
			}
		}
		return result, resp.StatusCode
	}
	result, code := call("Get", int64(9007199254740993))
	var user TestUser
	if e := protocol.Decode(result.Value, &user); code != 200 || e != nil || user.ID != 9007199254740993 || user.Name != "Tom" {
		t.Fatalf("typed RPC: %+v %d %v", user, code, e)
	}
	result, _ = call("Get", int64(-1))
	if result.Error != "invalid ID" {
		t.Fatal("service error", result)
	}
	result, _ = call("Panic")
	if result.Error != "native service panicked" {
		t.Fatal("panic not contained", result)
	}
	_, code = call("Get")
	if code != 400 {
		t.Fatal("argument validation", code)
	}
	req, _ := http.NewRequest("POST", origin+protocol.RPCPath+sid+"/"+protocol.MethodID("Get"), nil)
	req.Header.Set("Origin", "http://evil.invalid")
	resp, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != 403 {
		t.Fatal("cross-origin mutation")
	}
	resource, err := app.Resources().Bytes("file #1.txt", []byte("0123456789"))
	if err != nil {
		t.Fatal(err)
	}
	req, _ = http.NewRequest("GET", origin+resource.URL, nil)
	req.Header.Set("Range", "bytes=2-5")
	resp, err = client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	data, _ = io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != 206 || string(data) != "2345" {
		t.Fatal("range", resp.StatusCode, string(data))
	}
	app.Resources().Release(resource.ID)
	resp, err = client.Get(origin + resource.URL)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != 404 {
		t.Fatal("resource release")
	}
	var uploaded string
	upload, err := app.Resources().AcceptUpload("upload.txt", 32, func(r io.Reader) error { data, err := io.ReadAll(r); uploaded = string(data); return err })
	if err != nil {
		t.Fatal(err)
	}
	req, _ = http.NewRequest("POST", origin+upload.URL, strings.NewReader("hello"))
	req.Header.Set("Origin", origin)
	resp, err = client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != 204 || uploaded != "hello" {
		t.Fatal("upload", resp.StatusCode, uploaded)
	}
}

type fakeBackend struct{ opened chan WindowHandle }
type fakeHandle struct{}

func (fakeHandle) SetBounds(Bounds) {}
func (fakeHandle) Show()            {}
func (fakeHandle) Hide()            {}
func (fakeHandle) Close()           {}
func (fakeHandle) Reload()          {}
func (b fakeBackend) Run(ctx context.Context, _ WindowOptions, _ string, _ bool, ready func(WindowHandle)) error {
	h := fakeHandle{}
	ready(h)
	b.opened <- h
	<-ctx.Done()
	return nil
}
func TestWindowLifecycle(t *testing.T) {
	t.Setenv("LINEAR_DEV_ASSETS", "")
	backend := fakeBackend{make(chan WindowHandle, 2)}
	app := New(&Options{Assets: testAssets(), Backend: backend})
	w1, _ := app.NewWindow(WindowOptions{Title: "First"})
	w2, _ := app.NewWindow(WindowOptions{Title: "Second"})
	done := make(chan error, 1)
	go func() { done <- app.Run() }()
	for i := 0; i < 2; i++ {
		select {
		case <-backend.opened:
		case <-time.After(5 * time.Second):
			t.Fatal("window not started")
		}
	}
	w1.Close()
	select {
	case <-w1.Done():
	case <-time.After(time.Second):
		t.Fatal("first window not closed")
	}
	select {
	case <-done:
		t.Fatal("app closed before last window")
	default:
	}
	w2.Close()
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("app did not stop")
	}
	if _, err := app.Start(); err == nil {
		t.Fatal("closed app restarted")
	}
}

func TestDevelopmentReload(t *testing.T) {
	dir := t.TempDir()
	for name, data := range map[string]string{"app.wasm": "wasm", "wasm_exec.js": "loader", "revision": "1"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(data), 0644); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("LINEAR_DEV_ASSETS", dir)
	app := New(nil)
	defer app.Close()
	entry, err := app.Start()
	if err != nil {
		t.Fatal(err)
	}
	jar, _ := cookiejar.New(nil)
	client := &http.Client{Jar: jar, Timeout: 5 * time.Second}
	resp, err := client.Get(entry)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	url := resp.Request.URL.Scheme + "://" + resp.Request.URL.Host + "/__linear/reload"
	resp, err = client.Get(url)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	scanner := bufio.NewScanner(resp.Body)
	if !scanner.Scan() || scanner.Text() != ": connected" {
		t.Fatal("reload stream not connected")
	}
	if err := os.WriteFile(filepath.Join(dir, "revision"), []byte("2"), 0644); err != nil {
		t.Fatal(err)
	}
	found := false
	for scanner.Scan() {
		if scanner.Text() == "event: reload" {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("reload event not received", scanner.Err())
	}
}
