//go:build js && wasm

package ui

import (
	"fmt"
	"syscall/js"

	"github.com/23jdd/dom"
)

var printCleanup func()

// Print opens the browser's print dialog. With no components it prints the
// current page; with components it prints a snapshot of just those widgets.
// The user must confirm printing or saving a PDF in the browser dialog.
func Print(components ...Component) error {
	if js.Global().Get("print").Type() != js.TypeFunction {
		return fmt.Errorf("browser printing is unavailable")
	}
	if printCleanup != nil {
		printCleanup()
	}
	if len(components) == 0 {
		_, err := jsOperation(func() js.Value { return js.Global().Call("print") })
		return err
	}
	installTheme()
	body := dom.Body()
	root := div("lu-print-document", "lu-root")
	for _, component := range components {
		if component != nil {
			original := component.element().JSValue()
			copy := original.Call("cloneNode", true)
			copyPrintState(original, copy)
			root.Children(dom.Wrap(copy))
		}
	}
	if !root.JSValue().Get("childElementCount").Truthy() {
		return fmt.Errorf("no components to print")
	}
	body.Children(root)
	body.Attr("data-linear-print", "")
	var cancel dom.CancelFunc
	cleanup := func() {
		if cancel != nil {
			cancel()
			cancel = nil
		}
		root.Remove()
		body.RemoveAttr("data-linear-print")
		printCleanup = nil
	}
	printCleanup = cleanup
	cancel = dom.Wrap(js.Global()).Listen("afterprint", func(dom.Event) { cleanup() })
	_, err := jsOperation(func() js.Value { return js.Global().Call("print") })
	if err != nil {
		cleanup()
	}
	return err
}

// Keep live form values and canvas pixels in the print snapshot. No Go/DOM
// event listeners are cloned, and the original components are not reparented.
func copyPrintState(original, clone js.Value) {
	switch original.Get("tagName").String() {
	case "INPUT":
		// File input values cannot be assigned by scripts.
		if original.Get("type").String() != "file" {
			clone.Set("value", original.Get("value"))
		}
		clone.Set("checked", original.Get("checked"))
	case "TEXTAREA":
		clone.Set("value", original.Get("value"))
	case "OPTION":
		clone.Set("selected", original.Get("selected"))
	case "CANVAS":
		ctx := clone.Call("getContext", "2d")
		if !ctx.IsNull() {
			_, _ = jsOperation(func() js.Value { return ctx.Call("drawImage", original, 0, 0) })
		}
	}
	children := original.Get("children")
	copies := clone.Get("children")
	for i := range children.Length() {
		copyPrintState(children.Index(i), copies.Index(i))
	}
}
