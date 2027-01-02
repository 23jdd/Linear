//go:build js && wasm

package ui

import (
	"strings"
	"syscall/js"
	"unicode/utf8"

	"github.com/23jdd/dom"
)

// InputEvent describes one replacement, not the complete editor text.
// UpdateStart/End refer to the old text; SelectionStart/End to the new text.
// All offsets are UTF-8 byte indices at Unicode code point boundaries.
type InputEvent struct {
	Text                         string
	UpdateStart, UpdateEnd       int
	SelectionStart, SelectionEnd int
	IsComposing                  bool
}

// TextFormat describes IME decoration over a range in the current text.
type TextFormat struct {
	RangeStart, RangeEnd               int
	UnderlineStyle, UnderlineThickness string
}

// CharacterBoundsEvent asks the application for character rectangles over a
// range in the current text. Offsets are UTF-8 byte indices.
type CharacterBoundsEvent struct{ RangeStart, RangeEnd int }

type editCallbacks struct {
	input                            func(InputEvent)
	compositionStart, compositionEnd func()
	format                           func([]TextFormat)
	bounds                           func(CharacterBoundsEvent)
}

type editListener struct {
	target   js.Value
	name     string
	callback js.Func
}

type editSession struct {
	box                        *BoxWidget
	target                     js.Value // EditContext or the fallback textarea
	native, composing, stopped bool
	text                       string
	start, end                 int
	beforeStart, beforeEnd     int
	beforeKind                 string
	hasBefore                  bool
	listeners                  []editListener
	oldTabIndex                js.Value
	insertedTabIndex           bool
	selectionBounds            Rect
	hasSelectionBounds         bool
}

var editSessions = map[*BoxWidget]*editSession{}

// EditContextSupported reports whether the browser exposes the native API.
func EditContextSupported() bool {
	return js.Global().Get("EditContext").Type() == js.TypeFunction &&
		js.Global().Get("Reflect").Call("has", js.Global().Get("HTMLElement").Get("prototype"), "editContext").Bool()
}

// Edit enables text input on the Box without changing its visible DOM or text.
// It is idempotent, does not steal focus, and starts with an empty buffer.
// Browsers without EditContext use an invisible textarea owned by the Box.
func (w *BoxWidget) Edit() *BoxWidget {
	if w.editor != nil {
		return w
	}
	node := w.node.JSValue()
	s := &editSession{box: w, oldTabIndex: node.Call("getAttribute", "tabindex")}
	w.editor = s
	editSessions[w] = s
	if s.oldTabIndex.IsNull() || node.Get("tabIndex").Int() < 0 {
		s.insertedTabIndex = true
		node.Set("tabIndex", 0)
	}
	if EditContextSupported() {
		context, err := jsOperation(func() js.Value {
			ctx := js.Global().Get("EditContext").New()
			if !js.Global().Get("Reflect").Call("set", node, "editContext", ctx).Bool() {
				return js.Undefined()
			}
			return ctx
		})
		if err == nil && !context.IsUndefined() && !context.IsNull() {
			s.native, s.target = true, context
			s.installNative()
			return w
		}
	}
	s.installFallback()
	return w
}

// StopEdit releases the context, listeners and fallback input. The Box and
// registered Go callbacks remain usable; a later Edit starts a fresh buffer.
func (w *BoxWidget) StopEdit() *BoxWidget {
	if w.editor != nil {
		w.editor.stop()
	}
	return w
}

// OnInput registers a replacement callback. Passing nil removes the callback.
func (w *BoxWidget) OnInput(fn func(InputEvent)) *BoxWidget { w.editCallbacks.input = fn; return w }
func (w *BoxWidget) OnCompositionStart(fn func()) *BoxWidget {
	w.editCallbacks.compositionStart = fn
	return w
}
func (w *BoxWidget) OnCompositionEnd(fn func()) *BoxWidget {
	w.editCallbacks.compositionEnd = fn
	return w
}
func (w *BoxWidget) OnTextFormatUpdate(fn func([]TextFormat)) *BoxWidget {
	w.editCallbacks.format = fn
	return w
}
func (w *BoxWidget) OnCharacterBoundsUpdate(fn func(CharacterBoundsEvent)) *BoxWidget {
	w.editCallbacks.bounds = fn
	return w
}

