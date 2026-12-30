//go:build js && wasm

package ui

import (
	"strings"
	"testing"
)

func TestScrollbarStyles(t *testing.T) {
	list := VirtualList(1000, 32, func(i int) Component { return Text(str(i)) }).HeightPx(128)
	Mount(list)
	if mode, ok := list.node.GetAttr("data-lu-scrollbar"); ok {
		t.Fatalf("default should be theme-driven, got %q", mode)
	}
	for _, mode := range []ScrollbarStyle{ScrollbarThin, ScrollbarRounded, ScrollbarHover, ScrollbarClassic, ScrollbarHidden, ScrollbarNative} {
		list.Scrollbar(mode)
		if actual, _ := list.node.GetAttr("data-lu-scrollbar"); actual != mode.name() {
			t.Fatalf("style = %q, want %q", actual, mode.name())
		}
	}
	list.Scrollbar(ScrollbarHidden).ScrollTo(500)
	if computedStyle(list, "scrollbar-width") != "none" {
		t.Fatal("hidden scrollbar should have no width")
	}
	first, last := list.RenderedRange()
	if first > 500 || last <= 500 {
		t.Fatal("hiding a scrollbar must not disable scrolling")
	}
	list.Scrollbar(ScrollbarRounded).ScrollbarWidth(10).ScrollbarRadius(4).
		ScrollbarColors(RGB(0x6366F1), RGBA(0))
	if got := strings.TrimSpace(computedStyle(list, "--lu-scrollbar-width")); got != "10px" {
		t.Fatalf("scrollbar width = %q", got)
	}
	list.ResetScrollbar()
	if _, ok := list.node.GetAttr("data-lu-scrollbar"); ok {
		t.Fatal("scrollbar style not reset")
	}
	if got := strings.TrimSpace(computedStyle(list, "--lu-scrollbar-width")); got != "" {
		t.Fatalf("local width override remains: %q", got)
	}
}
