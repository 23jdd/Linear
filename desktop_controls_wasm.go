//go:build js && wasm

package ui

import (
	"fmt"
	"github.com/23jdd/dom"
	"math"
	"strconv"
	"strings"
	"syscall/js"
)

type ColorPickerWidget struct {
	*Widget[*ColorPickerWidget]
	control, hex, label dom.Element
	value               Color
	input, change       func(Color)
}

// ColorPicker offers a native browser color selector alongside an editable RGB
// hex value. It supports opaque 24-bit RGB colors; alpha is not edited.
func ColorPicker(label string) *ColorPickerWidget {
	id := uniqueID("color")
	native := dom.Input().Type("color").Class("lu-color-swatch").Id(id).Attr("aria-label", fallback(label, "Color"))
	hex := dom.Input().Type("text").Class("lu-input", "lu-color-hex").Attr("aria-label", "Hex color").Attr("maxlength", "7").Attr("spellcheck", "false")
	l := dom.Label().Class("lu-label").Attr("for", id).Text(label)
	setHidden(l, label == "")
	w := &ColorPickerWidget{control: native, hex: hex, label: l}
	w.Widget = widget(div("lu-field").Children(l, div("lu-color-picker").Children(native, hex)), w)
	apply := func(s string, commit bool) {
		v, ok := parsePickerRGB(s)
		if !ok {
			if commit {
				w.sync()
			}
			return
		}
		before := w.value
		w.value = RGB(v)
		w.sync()
		if before != w.value && w.input != nil {
			w.input(w.value)
		}
		if commit && w.change != nil {
			w.change(w.value)
		}
	}
	w.on("color-live", native, "input", func(dom.Event) { apply(native.GetValue(), false) })
	w.on("color-commit", native, "change", func(dom.Event) { apply(native.GetValue(), true) })
	w.on("hex-commit", hex, "change", func(dom.Event) { apply(hex.GetValue(), true) })
	w.on("hex-enter", hex, "keydown", func(e dom.Event) {
		if e.Key() == KeyEnter {
			e.PreventDefault()
			hex.JSValue().Call("blur")
		}
	})
	return w.SetValue(RGB(0x535ab8))
}

func parsePickerRGB(s string) (uint32, bool) {
	s = strings.TrimPrefix(strings.TrimSpace(s), "#")
	if len(s) == 3 {
		s = string([]byte{s[0], s[0], s[1], s[1], s[2], s[2]})
	}
	if len(s) != 6 {
		return 0, false
	}
	v, err := strconv.ParseUint(s, 16, 24)
	return uint32(v), err == nil
}
func (w *ColorPickerWidget) sync() { s := w.value.String(); w.control.Value(s); w.hex.Value(s) }

// SetValue updates the color without invoking application callbacks. Non-RGB
// colors are rejected, like an out-of-range RGB constructor.
func (w *ColorPickerWidget) SetValue(value Color) *ColorPickerWidget {
	v, ok := parsePickerRGB(value.String())
	if !ok {
		panic("ui: ColorPicker requires an opaque RGB color")
	}
	w.value = RGB(v)
	w.sync()
	return w
}
func (w *ColorPickerWidget) SetRGB(value uint32) *ColorPickerWidget     { return w.SetValue(RGB(value)) }
func (w *ColorPickerWidget) Value() Color                               { return w.value }
func (w *ColorPickerWidget) RGB() uint32                                { v, _ := parsePickerRGB(w.value.String()); return v }
func (w *ColorPickerWidget) OnInput(fn func(Color)) *ColorPickerWidget  { w.input = fn; return w }
func (w *ColorPickerWidget) OnChange(fn func(Color)) *ColorPickerWidget { w.change = fn; return w }
func (w *ColorPickerWidget) SetEnabled(v bool) *ColorPickerWidget {
	w.control.Disabled(!v)
	w.hex.Disabled(!v)
	return w
}

type NumberSliderWidget struct {
	*Widget[*NumberSliderWidget]
	control, handle                       dom.Element
	minimum, maximum, step, value, pixels float64
	enabled, dragging                     bool
	pointerID                             int
	startX, startValue                    float64
	change                                func(float64)
}

