//go:build js && wasm

package ui

import (
	"syscall/js"
	"testing"
)

func TestOpenBrowserURL(t *testing.T) {
	window := js.Global()
	original := window.Get("open")
	var called []string
	open := js.FuncOf(func(_ js.Value, args []js.Value) any {
		for _, arg := range args {
			called = append(called, arg.String())
		}
		return nil
	})
	window.Set("open", open)
	defer func() {
		window.Set("open", original)
		open.Release()
	}()
	Open("/docs")
	want := window.Get("location").Get("origin").String() + "/docs"
	if len(called) != 3 || called[0] != want || called[1] != "_blank" || called[2] != "noopener,noreferrer" {
		t.Fatalf("unexpected window.open arguments: %v", called)
	}
}

func TestDownLoadBrowserURL(t *testing.T) {
	prototype := js.Global().Get("HTMLAnchorElement").Get("prototype")
	original := prototype.Get("click")
	var anchor js.Value
	var attached bool
	click := js.FuncOf(func(this js.Value, _ []js.Value) any {
		anchor = this
		attached = this.Get("isConnected").Bool()
		return nil
	})
	prototype.Set("click", click)
	defer func() {
		prototype.Set("click", original)
		click.Release()
	}()
	DownLoad("/files/report.pdf")
	want := js.Global().Get("location").Get("origin").String() + "/files/report.pdf"
	if !attached || anchor.IsUndefined() || anchor.Get("href").String() != want ||
		!anchor.Call("hasAttribute", "download").Bool() || anchor.Get("target").String() != "" || anchor.Get("isConnected").Bool() {
		t.Fatal("expected a temporary same-origin download anchor")
	}
	DownLoad("https://example.invalid/report.pdf")
	if !attached || anchor.Get("target").String() != "_blank" || anchor.Get("rel").String() != "noopener noreferrer" || anchor.Get("isConnected").Bool() {
		t.Fatal("cross-origin fallback must preserve the application tab")
	}
}

func TestBrowserURLRejectsUnsafeSchemes(t *testing.T) {
	for _, tc := range []struct {
		name string
		call func()
	}{
		{"open javascript", func() { Open("javascript:alert(1)") }},
		{"download javascript", func() { DownLoad("javascript:alert(1)") }},
		{"download mailto", func() { DownLoad("mailto:user@example.com") }},
		{"empty open", func() { Open("") }},
		{"empty download", func() { DownLoad("") }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Error("expected URL rejection")
				}
			}()
			tc.call()
		})
	}
}
