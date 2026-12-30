//go:build js && wasm

package ui

import (
	"syscall/js"
	"testing"
)

func TestBoxClippingAndPosition(t *testing.T) {
	child := Box().WidthPx(140).HeightPx(80).At(20, -5)
	box := Box(child).WidthPx(100).HeightPx(60).
		Background(RGB(0x6366F1)).Border(2, RGB(0x404040)).Radius(12)
	Mount(box)
	computed := func(w *BoxWidget, property string) string {
		return js.Global().Call("getComputedStyle", w.node.JSValue()).Call("getPropertyValue", property).String()
	}
	if box.IsClipped() || computed(box, "overflow") != "visible" {
		t.Fatal("new Box should not clip")
	}
	box.Clip(true)
	if !box.IsClipped() || computed(box, "overflow") != "hidden" {
		t.Fatal("Box.Clip(true) should hide overflow")
	}
	if computed(box, "border-radius") != "12px" || computed(box, "border-top-width") != "2px" {
		t.Fatal("box border or radius not applied")
	}
	if computed(child, "position") != "absolute" || computed(child, "left") != "20px" || computed(child, "top") != "-5px" {
		t.Fatal("child position not applied")
	}
	box.Clip(false)
	if box.IsClipped() || computed(box, "overflow") != "visible" {
		t.Fatal("Box.Clip(false) should restore overflow")
	}
	child.InFlow()
	if computed(child, "position") != "relative" || computed(child, "left") != "0px" {
		t.Fatal("child did not return to layout flow")
	}
	box.Clear()
	if len(box.node.ChildNodes()) != 0 {
		t.Fatal("Box.Clear did not remove children")
	}
}
