//go:build js && wasm

package ui

import "github.com/23jdd/dom"

// BoxWidget is an unstyled rectangular container for composing custom controls.
// Normal children participate in flow; children with At use local coordinates.
type BoxWidget struct {
	*Widget[*BoxWidget]
	clipped       bool
	editor        *editSession
	editCallbacks editCallbacks
}

// Box creates a transparent, borderless rectangle. It does not force a layout.
// Its coordinate origin is the top-left corner of its padding box.
func Box(items ...Component) *BoxWidget {
	w := &BoxWidget{}
	w.Widget = widget(div("lu-box").Relative(), w)
	return w.Add(items...)
}

func (w *BoxWidget) Add(items ...Component) *BoxWidget {
	w.node.Children(children(items)...)
	return w
}

func (w *BoxWidget) SetChildren(items ...Component) *BoxWidget {
	nodes := children(items)
	if w.editor != nil && !w.editor.native {
		// Do not detach the focused textarea while re-rendering visual children:
		// doing so would interrupt composition and lose keyboard focus.
		proxy := dom.Wrap(w.editor.target)
		stopEditTree(w.node, false, nodes...)
		for _, child := range nodes {
			w.node.JSValue().Call("insertBefore", child.JSValue(), proxy.JSValue())
		}
		for _, child := range w.node.ChildNodes() {
			keep := child.JSValue().Equal(proxy.JSValue())
			for _, node := range nodes {
				if child.JSValue().Equal(node.JSValue()) {
					keep = true
					break
				}
			}
			if !keep {
				child.Remove()
			}
		}
		return w
	}
	replaceComponentChildren(w.node, nodes...)
	return w
}

func (w *BoxWidget) Clear() *BoxWidget {
	return w.SetChildren()
}

// Clip hides portions of child widgets outside the box, including at rounded corners.
// Clipping is disabled by default and can be toggled without rebuilding children.
func (w *BoxWidget) Clip(enabled bool) *BoxWidget {
	w.clipped = enabled
	if enabled {
		w.node.OverflowHidden()
	} else {
		w.node.Overflow(dom.OverflowVisible)
	}
	return w
}

func (w *BoxWidget) IsClipped() bool { return w.clipped }

// Border draws a solid border. A zero width makes the border invisible.
func (w *BoxWidget) Border(width float64, color Color) *BoxWidget {
	return w.BorderWidth(width).BorderColor(color)
}

func (w *BoxWidget) BorderWidth(px float64) *BoxWidget {
	w.node.Border(Px(max(0, px)))
	return w
}

func (w *BoxWidget) BorderColor(value Color) *BoxWidget {
	w.node.BorderColor(value)
	return w
}
func (w *BoxWidget) BorderDashed() *BoxWidget {
	w.node.BorderDashed()
	return w
}
func (w *BoxWidget) BorderSolid() *BoxWidget {
	w.node.BorderSolid()
	return w
}
func (w *BoxWidget) BorderDotted() *BoxWidget {
	w.node.BorderDotted()
	return w
}
func (w *BoxWidget) BorderCollapse() *BoxWidget {
	w.node.BorderCollapse()
	return w
}
func (w *BoxWidget) BorderSeparate() *BoxWidget {
	w.node.BorderSeparate()
	return w
}
func (w *BoxWidget) BorderLeft(px float64) *BoxWidget {
	w.node.BorderL(Px(px))
	return w
}
func (w *BoxWidget) BorderRight(px float64) *BoxWidget {
	w.node.BorderR(Px(px))
	return w
}
func (w *BoxWidget) BorderBottom(px float64) *BoxWidget {
	w.node.BorderB(Px(px))
	return w
}
func (w *BoxWidget) BorderTop(px float64) *BoxWidget {
	w.node.BorderT(Px(px))
	return w
}
func (w *BoxWidget) BorderLeftColor(value Color) *BoxWidget {
	w.node.BorderLColor(value)
	return w
}
func (w *BoxWidget) BorderRightColor(value Color) *BoxWidget {
	w.node.BorderRColor(value)
	return w
}
func (w *BoxWidget) BorderBottomColor(value Color) *BoxWidget {
	w.node.BorderBColor(value)
	return w
}
func (w *BoxWidget) BorderTopColor(value Color) *BoxWidget {
	w.node.BorderTColor(value)
	return w
}
