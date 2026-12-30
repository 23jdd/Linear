//go:build js && wasm

package ui

import (
	"strings"
	"syscall/js"
	"testing"
)

func TestClipPathShapes(t *testing.T) {
	box := Box(Text("child")).WidthPx(120).HeightPx(80).Clip(true)
	Mount(box)
	style := func(property string) string {
		return js.Global().Call("getComputedStyle", box.node.JSValue()).
			Call("getPropertyValue", property).String()
	}
	cases := []struct {
		shape  ClipShape
		prefix string
	}{
		{CircleClip(Percent(50), Percent(50), Percent(50)), "circle("},
		{EllipseClip(Percent(45), Percent(30), Percent(50), Percent(50)), "ellipse("},
		{InsetClip(Px(2), Px(4), Px(6), Px(8)), "inset("},
		{PolygonClip(
			ClipPoint{X: Percent(50), Y: Percent(0)},
			ClipPoint{X: Percent(100), Y: Percent(100)},
			ClipPoint{X: Percent(0), Y: Percent(100)},
		), "polygon("},
	}
	for _, tc := range cases {
		box.ClipPath(tc.shape)
		if got := style("clip-path"); !strings.HasPrefix(got, tc.prefix) {
			t.Fatalf("clip-path = %q, expected %s", got, tc.prefix)
		}
		if style("width") != "120px" || style("height") != "80px" {
			t.Fatal("clip-path should not change layout dimensions")
		}
	}
	box.ClearClipPath()
	if style("clip-path") != "none" || style("overflow") != "hidden" {
		t.Fatal("clearing the path must preserve overflow clipping")
	}
}