// Focus focuses the native context or fallback input if editing is enabled.
func (w *BoxWidget) Focus() *BoxWidget {
	if w.editor != nil && !w.editor.native {
		w.editor.target.Call("focus", map[string]any{"preventScroll": true})
		return w
	}
	w.Widget.Focus()
	return w
}

func (w *BoxWidget) Blur() *BoxWidget {
	if w.editor != nil && !w.editor.native {
		w.editor.target.Call("blur")
		return w
	}
	w.Widget.Blur()
	return w
}

func (s *editSession) listen(target js.Value, name string, handler func(js.Value)) {
	cb := js.FuncOf(func(_ js.Value, args []js.Value) any {
		if !s.stopped {
			handler(args[0])
		}
		return nil
	})
	target.Call("addEventListener", name, cb)
	s.listeners = append(s.listeners, editListener{target, name, cb})
}

func (s *editSession) stop() {
	if s.stopped {
		return
	}
	s.stopped = true
	delete(editSessions, s.box)
	s.box.editor = nil
	for _, l := range s.listeners {
		l.target.Call("removeEventListener", l.name, l.callback)
		l.callback.Release()
	}
	s.listeners = nil
	host := s.box.node.JSValue()
	if s.native {
		if host.Get("editContext").Equal(s.target) {
			js.Global().Get("Reflect").Call("set", host, "editContext", js.Null())
		}
	} else {
		s.target.Call("remove")
	}
	if s.insertedTabIndex && host.Get("tabIndex").Int() == 0 {
		if s.oldTabIndex.IsNull() {
			host.Call("removeAttribute", "tabindex")
		} else {
			host.Call("setAttribute", "tabindex", s.oldTabIndex)
		}
	}
}

func (s *editSession) compositionEvents() {
	s.listen(s.target, "compositionstart", func(js.Value) {
		if s.composing {
			return
		}
		s.composing = true
		if cb := s.box.editCallbacks.compositionStart; cb != nil {
			cb()
		}
	})
	s.listen(s.target, "compositionend", func(js.Value) {
		if !s.composing {
			return
		}
		s.composing = false
		if cb := s.box.editCallbacks.compositionEnd; cb != nil {
			cb()
		}
	})
}

func selectionBytes(text string, start, end int) (int, int) {
	if start > end {
		start, end = end, start
	}
	if start == end {
		a := editByteOffset(text, start, false)
		return a, a
	}
	return editByteOffset(text, start, false), editByteOffset(text, end, true)
}

func (s *editSession) notify(start, end int, inserted, next string, selectionStart, selectionEnd int, composing bool) {
	// The browser has already applied the edit. Update only the internal mirror,
	// not the native context itself, and never write to the Box's displayed text.
	s.text, s.start, s.end = next, selectionStart, selectionEnd
	if cb := s.box.editCallbacks.input; cb != nil {
		cb(InputEvent{inserted, start, end, selectionStart, selectionEnd, composing})
	}
}

