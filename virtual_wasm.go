//go:build js && wasm

package ui

import (
	"github.com/23jdd/dom"
	"math"
)

// VirtualListWidget renders only visible fixed-height rows and an overscan
// buffer. A row factory must create a fresh component when requested.
type VirtualListWidget struct {
	*Widget[*VirtualListWidget]
	content                   dom.Element
	count                     int
	rowHeight, viewportHeight float64
	overscan                  int
	factory                   func(int) Component
	rows                      map[int]dom.Element
	first, end                int
}

func VirtualList(count int, rowHeight float64, factory func(int) Component) *VirtualListWidget {
	w := &VirtualListWidget{count: max(0, count), rowHeight: max(1, rowHeight), viewportHeight: 320, overscan: 3, factory: factory, rows: make(map[int]dom.Element)}
	w.content = div("lu-virtual-content").Relative().W(Percent(100))
	root := div("lu-virtual-list").Overflow(dom.OverflowAuto).H(Px(w.viewportHeight)).Children(w.content)
	w.Widget = widget(root, w)
	root.Listen("scroll", func(dom.Event) { w.sync() })
	w.sync()
	return w
}
func (w *VirtualListWidget) HeightPx(value float64) *VirtualListWidget {
	w.viewportHeight = max(1, value)
	w.Widget.HeightPx(w.viewportHeight)
	w.sync()
	return w
}
func (w *VirtualListWidget) SetCount(count int) *VirtualListWidget {
	w.count = max(0, count)
	w.sync()
	return w
}
func (w *VirtualListWidget) SetRowHeight(height float64) *VirtualListWidget {
	w.rowHeight = max(1, height)
	return w.Refresh()
}
func (w *VirtualListWidget) Overscan(rows int) *VirtualListWidget {
	w.overscan = max(0, rows)
	w.sync()
	return w
}
func (w *VirtualListWidget) SetFactory(factory func(int) Component) *VirtualListWidget {
	w.factory = factory
	return w.Refresh()
}
func (w *VirtualListWidget) Count() int                      { return w.count }
func (w *VirtualListWidget) RenderedRange() (first, end int) { return w.first, w.end }
func (w *VirtualListWidget) RenderedCount() int              { return len(w.rows) }
func (w *VirtualListWidget) Refresh() *VirtualListWidget {
	clearComponentChildren(w.content)
	clear(w.rows)
	w.sync()
	return w
}

// RefreshViewport recalculates the render window, for example after changing
// the viewport's CSS dimensions or revealing a previously hidden list.
func (w *VirtualListWidget) RefreshViewport() *VirtualListWidget { w.sync(); return w }
func (w *VirtualListWidget) ScrollTo(index int) *VirtualListWidget {
	index = clamp(index, 0, max(0, w.count-1))
	w.node.Prop("scrollTop", float64(index)*w.rowHeight)
	w.sync()
	return w
}
func (w *VirtualListWidget) sync() {
	w.content.H(Px(float64(w.count) * w.rowHeight))
	height := w.node.GetProp("clientHeight").Float()
	if height <= 0 {
		height = w.viewportHeight
	}
	scroll := w.node.GetProp("scrollTop").Float()
	scroll = max(0, min(scroll, max(0, float64(w.count)*w.rowHeight-height)))
	first := max(0, int(math.Floor(scroll/w.rowHeight))-w.overscan)
	end := min(w.count, int(math.Ceil((scroll+height)/w.rowHeight))+w.overscan)
	w.first, w.end = first, end
	for i, row := range w.rows {
		if i < first || i >= end {
			stopEditTree(row, true)
			row.Remove()
			delete(w.rows, i)
		}
	}
	// Insert missing rows back-to-front, keeping logical DOM order without
	// detaching existing focused rows.
	var next dom.Element
	for i := end - 1; i >= first; i-- {
		if existing, exists := w.rows[i]; exists {
			next = existing
			continue
		}
		row := div("lu-virtual-row").Absolute().Left(Px(0)).Top(Px(float64(i) * w.rowHeight)).
			W(Percent(100)).H(Px(w.rowHeight)).OverflowHidden()
		if w.factory != nil {
			if child := w.factory(i); child != nil {
				row.Children(child.element())
			}
		}
		w.rows[i] = row
		if next.Exists() {
			w.content.JSValue().Call("insertBefore", row.JSValue(), next.JSValue())
		} else {
			w.content.Children(row)
		}
		next = row
	}
}
