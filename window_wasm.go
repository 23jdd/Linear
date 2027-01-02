//go:build js && wasm

package ui

import (
	"syscall/js"

	"github.com/23jdd/dom"
)

// WindowSize returns the browser content viewport (innerWidth/innerHeight)
// in CSS pixels. It excludes browser chrome, not the viewport scrollbars.
func WindowSize() LayoutSize {
	window := js.Global()
	return LayoutSize{Width: numberProperty(window, "innerWidth"), Height: numberProperty(window, "innerHeight")}
}

func WindowWidth() float64  { return WindowSize().Width }
func WindowHeight() float64 { return WindowSize().Height }

// OnWindowResize registers a viewport resize listener. Call the returned
// idempotent function when the listener is no longer needed.
func OnWindowResize(fn func(LayoutSize)) func() {
	if fn == nil {
		return func() {}
	}
	cancel := dom.Wrap(js.Global()).Listen("resize", func(dom.Event) { fn(WindowSize()) })
	return func() { cancel() }
}
