//go:build js && wasm

package ui

import "github.com/23jdd/dom"

type CarouselWidget struct {
	*Widget[*CarouselWidget]
	track, dots        dom.Element
	previous, next     *ButtonWidget
	items              []Component
	panels, indicators []dom.Element
	index              int
	loop               bool
	change             func(int)
}

// Carousel displays one of a retained set of arbitrary Components. Hidden
// slides remain mounted, preserving their widget state; no autoplay timer runs.
func Carousel(items ...Component) *CarouselWidget {
	w := &CarouselWidget{track: div("lu-carousel-track"), dots: div("lu-carousel-dots"), index: -1}
	w.previous = IconButton(IconChevronDown, "Previous slide").Size(Small).OnClick(func() { w.Previous() })
	w.previous.node.Class("lu-carousel-prev")
	w.next = IconButton(IconChevronRight, "Next slide").Size(Small).OnClick(func() { w.Next() })
	w.Widget = widget(div("lu-carousel").Attr("role", "region").Attr("aria-label", "Carousel").Children(w.track, div("lu-carousel-controls").Children(w.previous.element(), w.dots, w.next.element())), w)
	w.OnKeyDown(func(e KeyEvent) {
		if e.Composing || shortcutTextTarget(e.event.JSValue()) {
			return
		}
		if e.Key == KeyArrowLeft {
			e.PreventDefault()
			w.Previous()
		} else if e.Key == KeyArrowRight {
			e.PreventDefault()
			w.Next()
		}
	})
	return w.SetItems(items...)
}
func (w *CarouselWidget) SetItems(items ...Component) *CarouselWidget {
	w.items = nil
	w.panels = nil
	w.indicators = nil
	clearComponentChildren(w.dots)
	for _, item := range items {
		if item == nil {
			continue
		}
		i := len(w.items)
		w.items = append(w.items, item)
		panel := div("lu-carousel-panel").Attr("role", "group").Attr("aria-label", "Slide "+str(i+1)).Children(item.element())
		w.panels = append(w.panels, panel)
		dot := dom.Button().Type("button").Class("lu-carousel-dot").Attr("aria-label", "Slide "+str(i+1))
		dot.Onclick(func(dom.Event) { w.selectIndex(i, true) })
		w.indicators = append(w.indicators, dot)
		w.dots.Children(dot)
	}
	replaceComponentChildren(w.track, w.panels...)
	if len(w.items) == 0 {
		w.index = -1
	} else {
		w.index = clamp(w.index, 0, len(w.items)-1)
	}
	w.sync()
	return w
}
func (w *CarouselWidget) sync() {
	for i, p := range w.panels {
		active := i == w.index
		setHidden(p, !active)
		w.indicators[i].Attr("aria-current", boolstr(active)).ToggleClass("lu-carousel-active", active)
	}
	w.previous.SetEnabled(len(w.items) > 1 && (w.loop || w.index > 0))
	w.next.SetEnabled(len(w.items) > 1 && (w.loop || w.index < len(w.items)-1))
}
func (w *CarouselWidget) selectIndex(i int, notify bool) {
	if len(w.items) == 0 {
		return
	}
	if w.loop {
		i = ((i % len(w.items)) + len(w.items)) % len(w.items)
	} else {
		i = clamp(i, 0, len(w.items)-1)
	}
	old := w.index
	w.index = i
	w.sync()
	if notify && i != old && w.change != nil {
		w.change(i)
	}
}

// SetIndex changes the displayed slide without invoking OnChange.
func (w *CarouselWidget) SetIndex(i int) *CarouselWidget        { w.selectIndex(i, false); return w }
func (w *CarouselWidget) Index() int                            { return w.index }
func (w *CarouselWidget) Count() int                            { return len(w.items) }
func (w *CarouselWidget) Loop(v bool) *CarouselWidget           { w.loop = v; w.sync(); return w }
func (w *CarouselWidget) Next() *CarouselWidget                 { w.selectIndex(w.index+1, true); return w }
func (w *CarouselWidget) Previous() *CarouselWidget             { w.selectIndex(w.index-1, true); return w }
func (w *CarouselWidget) OnChange(fn func(int)) *CarouselWidget { w.change = fn; return w }
func (w *CarouselWidget) Add(items ...Component) *CarouselWidget {
	return w.SetItems(append(append([]Component(nil), w.items...), items...)...)
}
func (w *CarouselWidget) Clear() *CarouselWidget { return w.SetItems() }
