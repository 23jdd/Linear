//go:build js && wasm

package ui

import (
	"fmt"
	"syscall/js"
)

// Clipboard exposes the browser's asynchronous text clipboard. Invoke read
// and write from a user gesture; availability and permissions are browser-owned.
var Clipboard ClipboardService

type ClipboardService struct{}

func clipboardObject() (js.Value, error) {
	v, err := jsOperation(func() js.Value {
		return js.Global().Get("Reflect").Call("get", js.Global().Get("navigator"), "clipboard")
	})
	if err == nil && (v.IsUndefined() || v.IsNull()) {
		err = fmt.Errorf("clipboard is not available")
	}
	return v, err
}

// Supported reports whether navigator.clipboard exposes both text operations.
func (ClipboardService) Supported() bool {
	v, err := clipboardObject()
	return err == nil && v.Get("readText").Type() == js.TypeFunction && v.Get("writeText").Type() == js.TypeFunction
}

// WriteText writes text asynchronously. The optional callback receives nil on
// success or a permission/API error. The browser call starts immediately.
func (ClipboardService) WriteText(text string, done ...func(error)) {
	finish := func(err error) {
		if len(done) != 0 && done[0] != nil {
			done[0](err)
		}
	}
	v, err := clipboardObject()
	if err != nil {
		finish(err)
		return
	}
	if v.Get("writeText").Type() != js.TypeFunction {
		finish(fmt.Errorf("clipboard writeText is not available"))
		return
	}
	p, err := jsOperation(func() js.Value { return v.Call("writeText", text) })
	if err != nil {
		finish(err)
		return
	}
	pending := pickerPromise(p)
	go func() { finish((<-pending).err) }()
}

// ReadText reads text asynchronously. Success is called only for a successful
// read, including empty text; the optional failure callback reports errors.
func (ClipboardService) ReadText(success func(string), failure ...func(error)) {
	if success == nil {
		return
	}
	fail := func(err error) {
		if len(failure) != 0 && failure[0] != nil {
			failure[0](err)
		}
	}
	v, err := clipboardObject()
	if err != nil {
		fail(err)
		return
	}
	if v.Get("readText").Type() != js.TypeFunction {
		fail(fmt.Errorf("clipboard readText is not available"))
		return
	}
	p, err := jsOperation(func() js.Value { return v.Call("readText") })
	if err != nil {
		fail(err)
		return
	}
	pending := pickerPromise(p)
	go func() {
		result := <-pending
		if result.err != nil {
			fail(result.err)
		} else {
			success(result.value.String())
		}
	}()
}
