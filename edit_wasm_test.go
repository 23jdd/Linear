//go:build js && wasm

package ui

import (
	"syscall/js"
	"testing"

	"github.com/23jdd/dom"
)

func editTestDispatch(target js.Value, name string, fields map[string]any) {
	// Explicitly set read-only event fields to exercise the Go event bridge
	// without relying on OS-specific IME automation in CI.
	e := js.Global().Get("Event").New(name, map[string]any{"bubbles": true, "cancelable": true})
	for key, value := range fields {
		js.Global().Get("Object").Call("defineProperty", e, key, map[string]any{"value": value})
	}
	target.Call("dispatchEvent", e)
}

func TestNativeEditContext(t *testing.T) {
	if !EditContextSupported() {
		t.Skip("browser lacks EditContext")
	}
	box := Box(Text("visible content")).Edit()
	defer box.Dispose()
	s := box.editor
	if !s.native || !box.node.JSValue().Get("editContext").Equal(s.target) {
		t.Fatal("native EditContext not associated")
	}
	if box.Edit().editor != s {
		t.Fatal("Edit must be idempotent")
	}
	model := "A🙂B"
	box.UpdateText(0, 0, model).UpdateSelection(1, 5)
	if s.target.Get("text").String() != model || s.target.Get("selectionEnd").Int() != 3 {
		t.Fatal("UTF-16 text/selection sync failed")
	}
	var events []InputEvent
	var lifecycle []string
	box.OnInput(func(e InputEvent) {
		events = append(events, e)
		model = model[:e.UpdateStart] + e.Text + model[e.UpdateEnd:]
	}).
		OnCompositionStart(func() { lifecycle = append(lifecycle, "start") }).OnCompositionEnd(func() { lifecycle = append(lifecycle, "end") })
	// Emulate the browser, which updates its context before textupdate.
	update := func(a, b int, text string, selection int) {
		s.target.Call("updateText", a, b, text)
		s.target.Call("updateSelection", selection, selection)
		editTestDispatch(s.target, "textupdate", map[string]any{"updateRangeStart": a, "updateRangeEnd": b, "text": text, "selectionStart": selection, "selectionEnd": selection})
	}
	editTestDispatch(s.target, "compositionstart", nil)
	update(1, 3, "n", 2)
	update(1, 2, "你", 2)
	editTestDispatch(s.target, "compositionend", nil)
	update(2, 2, "🙂", 4)
	update(2, 4, "", 2)
	if model != "A你B" || s.target.Get("text").String() != model || len(events) != 4 {
		t.Fatalf("native update replayed or lost: %q, %+v", model, events)
	}
	if events[0].UpdateStart != 1 || events[0].UpdateEnd != 5 || !events[0].IsComposing || events[1].SelectionStart != 4 || events[2].IsComposing || events[3].UpdateEnd != 8 {
		t.Fatalf("incorrect input events: %+v", events)
	}
	if len(lifecycle) != 2 || lifecycle[0] != "start" || lifecycle[1] != "end" {
		t.Fatalf("composition lifecycle: %v", lifecycle)
	}
	if box.node.GetText() != "visible content" {
		t.Fatal("native editing mutated rendered text")
	}
	box.UpdateText(4, 4, "🙂").UpdateSelection(4, 8)
	if len(events) != 4 {
		t.Fatal("programmatic update must not invoke OnInput")
	}
	// Geometry: the supplementary code point must expand to two UTF-16 rects.
	var gotStart, gotCount int
	callback := js.FuncOf(func(_ js.Value, args []js.Value) any {
		gotStart = args[0].Int()
		gotCount = args[1].Length()
		return nil
	})
	original := s.target.Get("updateCharacterBounds")
	s.target.Set("updateCharacterBounds", callback)
	box.UpdateControlBounds(Rect{1, 2, 100, 20}).UpdateSelectionBounds(Rect{10, 2, 1, 20}).UpdateCharacterBounds(4, []Rect{{10, 2, 12, 20}})
	s.target.Set("updateCharacterBounds", original)
	callback.Release()
	if gotStart != 2 || gotCount != 2 {
		t.Fatalf("character bounds: %d %d", gotStart, gotCount)
	}
	var rangeEvent CharacterBoundsEvent
	box.OnCharacterBoundsUpdate(func(e CharacterBoundsEvent) { rangeEvent = e })
	editTestDispatch(s.target, "characterboundsupdate", map[string]any{"rangeStart": 2, "rangeEnd": 4})
	if rangeEvent != (CharacterBoundsEvent{4, 8}) {
		t.Fatalf("bounds request: %+v", rangeEvent)
	}
	var formats []TextFormat
	box.OnTextFormatUpdate(func(f []TextFormat) { formats = f })
	getFormats := js.FuncOf(func(js.Value, []js.Value) any {
		return []any{map[string]any{"rangeStart": 2, "rangeEnd": 4, "underlineStyle": "solid", "underlineThickness": "thin"}}
	})
	editTestDispatch(s.target, "textformatupdate", map[string]any{"getTextFormats": getFormats})
	getFormats.Release()
	if len(formats) != 1 || formats[0].RangeStart != 4 || formats[0].RangeEnd != 8 {
		t.Fatalf("format conversion: %+v", formats)
	}
	// Paste on the DOM host goes through one manual context update.
	dom.Body().Children(box.node)
	box.Focus()
	transfer := js.Global().Get("DataTransfer").New()
	transfer.Call("setData", "text/plain", "粘贴🙂")
	model = s.text
	editTestDispatch(box.node.JSValue(), "paste", map[string]any{"clipboardData": transfer})
	if model != "A你粘贴🙂B" || s.target.Get("text").String() != model {
		t.Fatalf("paste result: %q", model)
	}
	box.StopEdit().StopEdit()
	if !box.node.JSValue().Get("editContext").IsNull() || len(s.listeners) != 0 || box.editor != nil {
		t.Fatal("StopEdit did not release native context")
	}
	box.Edit()
	if box.editor == s || box.editor.text != "" {
		t.Fatal("Edit must start a fresh context after StopEdit")
	}
	box.Remove()
}

