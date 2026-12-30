//go:build js && wasm

package ui

import "github.com/23jdd/dom"

const (
	KeyEnter      = "Enter"
	KeyEscape     = "Escape"
	KeyTab        = "Tab"
	KeySpace      = " "
	KeyBackspace  = "Backspace"
	KeyDelete     = "Delete"
	KeyArrowUp    = "ArrowUp"
	KeyArrowDown  = "ArrowDown"
	KeyArrowLeft  = "ArrowLeft"
	KeyArrowRight = "ArrowRight"
	KeyHome       = "Home"
	KeyEnd        = "End"
	KeyPageUp     = "PageUp"
	KeyPageDown   = "PageDown"
	MouseLeft     = 0
	MouseMiddle   = 1
	MouseRight    = 2
)

func (e KeyEvent) PreventDefault() {
	if e.event.JSValue().Truthy() {
		e.event.PreventDefault()
	}
}
func (e KeyEvent) StopPropagation() {
	if e.event.JSValue().Truthy() {
		e.event.StopPropagation()
	}
}
func (e MouseEvent) PreventDefault() {
	if e.event.JSValue().Truthy() {
		e.event.PreventDefault()
	}
}
func (e MouseEvent) StopPropagation() {
	if e.event.JSValue().Truthy() {
		e.event.StopPropagation()
	}
}
func (e MouseEvent) LeftPressed() bool   { return e.Buttons&1 != 0 }
func (e MouseEvent) RightPressed() bool  { return e.Buttons&2 != 0 }
func (e MouseEvent) MiddlePressed() bool { return e.Buttons&4 != 0 }

func mouseEvent(e dom.Event) MouseEvent {
	x, y := e.ClientX(), e.ClientY()
	rect := e.CurrentTarget().JSValue().Call("getBoundingClientRect")
	return MouseEvent{X: x, Y: y, LocalX: x - rect.Get("left").Float(), LocalY: y - rect.Get("top").Float(), Button: e.Button(), Buttons: e.JSValue().Get("buttons").Int(), Ctrl: e.CtrlKey(), Shift: e.ShiftKey(), Alt: e.AltKey(), Meta: e.MetaKey(), event: e}
}

type PointerKind string

const (
	PointerMouse PointerKind = "mouse"
	PointerTouch PointerKind = "touch"
	PointerPen   PointerKind = "pen"
)

type PointerEvent struct {
	MouseEvent
	ID       int
	Kind     PointerKind
	Pressure float64
	Primary  bool
}
type WheelMode uint8

const (
	WheelPixels WheelMode = iota
	WheelLines
	WheelPages
)

type WheelEvent struct {
	MouseEvent
	DeltaX, DeltaY, DeltaZ float64
	Mode                   WheelMode
}

func (w *Widget[T]) TabIndex(value int) T { w.node.Attr("tabindex", str(value)); return w.self }
func (w *Widget[T]) Focusable(enabled bool) T {
	if enabled {
		return w.TabIndex(0)
	}
	return w.TabIndex(-1)
}
func (w *Widget[T]) Blur() T { w.node.JSValue().Call("blur"); return w.self }
func (w *Widget[T]) OnKeyUp(fn func(KeyEvent)) T {
	if fn == nil {
		w.on("keyup", w.node, "keyup", nil)
	} else {
		w.on("keyup", w.node, "keyup", func(e dom.Event) { fn(keyEvent(e)) })
	}
	return w.self
}
func (w *Widget[T]) mouse(name string, fn func(MouseEvent)) T {
	if fn == nil {
		w.on(name, w.node, name, nil)
	} else {
		w.on(name, w.node, name, func(e dom.Event) { fn(mouseEvent(e)) })
	}
	return w.self
}
func (w *Widget[T]) OnMouseMove(fn func(MouseEvent)) T        { return w.mouse("mousemove", fn) }
func (w *Widget[T]) OnClickEvent(fn func(MouseEvent)) T       { return w.mouse("click", fn) }
func (w *Widget[T]) OnDoubleClickEvent(fn func(MouseEvent)) T { return w.mouse("dblclick", fn) }
func (w *Widget[T]) OnContextMenu(fn func(MouseEvent)) T      { return w.mouse("contextmenu", fn) }
func (w *Widget[T]) OnWheel(fn func(WheelEvent)) T {
	if fn == nil {
		w.on("wheel", w.node, "wheel", nil)
	} else {
		w.on("wheel", w.node, "wheel", func(e dom.Event) {
			v := e.JSValue()
			fn(WheelEvent{MouseEvent: mouseEvent(e), DeltaX: v.Get("deltaX").Float(), DeltaY: v.Get("deltaY").Float(), DeltaZ: v.Get("deltaZ").Float(), Mode: WheelMode(v.Get("deltaMode").Int())})
		})
	}
	return w.self
}
func (w *Widget[T]) pointer(name string, fn func(PointerEvent)) T {
	if fn == nil {
		w.on(name, w.node, name, nil)
	} else {
		w.on(name, w.node, name, func(e dom.Event) {
			v := e.JSValue()
			fn(PointerEvent{MouseEvent: mouseEvent(e), ID: v.Get("pointerId").Int(), Kind: PointerKind(v.Get("pointerType").String()), Pressure: v.Get("pressure").Float(), Primary: v.Get("isPrimary").Bool()})
		})
	}
	return w.self
}
func (w *Widget[T]) OnPointerDown(fn func(PointerEvent)) T   { return w.pointer("pointerdown", fn) }
func (w *Widget[T]) OnPointerMove(fn func(PointerEvent)) T   { return w.pointer("pointermove", fn) }
func (w *Widget[T]) OnPointerUp(fn func(PointerEvent)) T     { return w.pointer("pointerup", fn) }
func (w *Widget[T]) OnPointerCancel(fn func(PointerEvent)) T { return w.pointer("pointercancel", fn) }
func (w *Widget[T]) OnPointerEnter(fn func(PointerEvent)) T  { return w.pointer("pointerenter", fn) }
func (w *Widget[T]) OnPointerLeave(fn func(PointerEvent)) T  { return w.pointer("pointerleave", fn) }

// CapturePointer is called during pointerdown to continue receiving drag events.
func (w *Widget[T]) CapturePointer(id int) T {
	w.node.JSValue().Call("setPointerCapture", id)
	return w.self
}
func (w *Widget[T]) ReleasePointer(id int) T {
	if w.node.JSValue().Call("hasPointerCapture", id).Bool() {
		w.node.JSValue().Call("releasePointerCapture", id)
	}
	return w.self
}
func (w *Widget[T]) TouchGestures(enabled bool) T {
	if enabled {
		w.node.RemoveCSS("touch-action")
	} else {
		w.node.UnsafeCSS("touch-action", "none")
	}
	return w.self
}
func (w *Widget[T]) OnFocus(fn func()) T {
	if fn == nil {
		w.on("focusin", w.node, "focusin", nil)
	} else {
		w.on("focusin", w.node, "focusin", func(dom.Event) { fn() })
	}
	return w.self
}
func (w *Widget[T]) OnBlur(fn func()) T {
	if fn == nil {
		w.on("focusout", w.node, "focusout", nil)
	} else {
		w.on("focusout", w.node, "focusout", func(dom.Event) { fn() })
	}
	return w.self
}
