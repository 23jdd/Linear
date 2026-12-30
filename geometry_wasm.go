//go:build js && wasm

package ui

import (
	"strconv"
	"strings"
	"syscall/js"

	"github.com/23jdd/dom"
)

// Rect is an axis-aligned rectangle in CSS pixels.
type Rect struct {
	X, Y          float64
	Width, Height float64
}

// LayoutSize is the untransformed border-box size in CSS pixels. The name
// distinguishes it from Size, the existing Small/Medium/Large preset.
type LayoutSize struct{ Width, Height float64 }

// Bounds returns the widget's layout bounding rectangle relative to the
// viewport, including CSS transforms, but excluding shadows and clipping.
// Detached or non-laid-out nodes return a zero rectangle. Scrolling changes
// the viewport-relative position.
func (w *Widget[T]) Bounds() Rect {
	node := w.node.JSValue()
	if !node.Get("isConnected").Bool() {
		return Rect{}
	}
	r := node.Call("getBoundingClientRect")
	return Rect{X: r.Get("x").Float(), Y: r.Get("y").Float(),
		Width: r.Get("width").Float(), Height: r.Get("height").Float()}
}

func pixelValue(value string) (float64, bool) {
	if !strings.HasSuffix(value, "px") {
		return 0, false
	}
	n, err := strconv.ParseFloat(strings.TrimSuffix(value, "px"), 64)
	return n, err == nil
}

func numberProperty(node js.Value, property string) float64 {
	value := node.Get(property)
	if value.Type() == js.TypeNumber {
		return value.Float()
	}
	return 0
}

// actualSize uses resolved CSS dimensions to preserve subpixel precision, and
// falls back to native integer layout metrics for inline/auto-sized elements.
// It intentionally does not use getBoundingClientRect, which includes scaling.
func actualSize(node js.Value) LayoutSize {
	if !node.Get("isConnected").Bool() || node.Call("getClientRects").Length() == 0 {
		return LayoutSize{}
	}
	style := js.Global().Call("getComputedStyle", node)
	width, hasWidth := pixelValue(style.Get("width").String())
	height, hasHeight := pixelValue(style.Get("height").String())
	// Non-replaced inline elements ignore width/height. Their layout metric
	// is the union of their inline fragments, not a specified CSS dimension.
	if style.Get("display").String() == "inline" && node.Get("offsetWidth").Type() == js.TypeNumber {
		return LayoutSize{numberProperty(node, "offsetWidth"), numberProperty(node, "offsetHeight")}
	}
	if style.Get("boxSizing").String() != "border-box" {
		for _, prop := range []string{"paddingLeft", "paddingRight", "borderLeftWidth", "borderRightWidth"} {
			n, _ := pixelValue(style.Get(prop).String())
			width += n
		}
		for _, prop := range []string{"paddingTop", "paddingBottom", "borderTopWidth", "borderBottomWidth"} {
			n, _ := pixelValue(style.Get(prop).String())
			height += n
		}
	}
	if !hasWidth {
		if node.Get("offsetWidth").Type() == js.TypeNumber {
			width = numberProperty(node, "offsetWidth")
		} else {
			width = numberProperty(node, "clientWidth")
		}
	}
	if !hasHeight {
		if node.Get("offsetHeight").Type() == js.TypeNumber {
			height = numberProperty(node, "offsetHeight")
		} else {
			height = numberProperty(node, "clientHeight")
		}
	}
	return LayoutSize{Width: width, Height: height}
}

// ActualSize returns the untransformed layout border-box, including padding
// and border but not margin or shadows. Measure after mounting the widget.
func (w *Widget[T]) ActualSize() LayoutSize { return actualSize(w.node.JSValue()) }
func (w *Widget[T]) ActualWidth() float64   { return w.ActualSize().Width }
func (w *Widget[T]) ActualHeight() float64  { return w.ActualSize().Height }

const sizeObserverAttr = "data-linear-size-observer"
const sizeObserverEvent = "linear-size-changed"

// One observer pair per application. ResizeObserver only queues targets.
// Delivery occurs in a later animation frame, outside the observer's layout
// notification phase. The pending map contains only DOM targets awaiting that
// frame; Go event listeners are owned by dom's subtree lifecycle.
var sharedResizeObserver, sharedResizeMutation js.Value
var sharedResizePending js.Value
var sharedResizeCallback, sharedResizeMutationCallback, sharedResizeFrameCallback js.Func
var resizeFrameRequest js.Value
var resizeSubscriptionID uint64

func eachSizeTarget(root js.Value, visit func(js.Value)) {
	if root.Get("nodeType").Type() != js.TypeNumber || root.Get("nodeType").Int() != 1 {
		return
	}
	if root.Call("hasAttribute", sizeObserverAttr).Bool() {
		visit(root)
	}
	matches := root.Call("querySelectorAll", "["+sizeObserverAttr+"]")
	for i := 0; i < matches.Length(); i++ {
		visit(matches.Index(i))
	}
}

