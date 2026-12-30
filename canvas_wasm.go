//go:build js && wasm

package ui

import (
	"github.com/23jdd/dom"
	"math"
	"strconv"
	"syscall/js"
)

// CanvasWidget is an immediate-mode drawing surface within the retained UI tree.
// Drawing happens only when application code explicitly calls Draw.
type CanvasWidget struct {
	*Widget[*CanvasWidget]
	ctx           js.Value
	width, height int
}

func Canvas(width, height int) *CanvasWidget {
	w := &CanvasWidget{}
	w.Widget = widget(dom.Create("canvas").Class("lu-canvas"), w)
	w.Resize(width, height)
	w.ctx = w.node.JSValue().Call("getContext", "2d")
	return w
}
func (w *CanvasWidget) Resize(width, height int) *CanvasWidget {
	w.width, w.height = max(1, width), max(1, height)
	if w.node.GetProp("width").Int() != w.width {
		w.node.Prop("width", w.width)
	}
	if w.node.GetProp("height").Int() != w.height {
		w.node.Prop("height", w.height)
	}
	// CSS dimensions can subsequently be set independently. Resizing the bitmap
	// itself clears the canvas, as it does in native HTML Canvas.
	return w.WidthPx(float64(w.width)).HeightPx(float64(w.height))
}
func (w *CanvasWidget) CanvasSize() (int, int) { return w.width, w.height }
func (w *CanvasWidget) Draw(fn func(*Painter)) *CanvasWidget {
	if fn == nil || w.ctx.IsNull() || w.ctx.IsUndefined() {
		return w
	}
	w.ctx.Call("save")
	defer w.ctx.Call("restore")
	fn(&Painter{ctx: w.ctx, width: w.width, height: w.height})
	return w
}
func (w *CanvasWidget) Clear() *CanvasWidget {
	return w.Draw(func(p *Painter) { p.ResetTransform().Clear() })
}

// CanvasPoint converts viewport coordinates to the canvas bitmap coordinates,
// even when the canvas is displayed at a different CSS size.
func (w *CanvasWidget) CanvasPoint(viewportX, viewportY float64) (float64, float64) {
	r := w.node.JSValue().Call("getBoundingClientRect")
	width, height := r.Get("width").Float(), r.Get("height").Float()
	if width <= 0 || height <= 0 {
		return 0, 0
	}
	return (viewportX - r.Get("left").Float()) * float64(w.width) / width, (viewportY - r.Get("top").Float()) * float64(w.height) / height
}

type LineCap uint8

const (
	CapButt LineCap = iota
	CapRound
	CapSquare
)

type LineJoin uint8

const (
	JoinMiter LineJoin = iota
	JoinRound
	JoinBevel
)

type CanvasBaseline uint8

const (
	BaselineAlphabetic CanvasBaseline = iota
	BaselineTop
	BaselineMiddle
	BaselineBottom
)

// Painter is valid during Canvas.Draw. It exposes drawing operations, not JS.
type Painter struct {
	ctx           js.Value
	width, height int
}