// NumberSlider is a numeric scrubber: drag the label horizontally to adjust a
// value, or type directly in the number field. Arrow keys also work on the field.
func NumberSlider(label string) *NumberSliderWidget {
	id := uniqueID("number-slider")
	input := dom.Input().Type("number").Class("lu-input", "lu-number-slider-input").Id(id).Attr("aria-label", fallback(label, "Value"))
	handle := dom.Label().Class("lu-number-slider-handle").Attr("for", id).Text(fallback(label, "Value"))
	w := &NumberSliderWidget{control: input, handle: handle, minimum: 0, maximum: 100, step: 1, pixels: 4, enabled: true}
	w.Widget = widget(div("lu-number-slider").Children(handle, input), w)
	w.on("scrub-start", handle, "pointerdown", func(e dom.Event) {
		v := e.JSValue()
		if !w.enabled || e.Button() != MouseLeft {
			return
		}
		e.PreventDefault()
		w.dragging = true
		w.pointerID = v.Get("pointerId").Int()
		w.startX = e.ClientX()
		w.startValue = w.value
		handle.Attr("data-dragging", "")
		_, _ = jsOperation(func() js.Value { return handle.JSValue().Call("setPointerCapture", w.pointerID) })
	})
	w.on("scrub-move", handle, "pointermove", func(e dom.Event) {
		if !w.dragging || e.JSValue().Get("pointerId").Int() != w.pointerID {
			return
		}
		delta := (e.ClientX() - w.startX) / w.pixels
		w.apply(w.startValue+math.Round(delta)*w.step, true, true)
	})
	end := func(e dom.Event) {
		if e.JSValue().Get("pointerId").Int() != w.pointerID {
			return
		}
		w.dragging = false
		handle.RemoveAttr("data-dragging")
	}
	w.on("scrub-end", handle, "pointerup", end)
	w.on("scrub-cancel", handle, "pointercancel", end)
	w.on("scrub-capture", handle, "lostpointercapture", end)
	w.on("number-input", input, "input", func(dom.Event) {
		if n, err := strconv.ParseFloat(input.GetValue(), 64); err == nil && finiteNumber(n) {
			w.apply(n, true, false)
		}
	})
	w.on("number-commit", input, "change", func(dom.Event) {
		if n, err := strconv.ParseFloat(input.GetValue(), 64); err == nil && finiteNumber(n) {
			w.apply(n, true, true)
		} else {
			w.sync()
		}
	})
	return w.Range(0, 100).Step(1).SetValue(0)
}
func finiteNumber(n float64) bool   { return !math.IsNaN(n) && !math.IsInf(n, 0) }
func (w *NumberSliderWidget) sync() { w.control.Value(strconv.FormatFloat(w.value, 'f', -1, 64)) }
func (w *NumberSliderWidget) apply(v float64, notify, sync bool) {
	if !finiteNumber(v) {
		return
	}
	v = min(max(v, w.minimum), w.maximum)
	if w.step > 0 {
		q := (v - w.minimum) / w.step
		if finiteNumber(q) {
			v = min(max(w.minimum+math.Round(q)*w.step, w.minimum), w.maximum)
		}
	}
	old := w.value
	w.value = v
	if sync {
		w.sync()
	}
	if notify && old != v && w.change != nil {
		w.change(v)
	}
}

// Range sets inclusive bounds; invalid or reversed bounds are ignored.
func (w *NumberSliderWidget) Range(lo, hi float64) *NumberSliderWidget {
	if finiteNumber(lo) && finiteNumber(hi) && lo < hi {
		w.minimum, w.maximum = lo, hi
		w.control.Attr("min", fmt.Sprint(lo)).Attr("max", fmt.Sprint(hi))
		w.apply(w.value, false, true)
	}
	return w
}
func (w *NumberSliderWidget) Step(v float64) *NumberSliderWidget {
	if v > 0 && finiteNumber(v) {
		w.step = v
		w.control.Attr("step", fmt.Sprint(v))
		w.apply(w.value, false, true)
	}
	return w
}

// DragPixels controls the number of horizontal CSS pixels per step.
func (w *NumberSliderWidget) DragPixels(v float64) *NumberSliderWidget {
	if v > 0 && finiteNumber(v) {
		w.pixels = v
	}
	return w
}
func (w *NumberSliderWidget) SetValue(v float64) *NumberSliderWidget {
	w.apply(v, false, true)
	return w
}
func (w *NumberSliderWidget) Value() float64                                { return w.value }
func (w *NumberSliderWidget) OnChange(fn func(float64)) *NumberSliderWidget { w.change = fn; return w }
func (w *NumberSliderWidget) SetEnabled(v bool) *NumberSliderWidget {
	w.enabled = v
	w.control.Disabled(!v)
	w.handle.Attr("aria-disabled", boolstr(!v))
	if !v {
		w.dragging = false
		w.handle.RemoveAttr("data-dragging")
	}
	return w
}