func TestFallbackEditContext(t *testing.T) {
	window := js.Global()
	original := window.Get("EditContext")
	window.Set("EditContext", js.Undefined())
	defer window.Set("EditContext", original)
	box := Box(Text("unchanged")).Edit()
	defer box.Dispose()
	s := box.editor
	if s.native || s.target.Get("tagName").String() != "TEXTAREA" {
		t.Fatal("expected fallback textarea")
	}
	model := "aaa🙂"
	box.UpdateText(0, 0, model).UpdateSelection(2, 2)
	var events []InputEvent
	var startCount, endCount int
	box.OnInput(func(e InputEvent) {
		events = append(events, e)
		model = model[:e.UpdateStart] + e.Text + model[e.UpdateEnd:]
	}).
		OnCompositionStart(func() { startCount++ }).OnCompositionEnd(func() { endCount++ })
	input := func(kind, next string, a, b int, composing bool) {
		editTestDispatch(s.target, "beforeinput", map[string]any{"inputType": kind})
		s.target.Set("value", next)
		s.target.Call("setSelectionRange", a, b)
		editTestDispatch(s.target, "input", map[string]any{"inputType": kind, "isComposing": composing})
	}
	input("deleteContentBackward", "aa🙂", 1, 1, false)
	if events[0].UpdateStart != 1 || events[0].UpdateEnd != 2 {
		t.Fatalf("repeated character deletion: %+v", events[0])
	}
	box.UpdateSelection(2, 6)
	editTestDispatch(s.target, "compositionstart", nil)
	input("insertCompositionText", "aan", 3, 3, true)
	box.UpdateSelection(2, 3)
	input("insertCompositionText", "aa你", 3, 3, true)
	editTestDispatch(s.target, "compositionend", nil)
	input("insertFromPaste", "aa你🙂", 5, 5, false)
	if model != "aa你🙂" || startCount != 1 || endCount != 1 || !events[1].IsComposing || events[3].SelectionEnd != len(model) {
		t.Fatalf("fallback input: %q, %+v", model, events)
	}
	if box.node.GetText() != "unchanged" {
		t.Fatal("fallback changed visible text")
	}
	dom.Body().Children(box.node)
	box.Focus()
	box.SetChildren(Text("redrawn"))
	if !window.Get("document").Get("activeElement").Equal(s.target) || !s.target.Get("isConnected").Bool() {
		t.Fatal("redraw detached the focused fallback")
	}
	box.Clear()
	if !s.target.Get("isConnected").Bool() {
		t.Fatal("Clear should retain fallback")
	}
	box.StopEdit()
	if s.target.Get("isConnected").Bool() || len(s.listeners) != 0 {
		t.Fatal("fallback leaked after StopEdit")
	}
	box.Remove()
}

func TestEditSubtreeLifecycle(t *testing.T) {
	box := Box().Edit()
	s := box.editor
	parent := Column(box)
	parent.SetChildren(box)
	if box.editor != s {
		t.Fatal("moving a child destroyed its context")
	}
	parent.Clear()
	if box.editor != nil || !s.stopped || len(s.listeners) != 0 {
		t.Fatal("cleared subtree did not release editor")
	}
	box.Edit()
	s = box.editor
	parent.Add(box)
	parent.Dispose()
	if box.editor != nil || !s.stopped || len(s.listeners) != 0 {
		t.Fatal("disposed subtree retained context")
	}
	parent.Remove()
}
