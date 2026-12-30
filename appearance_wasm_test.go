//go:build js && wasm

package ui

import (
	"math"
	"strings"
	"syscall/js"
	"testing"
	"time"
)

func computedAppearance[T any](w *Widget[T], property string) string {
	return js.Global().Call("getComputedStyle", w.node.JSValue()).Call("getPropertyValue", property).String()
}

func TestGradientShadowAndStateAppearance(t *testing.T) {
	shadow := BoxShadow{OffsetY: Px(4), Blur: Px(10), Color: RGBA(0x00000044)}
	base := Style().Background(RGB(0x313131))
	hover := base.Scale(1.1).Shadow(shadow)
	pressed := base.Scale(0.9)
	box := Box().WidthPx(120).HeightPx(60).
		BackgroundGradient(LinearGradient(90, Stop(RGB(0xFF0000)), StopAt(RGB(0x0000FF), Percent(80)))).
		Shadow(shadow).HoverStyle(hover).PressedStyle(pressed)
	Mount(Box(box).Padding(40))
	if got := computedAppearance(box.Widget, "background-image"); !strings.Contains(got, "linear-gradient") {
		t.Fatalf("linear gradient missing: %q", got)
	}
	if got := computedAppearance(box.Widget, "box-shadow"); got == "none" {
		t.Fatal("shadow missing")
	}
	box.BackgroundGradient(RadialGradientAt(Percent(20), Percent(30), Stop(RGB(0xFF0000)), Stop(RGB(0))))
	if got := computedAppearance(box.Widget, "background-image"); !strings.Contains(got, "radial-gradient") {
		t.Fatalf("radial gradient missing: %q", got)
	}
	if _, ok := base.values["scale"]; ok {
		t.Fatal("deriving a state style mutated its base")
	}
	if box.node.GetCSS("--lu-hover-scale") != "1.1" || box.node.GetCSS("--lu-pressed-scale") != "0.9" {
		t.Fatal("state style values missing")
	}
	box.HoverStyle(Style().Opacity(0.7))
	if box.node.HasAttr("data-lu-hover-scale") || box.node.GetCSS("--lu-hover-scale") != "" ||
		!box.node.HasAttr("data-lu-hover-opacity") {
		t.Fatal("replacing a state failed to remove omitted properties")
	}
	box.ClearHoverStyle().ClearPressedStyle().ClearGradient().ClearShadow()
	if box.node.HasAttr("data-lu-pressed-scale") || box.node.HasAttr("data-lu-hover-opacity") ||
		computedAppearance(box.Widget, "background-image") != "none" ||
		computedAppearance(box.Widget, "box-shadow") != "none" {
		t.Fatal("clearing appearance failed")
	}
}

func approximately(a, b float64) bool { return math.Abs(a-b) < 0.05 }

func TestLayoutMeasurement(t *testing.T) {
	box := Box().WidthPx(120.5).HeightPx(60.25).Padding(8).Border(2, RGB(0)).Scale(2)
	if box.Bounds() != (Rect{}) || box.ActualSize() != (LayoutSize{}) {
		t.Fatal("detached measurements should be zero")
	}
	Mount(Box(box).Padding(20))
	size, bounds := box.ActualSize(), box.Bounds()
	if !approximately(size.Width, 120.5) || !approximately(size.Height, 60.25) {
		t.Fatalf("incorrect layout size: %+v", size)
	}
	if !approximately(bounds.Width, size.Width*2) || !approximately(bounds.Height, size.Height*2) {
		t.Fatalf("incorrect transformed bounds: %+v", bounds)
	}
	box.SetVisible(false)
	if box.ActualSize() != (LayoutSize{}) {
		t.Fatal("hidden size should be zero")
	}
}

func waitLayoutSize(t *testing.T, sizes <-chan LayoutSize, width float64) {
	t.Helper()
	timeout := time.NewTimer(3 * time.Second)
	defer timeout.Stop()
	for {
		select {
		case size := <-sizes:
			if approximately(size.Width, width) {
				return
			}
		case <-timeout.C:
			t.Fatalf("no size notification for width %.1f", width)
		}
	}
}

