//go:build js && wasm

package ui

import (
	"strings"

	"github.com/23jdd/dom"
)

// ClipShape represents a geometric clipping path. Its zero value disables clipping.
// Applications cannot construct arbitrary CSS strings.
type ClipShape struct {
	native  dom.ClipShape
	ellipse string
}

// ClipPoint is a vertex expressed in pixels or relative percentages.
type ClipPoint = dom.ClipPoint

// CircleClip defines a circle of the specified radius centered at (x, y).
func CircleClip(radius, x, y DefiniteLength) ClipShape {
	return ClipShape{native: dom.CircleClip(radius, x, y)}
}

// EllipseClip defines an ellipse centered at (x, y).
// dom v0.1.0 does not expose an ellipse constructor, so the CSS is assembled
// internally from the same typed lengths as the other shapes.
func EllipseClip(rx, ry, x, y DefiniteLength) ClipShape {
	if strings.HasPrefix(rx.String(), "-") || strings.HasPrefix(ry.String(), "-") {
		panic("ui: ellipse radii must be nonnegative")
	}
	return ClipShape{
		ellipse: "ellipse(" + rx.String() + " " + ry.String() + " at " + x.String() + " " + y.String() + ")",
	}
}

// InsetClip clips the four edges inward by the given lengths.
func InsetClip(top, right, bottom, left DefiniteLength) ClipShape {
	return ClipShape{native: dom.InsetClip(top, right, bottom, left)}
}

// PolygonClip connects at least three points to form a clipping polygon.
func PolygonClip(points ...ClipPoint) ClipShape {
	return ClipShape{native: dom.PolygonClip(points...)}
}

// ClipPath clips the entire widget and its descendants to shape, without changing
// their layout bounds. It is independent of Box.Clip (overflow clipping).
func (w *Widget[T]) ClipPath(shape ClipShape) T {
	if shape.ellipse != "" {
		// Use the same managed declaration as the native shapes. An inline
		// style would override subsequent ClipPath and ClearClipPath calls.
		w.node.Apply(dom.Styles().UnsafeCSS("clip-path", shape.ellipse))
	} else {
		w.node.ClipPath(shape.native)
	}
	return w.self
}

// ClearClipPath restores the unmasked widget, without changing overflow clipping.
func (w *Widget[T]) ClearClipPath() T {
	return w.ClipPath(ClipShape{})
}