func (s *editSession) installNative() {
	s.compositionEvents()
	s.listen(s.target, "textupdate", func(e js.Value) {
		old, next := s.text, s.target.Get("text").String()
		a, b := selectionBytes(old, e.Get("updateRangeStart").Int(), e.Get("updateRangeEnd").Int())
		inserted := e.Get("text").String()
		if a > b || old[:a]+inserted+old[b:] != next {
			a, b, inserted = diffEdit(old, next, s.start, s.end, "")
		}
		start, end := selectionBytes(next, e.Get("selectionStart").Int(), e.Get("selectionEnd").Int())
		s.notify(a, b, inserted, next, start, end, s.composing)
	})
	s.listen(s.target, "textformatupdate", func(e js.Value) {
		cb := s.box.editCallbacks.format
		if cb == nil {
			return
		}
		items := e.Call("getTextFormats")
		formats := make([]TextFormat, 0, items.Length())
		for i := 0; i < items.Length(); i++ {
			item := items.Index(i)
			a, b := selectionBytes(s.text, item.Get("rangeStart").Int(), item.Get("rangeEnd").Int())
			formats = append(formats, TextFormat{a, b, item.Get("underlineStyle").String(), item.Get("underlineThickness").String()})
		}
		cb(formats)
	})
	s.listen(s.target, "characterboundsupdate", func(e js.Value) {
		if cb := s.box.editCallbacks.bounds; cb != nil {
			a, b := selectionBytes(s.text, e.Get("rangeStart").Int(), e.Get("rangeEnd").Int())
			cb(CharacterBoundsEvent{a, b})
		}
	})
	// EditContext does not apply clipboard paste to the model automatically.
	s.listen(s.box.node.JSValue(), "paste", func(e js.Value) {
		if e.Get("defaultPrevented").Bool() || !js.Global().Get("document").Get("activeElement").Equal(s.box.node.JSValue()) {
			return
		}
		data := e.Get("clipboardData")
		if data.IsNull() || data.IsUndefined() {
			return
		}
		text := normalizeEditText(data.Call("getData", "text/plain").String())
		if text == "" {
			return
		}
		e.Call("preventDefault")
		a, b := s.start, s.end
		s.box.UpdateText(a, b, text).UpdateSelection(a+len(text), a+len(text))
		s.notify(a, b, text, s.text, s.start, s.end, s.composing)
	})
}

func (s *editSession) installFallback() {
	host := s.box.node.JSValue()
	target := js.Global().Get("document").Call("createElement", "textarea")
	s.target = target
	target.Set("tabIndex", -1)
	target.Set("spellcheck", false)
	target.Call("setAttribute", "autocomplete", "off")
	target.Call("setAttribute", "autocapitalize", "off")
	target.Get("style").Set("cssText", "position:fixed;left:0;top:0;width:1px;height:1px;opacity:0;pointer-events:none;padding:0;border:0;margin:0;resize:none;overflow:hidden;z-index:-1;font-size:16px;")
	host.Call("appendChild", target)
	s.listen(host, "focus", func(js.Value) { target.Call("focus", map[string]any{"preventScroll": true}) })
	s.compositionEvents()
	s.listen(target, "beforeinput", func(e js.Value) {
		s.beforeStart, s.beforeEnd = selectionBytes(s.text, target.Get("selectionStart").Int(), target.Get("selectionEnd").Int())
		s.beforeKind = e.Get("inputType").String()
		s.hasBefore = true
	})
	s.listen(target, "input", func(e js.Value) {
		old, next := s.text, target.Get("value").String()
		a, b, kind := s.start, s.end, e.Get("inputType").String()
		if s.hasBefore {
			a, b, kind = s.beforeStart, s.beforeEnd, s.beforeKind
		}
		s.hasBefore = false
		a, b, inserted := diffEdit(old, next, a, b, kind)
		start, end := selectionBytes(next, target.Get("selectionStart").Int(), target.Get("selectionEnd").Int())
		s.notify(a, b, inserted, next, start, end, s.composing || e.Get("isComposing").Truthy())
	})
	if js.Global().Get("document").Get("activeElement").Equal(host) {
		target.Call("focus", map[string]any{"preventScroll": true})
	}
}

func normalizeEditText(text string) string {
	// Textarea values normalize CRLF/CR, so keep one buffer convention in both modes.
	return strings.ReplaceAll(strings.ReplaceAll(text, "\r\n", "\n"), "\r", "\n")
}

// UpdateText synchronizes application-driven edits with the browser's buffer.
// Do not call it to replay InputEvent; the browser already performed that edit.
// Offsets must be UTF-8 byte boundaries. The zero-value inactive Box ignores it.
func (w *BoxWidget) UpdateText(start, end int, text string) *BoxWidget {
	s := w.editor
	if s == nil {
		return w
	}
	editRange(s.text, start, end)
	if !utf8.ValidString(text) {
		panic("ui: edit text must be valid UTF-8")
	}
	if strings.ContainsRune(text, '\r') {
		panic("ui: edit text must use LF line endings (normalize CR/CRLF first)")
	}
	old := s.text
	next := old[:start] + text + old[end:]
	if next == old {
		return w
	}
	adjust := func(p int) int {
		if p <= start {
			return p
		}
		if p >= end {
			return p + len(text) - (end - start)
		}
		return start + len(text)
	}
	a, b := adjust(s.start), adjust(s.end)
	if s.native {
		s.target.Call("updateText", editUTF16Offset(old, start), editUTF16Offset(old, end), text)
	} else {
		s.target.Set("value", next)
	}
	s.text = next
	return w.UpdateSelection(a, b)
}