func TestSizeChangedLifecycle(t *testing.T) {
	sizes := make(chan LayoutSize, 16)
	box := Box().WidthPx(110).HeightPx(42).OnSizeChanged(func(size LayoutSize) { sizes <- size })
	parent := Box(box)
	Mount(parent)
	waitLayoutSize(t, sizes, 110)
	box.WidthPx(180)
	waitLayoutSize(t, sizes, 180)
	box.Detach()
	time.Sleep(40 * time.Millisecond)
	box.WidthPx(140)
	parent.Add(box)
	waitLayoutSize(t, sizes, 140)
	box.OnSizeChanged(nil)
	if box.node.HasAttr(sizeObserverAttr) {
		t.Fatal("unregistered observer still marked")
	}
	box.OnSizeChanged(func(size LayoutSize) { sizes <- size })
	waitLayoutSize(t, sizes, 140)
	parent.Dispose()
	if box.node.HasAttr(sizeObserverAttr) {
		t.Fatal("disposing a connected parent did not release its child observer")
	}
}

// A layout update inside the application callback must run outside the
// ResizeObserver notification phase, then receive another measurement.
func TestSizeChangedCallbackCanResize(t *testing.T) {
	sizes := make(chan LayoutSize, 8)
	box := Box().WidthPx(100).HeightPx(42)
	box.OnSizeChanged(func(size LayoutSize) {
		if approximately(size.Width, 100) {
			box.WidthPx(160)
		}
		sizes <- size
	})
	Mount(Box(box))
	defer box.OnSizeChanged(nil)
	waitLayoutSize(t, sizes, 100)
	waitLayoutSize(t, sizes, 160)
}

func TestSizeNotificationCoalescingAndCancellation(t *testing.T) {
	calls := 0
	box := Box().WidthPx(100).HeightPx(42).
		OnSizeChanged(func(LayoutSize) { calls++ })
	Mount(box)
	node := box.node.JSValue()

	// Exercise the notification queue directly before the browser delivers
	// the initial native resize. Multiple entries share one pending target.
	queueSizeNotification(node)
	pending := sharedResizePending.Get("size").Int()
	queueSizeNotification(node)
	if sharedResizePending.Get("size").Int() != pending || calls != 0 {
		t.Fatal("resize notifications should coalesce and be deferred")
	}
	box.OnSizeChanged(nil)
	if sharedResizePending.Call("has", node).Bool() {
		t.Fatal("a cancelled subscription must be removed from the pending queue")
	}
	// Receive another frame's notification to ensure the cancelled callback
	// remains silent even after the shared queue has been flushed.
	sizes := make(chan LayoutSize, 8)
	box.OnSizeChanged(func(size LayoutSize) { sizes <- size })
	defer box.OnSizeChanged(nil)
	waitLayoutSize(t, sizes, 100)
	if calls != 0 {
		t.Fatal("cancelled subscription delivered a notification")
	}
}

func TestLinkAndRouteLink(t *testing.T) {
	link := Link("Go", "/start").NewTab(true)
	if link.node.JSValue().Get("tagName").String() != "A" || link.Href() != "/start" ||
		link.node.JSValue().Get("target").String() != "_blank" {
		t.Fatal("expected native anchor and target")
	}
	link.SetHref("/next").SetText("Next").NewTab(false)
	if link.Text() != "Next" || link.Href() != "/next" || link.node.HasAttr("target") {
		t.Fatal("link setters failed")
	}
	link.SetChildren(Text("Custom content"))
	if link.Text() != "Custom content" {
		t.Fatal("link children failed")
	}
	original := CurrentLocation().Href
	defer func() { _ = ReplaceLocation(original) }()
	routeLink := RouteLink("Test route", "/linear-link-test")
	Mount(Box(routeLink, link))
	routeLink.node.Click()
	if CurrentLocation().Path != "/linear-link-test" {
		t.Fatal("route link did not navigate without reload")
	}
	routeLink.SetHref("/should-not-navigate").OnClickEvent(func(e MouseEvent) { e.PreventDefault() })
	routeLink.node.Click()
	if CurrentLocation().Path != "/linear-link-test" {
		t.Fatal("preventDefault did not cancel navigation")
	}
}