func observeSize(node js.Value) {
	sharedResizeObserver.Call("observe", node, map[string]any{"box": "border-box"})
}

func unobserveSize(node js.Value) {
	sharedResizeObserver.Call("unobserve", node)
	sharedResizePending.Call("delete", node)
}

func queueSizeNotification(target js.Value) {
	if !target.Get("isConnected").Bool() || !target.Call("hasAttribute", sizeObserverAttr).Bool() {
		return
	}
	// Coalesce multiple notifications for the same registration. The token
	// also prevents an older queued notification from reaching its replacement.
	sharedResizePending.Call("set", target, target.Call("getAttribute", sizeObserverAttr))
	if resizeFrameRequest.IsUndefined() {
		resizeFrameRequest = js.Global().Call("requestAnimationFrame", sharedResizeFrameCallback)
	}
}

func installSizeObserver() {
	if !sharedResizeObserver.IsUndefined() {
		return
	}
	sharedResizePending = js.Global().Get("Map").New()
	sharedResizeFrameCallback = js.FuncOf(func(_ js.Value, _ []js.Value) any {
		resizeFrameRequest = js.Undefined()
		batch := js.Global().Get("Array").Call("from", sharedResizePending)
		sharedResizePending.Call("clear")
		for i := 0; i < batch.Length(); i++ {
			entry := batch.Index(i)
			target, token := entry.Index(0), entry.Index(1)
			// A prior callback in this batch may have detached, disposed or
			// re-registered this target. Recheck before calling its listener.
			if target.Get("isConnected").Bool() &&
				target.Call("getAttribute", sizeObserverAttr).Equal(token) {
				target.Call("dispatchEvent", js.Global().Get("Event").New(sizeObserverEvent))
			}
		}
		return nil
	})
	sharedResizeCallback = js.FuncOf(func(_ js.Value, args []js.Value) any {
		entries := args[0]
		for i := 0; i < entries.Length(); i++ {
			// Never invoke application Go code directly from ResizeObserver:
			// even a channel send can resume a goroutine that modifies layout
			// before the browser has finished delivering resize notifications.
			queueSizeNotification(entries.Index(i).Get("target"))
		}
		return nil
	})
	sharedResizeObserver = js.Global().Get("ResizeObserver").New(sharedResizeCallback)
	// Observe only connected targets. Detach preserves the dom event listener
	// and marker, so later insertion restores observation; removing a subtree
	// unobserves all its targets, releasing the browser's references.
	sharedResizeMutationCallback = js.FuncOf(func(_ js.Value, args []js.Value) any {
		records := args[0]
		for i := 0; i < records.Length(); i++ {
			record := records.Index(i)
			removed := record.Get("removedNodes")
			for j := 0; j < removed.Length(); j++ {
				eachSizeTarget(removed.Index(j), func(target js.Value) {
					if !target.Get("isConnected").Bool() {
						unobserveSize(target)
					}
				})
			}
			added := record.Get("addedNodes")
			for j := 0; j < added.Length(); j++ {
				eachSizeTarget(added.Index(j), func(target js.Value) {
					if target.Get("isConnected").Bool() {
						observeSize(target)
					}
				})
			}
		}
		return nil
	})
	sharedResizeMutation = js.Global().Get("MutationObserver").New(sharedResizeMutationCallback)
	sharedResizeMutation.Call("observe", js.Global().Get("document").Get("documentElement"),
		map[string]any{"childList": true, "subtree": true})
}

// stopSizeObservation also handles an explicitly disposed but still mounted
// subtree; ordinary dom-driven removals are handled by the mutation observer.
func stopSizeObservation(root js.Value) {
	if sharedResizeObserver.IsUndefined() {
		return
	}
	eachSizeTarget(root, func(target js.Value) {
		unobserveSize(target)
		target.Call("removeAttribute", sizeObserverAttr)
	})
}

// OnSizeChanged reports the initial measured layout size and subsequent size
// changes, coalesced and delivered in a later animation frame. Passing nil
// unregisters the callback. Pure visual transforms do not change layout size,
// and detaching/reinserting is supported.
func (w *Widget[T]) OnSizeChanged(fn func(LayoutSize)) T {
	node := w.node.JSValue()
	if w.node.HasAttr(sizeObserverAttr) {
		unobserveSize(node)
		w.node.RemoveAttr(sizeObserverAttr)
	}
	w.on(sizeObserverEvent, w.node, sizeObserverEvent, nil)
	if fn == nil {
		return w.self
	}
	installSizeObserver()
	var last LayoutSize
	delivered := false
	w.on(sizeObserverEvent, w.node, sizeObserverEvent, func(dom.Event) {
		size := w.ActualSize()
		if !delivered || size != last {
			delivered, last = true, size
			fn(size)
		}
	})
	resizeSubscriptionID++
	w.node.Attr(sizeObserverAttr, strconv.FormatUint(resizeSubscriptionID, 10))
	if node.Get("isConnected").Bool() {
		observeSize(node)
	}
	return w.self
}
