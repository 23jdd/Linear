//go:build !js

package desktop

import (
	"bufio"
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/23jdd/Linear/desktop/protocol"
)

type commandBackend struct {
	entries  chan string
	commands chan string
}

func TestWindowPageReconnect(t *testing.T) {
	w := newWindow(nil, WindowOptions{})
	defer w.Close()
	w.pageConnected()
	select {
	case <-w.pageLoaded:
	default:
		t.Fatal("missing page connection signal")
	}
	w.pageDisconnected(100 * time.Millisecond)
	w.pageConnected()
	select {
	case <-w.pageGone:
		t.Fatal("reload closed window")
	case <-time.After(150 * time.Millisecond):
	}
	w.pageDisconnected(20 * time.Millisecond)
	select {
	case <-w.pageGone:
	case <-time.After(time.Second):
		t.Fatal("missing page close signal")
	}
}

type commandHandle struct {
	fakeHandle
	title    string
	commands chan string
}

func (*commandHandle) reloadViaHTTP() {}
func (h *commandHandle) Control(_ context.Context, c protocol.WindowCommand) (WindowState, error) {
	h.commands <- h.title + ":" + c.Action
	return WindowState{Maximized: c.Action == "state"}, nil
}
func (b commandBackend) Run(ctx context.Context, o WindowOptions, entry string, _ bool, ready func(WindowHandle)) error {
	ready(&commandHandle{title: o.Title, commands: b.commands})
	b.entries <- entry
	<-ctx.Done()
	return nil
}

func TestWindowRPCIsolation(t *testing.T) {
	t.Setenv("LINEAR_DEV_ASSETS", "")
	b := commandBackend{make(chan string, 2), make(chan string, 4)}
	app := New(&Options{Assets: testAssets(), Backend: b})
	defer app.Close()
	first, err := app.NewWindow(WindowOptions{Title: "first"})
	if err != nil {
		t.Fatal(err)
	}
	second, err := app.NewWindow(WindowOptions{Title: "second"})
	if err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() { done <- app.Run() }()
	for i := 0; i < 2; i++ {
		select {
		case <-b.entries:
		case <-time.After(5 * time.Second):
			t.Fatal("window startup timeout")
		}
	}
	entry, err := app.Start()
	if err != nil {
		t.Fatal(err)
	}
	u, _ := url.Parse(entry)
	origin := u.Scheme + "://" + u.Host
	jar, _ := cookiejar.New(nil)
	client := &http.Client{Jar: jar, Timeout: 5 * time.Second}
	r, err := client.Get(entry + "?window=" + first.token)
	if err != nil {
		t.Fatal(err)
	}
	r.Body.Close()
	if r.Request.URL.Query().Get("__linear_window") != first.token {
		t.Fatal("window token not handed off")
	}
	call := func(token, requestOrigin string, c protocol.WindowCommand) (protocol.WindowResult, int) {
		t.Helper()
		body, _ := protocol.Encode(c)
		req, _ := http.NewRequest("POST", origin+protocol.WindowPath+token, bytes.NewReader(body))
		req.Header.Set("Origin", requestOrigin)
		req.Header.Set("Content-Type", protocol.ContentType)
		resp, e := client.Do(req)
		if e != nil {
			t.Fatal(e)
		}
		defer resp.Body.Close()
		var result protocol.WindowResult
		if resp.StatusCode == 200 {
			data, _ := io.ReadAll(resp.Body)
			if e = protocol.Decode(data, &result); e != nil {
				t.Fatal(e)
			}
		}
		return result, resp.StatusCode
	}
	r1, status := call(first.token, origin, protocol.WindowCommand{Action: "minimize"})
	if status != 200 || r1.Error != "" {
		t.Fatal(status, r1)
	}
	if got := <-b.commands; got != "first:minimize" {
		t.Fatal(got)
	}
	r2, status := call(second.token, origin, protocol.WindowCommand{Action: "state"})
	if status != 200 || !r2.State.Maximized {
		t.Fatal(status, r2)
	}
	if got := <-b.commands; got != "second:state" {
		t.Fatal(got)
	}
	if _, status = call(strings.Repeat("0", 64), origin, protocol.WindowCommand{Action: "close"}); status != 404 {
		t.Fatal(status)
	}
	if _, status = call(first.token, "http://evil.invalid", protocol.WindowCommand{Action: "close"}); status != 403 {
		t.Fatal(status)
	}
	r1, status = call(first.token, origin, protocol.WindowCommand{Action: "not-a-command"})
	if r1.Error == "" || status != 200 {
		t.Fatal(status, r1)
	}

	// Reload event belongs to the selected window and does not touch another.
	response, err := client.Get(origin + "/__linear/window-events/" + first.token)
	if err != nil {
		t.Fatal(err)
	}
	scanner := bufio.NewScanner(response.Body)
	if !scanner.Scan() || scanner.Text() != ": connected" {
		t.Fatal("missing SSE startup")
	}
	first.Reload()
	gotReload := false
	for scanner.Scan() {
		if scanner.Text() == "event: reload" {
			gotReload = true
			break
		}
	}
	response.Body.Close()
	if !gotReload {
		t.Fatal(fmt.Sprintf("missing reload event: %v", scanner.Err()))
	}
	first.Close()
	second.Close()
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("close timeout")
	}
}
