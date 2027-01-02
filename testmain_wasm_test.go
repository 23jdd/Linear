//go:build js && wasm

package ui

import (
	"os"
	"syscall/js"
	"testing"
	"time"

	"github.com/23jdd/dom"
)

func TestMain(m *testing.M) {
	code := m.Run()
	// These observers are application-scoped. Unlike Run, a test binary
	// terminates, so no browser callback may remain registered on exit.
	installed := !sharedResizeObserver.IsUndefined()
	if installed {
		sharedResizeMutation.Call("disconnect")
		sharedResizeObserver.Call("disconnect")
		if !resizeFrameRequest.IsUndefined() {
			js.Global().Call("cancelAnimationFrame", resizeFrameRequest)
			resizeFrameRequest = js.Undefined()
		}
		stopSizeObservation(js.Global().Get("document").Get("documentElement"))
		sharedResizePending.Call("clear")
	}
	for _, cancel := range mountedCancel {
		cancel()
	}
	mountedCancel = nil
	for len(shortcutBindings) > 0 {
		shortcutBindings[len(shortcutBindings)-1].Close()
	}
	stopEditTree(dom.Body(), true)
	dom.Body().Dispose()
	// The last test can finish within a browser callback that resumed Go.
	// Allow that JavaScript call stack to unwind before exiting WASM.
	time.Sleep(time.Millisecond)
	if installed {
		sharedResizeCallback.Release()
		sharedResizeMutationCallback.Release()
		sharedResizeFrameCallback.Release()
	}
	os.Exit(code)
}