// UpdateSelection synchronizes an application-managed selection, without
// dispatching OnInput. Offsets are UTF-8 bytes in the current buffer.
func (w *BoxWidget) UpdateSelection(start, end int) *BoxWidget {
	s := w.editor
	if s == nil {
		return w
	}
	editRange(s.text, start, end)
	a, b := editUTF16Offset(s.text, start), editUTF16Offset(s.text, end)
	s.start, s.end = start, end
	if s.native {
		s.target.Call("updateSelection", a, b)
	} else {
		s.target.Call("setSelectionRange", a, b)
	}
	return w
}

func editRect(rect Rect) js.Value {
	return js.Global().Get("DOMRect").New(rect.X, rect.Y, rect.Width, rect.Height)
}

// UpdateControlBounds reports viewport-relative CSS pixel geometry.
func (w *BoxWidget) UpdateControlBounds(rect Rect) *BoxWidget {
	if s := w.editor; s != nil {
		if s.native {
			s.target.Call("updateControlBounds", editRect(rect))
		} else if !s.hasSelectionBounds {
			s.positionFallback(rect)
		}
	}
	return w
}

// UpdateSelectionBounds reports the caret/selection rectangle in viewport CSS pixels.
func (w *BoxWidget) UpdateSelectionBounds(rect Rect) *BoxWidget {
	if s := w.editor; s != nil {
		s.selectionBounds, s.hasSelectionBounds = rect, true
		if s.native {
			s.target.Call("updateSelectionBounds", editRect(rect))
		} else {
			s.positionFallback(rect)
		}
	}
	return w
}

func (s *editSession) positionFallback(rect Rect) {
	style := s.target.Get("style")
	style.Set("left", Px(rect.X).String())
	style.Set("top", Px(rect.Y).String())
	style.Set("height", Px(max(1, rect.Height)).String())
}

// UpdateCharacterBounds supplies one rectangle per Unicode code point,
// starting at the given UTF-8 byte index. Supplementary characters occupy two
// native UTF-16 units and therefore receive two identical rectangles.
func (w *BoxWidget) UpdateCharacterBounds(start int, rects []Rect) *BoxWidget {
	s := w.editor
	if s == nil {
		return w
	}
	units := editUTF16Offset(s.text, start)
	result := make([]any, 0, len(rects))
	for _, rect := range rects {
		if start >= len(s.text) {
			panic("ui: too many character rectangles")
		}
		r, n := utf8.DecodeRuneInString(s.text[start:])
		start += n
		if s.native {
			value := editRect(rect)
			result = append(result, value)
			if r > 0xffff {
				result = append(result, value)
			}
		}
	}
	if s.native {
		s.target.Call("updateCharacterBounds", units, js.ValueOf(result))
	}
	return w
}

// Release retained widget resources before dom destroys a subtree, while
// preserving reused children (including command views and EditContext listeners).
func stopEditTree(root dom.Element, includeSelf bool, keep ...dom.Element) {
	stopMediaTree(root, includeSelf, keep...)
	stopCommandViews(root, includeSelf, keep...)
	for box, s := range editSessions {
		if (!includeSelf && root.JSValue().Equal(box.node.JSValue())) || !root.Contains(box.node) {
			continue
		}
		preserve := false
		for _, child := range keep {
			if child.Contains(box.node) {
				preserve = true
				break
			}
		}
		if !preserve {
			s.stop()
		}
	}
}

func clearComponentChildren(root dom.Element) dom.Element {
	stopEditTree(root, false)
	return root.Clear()
}
func replaceComponentChildren(root dom.Element, items ...dom.Element) dom.Element {
	stopEditTree(root, false, items...)
	return root.ReplaceChildren(items...)
}