func (p *Painter) FillColor(c Color) *Painter   { p.ctx.Set("fillStyle", c.String()); return p }
func (p *Painter) StrokeColor(c Color) *Painter { p.ctx.Set("strokeStyle", c.String()); return p }
func (p *Painter) LineWidth(v float64) *Painter {
	if v > 0 {
		p.ctx.Set("lineWidth", v)
	}
	return p
}
func (p *Painter) Opacity(v float64) *Painter { p.ctx.Set("globalAlpha", min(max(v, 0), 1)); return p }
func (p *Painter) LineCap(v LineCap) *Painter {
	switch v {
	case CapRound:
		p.ctx.Set("lineCap", "round")
	case CapSquare:
		p.ctx.Set("lineCap", "square")
	default:
		p.ctx.Set("lineCap", "butt")
	}
	return p
}
func (p *Painter) LineJoin(v LineJoin) *Painter {
	switch v {
	case JoinRound:
		p.ctx.Set("lineJoin", "round")
	case JoinBevel:
		p.ctx.Set("lineJoin", "bevel")
	default:
		p.ctx.Set("lineJoin", "miter")
	}
	return p
}
func (p *Painter) Clear() *Painter { return p.ClearRect(0, 0, float64(p.width), float64(p.height)) }
func (p *Painter) ClearRect(x, y, w, h float64) *Painter {
	p.ctx.Call("clearRect", x, y, w, h)
	return p
}
func (p *Painter) FillRect(x, y, w, h float64) *Painter { p.ctx.Call("fillRect", x, y, w, h); return p }
func (p *Painter) StrokeRect(x, y, w, h float64) *Painter {
	p.ctx.Call("strokeRect", x, y, w, h)
	return p
}
func (p *Painter) BeginPath() *Painter          { p.ctx.Call("beginPath"); return p }
func (p *Painter) ClosePath() *Painter          { p.ctx.Call("closePath"); return p }
func (p *Painter) MoveTo(x, y float64) *Painter { p.ctx.Call("moveTo", x, y); return p }
func (p *Painter) LineTo(x, y float64) *Painter { p.ctx.Call("lineTo", x, y); return p }
func (p *Painter) QuadTo(cx, cy, x, y float64) *Painter {
	p.ctx.Call("quadraticCurveTo", cx, cy, x, y)
	return p
}
func (p *Painter) CubicTo(cx1, cy1, cx2, cy2, x, y float64) *Painter {
	p.ctx.Call("bezierCurveTo", cx1, cy1, cx2, cy2, x, y)
	return p
}
func (p *Painter) Arc(x, y, r, start, end float64, counterclockwise bool) *Painter {
	p.ctx.Call("arc", x, y, max(0, r), start, end, counterclockwise)
	return p
}
func (p *Painter) Rect(x, y, w, h float64) *Painter { p.ctx.Call("rect", x, y, w, h); return p }
func (p *Painter) RoundRect(x, y, w, h, r float64) *Painter {
	p.ctx.Call("roundRect", x, y, w, h, max(0, r))
	return p
}
func (p *Painter) Circle(x, y, r float64) *Painter {
	return p.MoveTo(x+max(0, r), y).Arc(x, y, r, 0, 2*math.Pi, false)
}
func (p *Painter) Fill() *Painter                  { p.ctx.Call("fill"); return p }
func (p *Painter) Stroke() *Painter                { p.ctx.Call("stroke"); return p }
func (p *Painter) Clip() *Painter                  { p.ctx.Call("clip"); return p }
func (p *Painter) Save() *Painter                  { p.ctx.Call("save"); return p }
func (p *Painter) Restore() *Painter               { p.ctx.Call("restore"); return p }
func (p *Painter) Translate(x, y float64) *Painter { p.ctx.Call("translate", x, y); return p }

// Rotate accepts radians, matching Go's math package.
func (p *Painter) Rotate(radians float64) *Painter { p.ctx.Call("rotate", radians); return p }
func (p *Painter) Scale(x, y float64) *Painter     { p.ctx.Call("scale", x, y); return p }
func (p *Painter) ResetTransform() *Painter        { p.ctx.Call("resetTransform"); return p }
func (p *Painter) Font(size float64, weight FontWeight, family string) *Painter {
	if size <= 0 {
		size = 14
	}
	if weight == 0 {
		weight = WeightNormal
	}
	if family == "" {
		family = "sans-serif"
		p.ctx.Set("font", strconv.Itoa(int(weight))+" "+Px(size).String()+" "+family)
	} else {
		p.ctx.Set("font", strconv.Itoa(int(weight))+" "+Px(size).String()+" "+strconv.Quote(family))
	}
	return p
}
func (p *Painter) TextAlign(v TextAlignment) *Painter {
	switch v {
	case TextCenter:
		p.ctx.Set("textAlign", "center")
	case TextRight:
		p.ctx.Set("textAlign", "right")
	default:
		p.ctx.Set("textAlign", "left")
	}
	return p
}
func (p *Painter) Baseline(v CanvasBaseline) *Painter {
	switch v {
	case BaselineTop:
		p.ctx.Set("textBaseline", "top")
	case BaselineMiddle:
		p.ctx.Set("textBaseline", "middle")
	case BaselineBottom:
		p.ctx.Set("textBaseline", "bottom")
	default:
		p.ctx.Set("textBaseline", "alphabetic")
	}
	return p
}
func (p *Painter) FillText(text string, x, y float64) *Painter {
	p.ctx.Call("fillText", text, x, y)
	return p
}
func (p *Painter) StrokeText(text string, x, y float64) *Painter {
	p.ctx.Call("strokeText", text, x, y)
	return p
}
func (p *Painter) MeasureText(text string) float64 {
	return p.ctx.Call("measureText", text).Get("width").Float()
}
func (p *Painter) DrawImage(image *ImageWidget, x, y, w, h float64) *Painter {
	if image != nil && image.IsLoaded() {
		p.ctx.Call("drawImage", image.node.JSValue(), x, y, w, h)
	}
	return p
}
