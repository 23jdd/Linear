//go:build js && wasm

package ui

// ScrollbarStyle changes the appearance of an existing native scrollbar.
// Scroll input, drag behavior and programmatic scrolling remain native.
type ScrollbarStyle uint8

const (
	ScrollbarThin ScrollbarStyle = iota
	ScrollbarRounded
	ScrollbarHover
	ScrollbarClassic
	ScrollbarHidden
	ScrollbarNative
)

func (s ScrollbarStyle) name() string {
	names := [...]string{"thin", "rounded", "hover", "classic", "hidden", "native"}
	if int(s) >= len(names) {
		panic("ui: invalid scrollbar style")
	}
	return names[s]
}

// Scrollbar selects a scrollbar style. The default is ScrollbarThin.
func (w *Widget[T]) Scrollbar(style ScrollbarStyle) T {
	w.node.Class("lu-scrollbar").Attr("data-lu-scrollbar", style.name())
	return w.self
}

// ScrollbarWidth sets the scrollbar thickness in pixels in Chromium/WebKit.
// Firefox uses the native thin or auto thickness for the chosen style.
func (w *Widget[T]) ScrollbarWidth(px float64) T {
	w.node.Class("lu-scrollbar").UnsafeCSS("--lu-scrollbar-width", Px(max(3, px)).String())
	return w.self
}

func (w *Widget[T]) ScrollbarRadius(px float64) T {
	w.node.Class("lu-scrollbar").UnsafeCSS("--lu-scrollbar-radius", Px(max(0, px)).String())
	return w.self
}

func (w *Widget[T]) ScrollbarColors(thumb, track Color) T {
	w.node.Class("lu-scrollbar").UnsafeCSS("--lu-scrollbar-thumb", thumb.String()).
		UnsafeCSS("--lu-scrollbar-track", track.String())
	return w.self
}

func (w *Widget[T]) ScrollbarHoverColor(color Color) T {
	w.node.Class("lu-scrollbar").UnsafeCSS("--lu-scrollbar-hover", color.String())
	return w.self
}

// ResetScrollbar removes local overrides and restores the themed default.
func (w *Widget[T]) ResetScrollbar() T {
	w.node.Class("lu-scrollbar").RemoveAttr("data-lu-scrollbar")
	for _, name := range []string{"--lu-scrollbar-width", "--lu-scrollbar-radius", "--lu-scrollbar-thumb", "--lu-scrollbar-track", "--lu-scrollbar-hover"} {
		w.node.RemoveCSS(name)
	}
	return w.self
}
