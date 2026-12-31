//go:build js && wasm

package main

import (
	"fmt"
	"strings"
	"unicode/utf8"

	ui "github.com/23jdd/Linear"
)

// This example owns the entire editor model. Linear only forwards text/IME
// events and synchronizes the browser input context. The view is a canvas.
func main() {
	ui.SetTitle("Linear — Custom editor")
	const width, height = 640, 64
	const padding, baseline = 12.0, 39.0
	model := "Hello 世界 🙂"
	anchor, caret := len(model), len(model)
	var focused, composing, dragging bool
	var formats []ui.TextFormat
	var scroll float64
	canvas := ui.Canvas(width, height).FillWidth().HeightPx(height)
	editor := ui.Box(canvas).WidthPx(width).MaxWidth(ui.Percent(100)).HeightPx(height+2).
		Border(1, ui.RGB(0x666983)).Radius(8).Clip(true).Edit()
	info := ui.Text("").Muted()
	backend := "hidden textarea fallback"
	if ui.EditContextSupported() {
		backend = "native EditContext"
	}
	style := func(p *ui.Painter) *ui.Painter {
		return p.Font(23, ui.WeightNormal, "sans-serif").Baseline(ui.BaselineAlphabetic)
	}
	display := func(s string) string { return strings.ReplaceAll(s, "\n", "↵") }
	startEnd := func() (int, int) { return min(anchor, caret), max(anchor, caret) }
	viewportRect := func(x, y, w, h float64) ui.Rect {
		b := canvas.Bounds()
		sx, sy := b.Width/width, b.Height/height
		return ui.Rect{X: b.X + x*sx, Y: b.Y + y*sy, Width: w * sx, Height: h * sy}
	}
	render := func() {
		start, end := startEnd()
		var caretX float64
		canvas.Draw(func(p *ui.Painter) {
			style(p).Clear().FillColor(ui.RGB(0x202330)).FillRect(0, 0, width, height)
			caretX = p.MeasureText(display(model[:caret]))
			if caretX-scroll > width-2*padding {
				scroll = caretX - (width - 2*padding)
			}
			if caretX < scroll {
				scroll = caretX
			}
			scroll = max(0, scroll)
			x := func(i int) float64 { return padding + p.MeasureText(display(model[:i])) - scroll }
			if start != end {
				p.FillColor(ui.RGB(0x554E99)).FillRect(x(start), 12, x(end)-x(start), 40)
			}
			p.FillColor(ui.RGB(0xF0F0F8)).FillText(display(model), padding-scroll, baseline)
			for _, f := range formats {
				if f.RangeStart >= 0 && f.RangeStart <= f.RangeEnd && f.RangeEnd <= len(model) && f.UnderlineStyle != "none" {
					thickness := 1.0
					if f.UnderlineThickness == "thick" {
						thickness = 3
					}
					p.FillColor(ui.RGB(0xA59BFF)).FillRect(x(f.RangeStart), baseline+4, x(f.RangeEnd)-x(f.RangeStart), thickness)
				}
			}
			if focused && start == end {
				p.FillColor(ui.RGB(0xB5ACFF)).FillRect(padding+caretX-scroll, 12, 2, 40)
			}
		})
		editor.UpdateControlBounds(editor.Bounds()).UpdateSelectionBounds(viewportRect(padding+caretX-scroll, 12, 2, 40))
		info.SetText(fmt.Sprintf("%s · bytes: %d · selection: %d–%d · composing: %t", backend, len(model), start, end, composing))
	}
	selectRange := func(a, b int) {
		anchor, caret = a, b
		start, end := startEnd()
		editor.UpdateSelection(start, end)
		render()
	}
	nearest := func(x float64) int {
		best := 0
		distance := 1e100
		canvas.Draw(func(p *ui.Painter) {
			style(p)
			x = x - padding + scroll
			for i := range model {
				d := p.MeasureText(display(model[:i])) - x
				if d < 0 {
					d = -d
				}
				if d < distance {
					best, distance = i, d
				}
			}
			d := p.MeasureText(display(model)) - x
			if d < 0 {
				d = -d
			}
			if d < distance {
				best = len(model)
			}
		})
		return best
	}
	editor.UpdateText(0, 0, model).UpdateSelection(caret, caret).
		OnInput(func(e ui.InputEvent) {
			// Apply the replacement exactly once, to our model only.
			model = model[:e.UpdateStart] + e.Text + model[e.UpdateEnd:]
			anchor, caret = e.SelectionStart, e.SelectionEnd
			formats = nil
			composing = e.IsComposing
			render()
		}).OnCompositionStart(func() { composing = true; render() }).
		OnCompositionEnd(func() { composing = false; formats = nil; render() }).
		OnTextFormatUpdate(func(f []ui.TextFormat) { formats = f; render() }).
		OnCharacterBoundsUpdate(func(e ui.CharacterBoundsEvent) {
			var rects []ui.Rect
			canvas.Draw(func(p *ui.Painter) {
				style(p)
				for i := e.RangeStart; i < e.RangeEnd; {
					_, n := utf8.DecodeRuneInString(model[i:])
					x := padding + p.MeasureText(display(model[:i])) - scroll
					next := padding + p.MeasureText(display(model[:i+n])) - scroll
					rects = append(rects, viewportRect(x, 12, next-x, 40))
					i += n
				}
			})
			editor.UpdateCharacterBounds(e.RangeStart, rects)
		}).OnFocus(func() { focused = true; render() }).OnBlur(func() { focused = false; dragging = false; render() }).
		OnMouseDown(func(e ui.MouseEvent) {
			if e.Button != ui.MouseLeft || composing {
				return
			}
			e.PreventDefault()
			editor.Focus()
			x, _ := canvas.CanvasPoint(e.X, e.Y)
			i := nearest(x)
			dragging = true
			if e.Shift {
				selectRange(anchor, i)
			} else {
				selectRange(i, i)
			}
		}).OnMouseMove(func(e ui.MouseEvent) {
		if dragging && e.LeftPressed() && !composing {
			x, _ := canvas.CanvasPoint(e.X, e.Y)
			selectRange(anchor, nearest(x))
		}
	}).
		OnMouseUp(func(ui.MouseEvent) { dragging = false }).OnKeyDown(func(e ui.KeyEvent) {
		if composing || e.Composing {
			return
		}
		if (e.Ctrl || e.Meta) && strings.EqualFold(e.Key, "a") {
			e.PreventDefault()
			selectRange(0, len(model))
			return
		}
		start, end := startEnd()
		next := caret
		switch e.Key {
		case ui.KeyArrowLeft:
			if !e.Shift && start != end {
				next = start
			} else if caret > 0 {
				_, n := utf8.DecodeLastRuneInString(model[:caret])
				next = caret - n
			}
		case ui.KeyArrowRight:
			if !e.Shift && start != end {
				next = end
			} else if caret < len(model) {
				_, n := utf8.DecodeRuneInString(model[caret:])
				next = caret + n
			}
		case ui.KeyHome:
			next = 0
		case ui.KeyEnd:
			next = len(model)
		case ui.KeyEnter:
			e.PreventDefault()
			return
		default:
			return // browser handles text, IME, deletion and paste
		}
		e.PreventDefault()
		if e.Shift {
			selectRange(anchor, next)
		} else {
			selectRange(next, next)
		}
	}).OnSizeChanged(func(ui.LayoutSize) { render() })
	clear := ui.Button("Clear").Variant(ui.Secondary).OnClick(func() {
		editor.UpdateText(0, len(model), "").UpdateSelection(0, 0)
		model = ""
		anchor, caret = 0, 0
		formats = nil
		editor.Focus()
		render()
	})
	render()
	ui.Run(ui.Container(ui.Column(ui.Heading("Custom text editor"), ui.Text("Click to edit. Try Chinese IME, emoji, Backspace, selection and paste.").Muted(), editor, info, clear).Gap(14)).MaxWidth(ui.Px(700)).Padding(24))
}
