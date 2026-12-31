//go:build js && wasm

package ui

import (
	"strings"
	"syscall/js"

	"github.com/23jdd/dom"
)

// Inline is a text-flow component that can participate in RichText.
// Span, Link, LineBreak and Image are inline; layout containers and form
// controls are not.
type Inline interface {
	Component
	inline()
}

// SpanWidget is a retained text run. Its attributes and text can be changed
// independently after mounting without rebuilding the surrounding RichText.
type SpanWidget struct{ *Widget[*SpanWidget] }

func (w *SpanWidget) inline()  {}
func (w *LinkWidget) inline()  {}
func (w *ImageWidget) inline() {}

// LineBreakWidget is a native forced line break in an inline text flow.
type LineBreakWidget struct{ *Widget[*LineBreakWidget] }

func (w *LineBreakWidget) inline() {}

func LineBreak() *LineBreakWidget {
	w := &LineBreakWidget{}
	w.Widget = widget(dom.Create("br"), w)
	return w
}

// InlineImage creates a native image with an inline-block layout, vertically
// centered on its adjacent text. The default height is one em; the ordinary
// Image methods (WidthPx, HeightPx, Alt, SetSource, etc.) remain available.
func InlineImage(source string) *ImageWidget {
	w := Image(source)
	w.node.Class("lu-inline-image")
	return w
}

func InlineImageBytes(format ImageFormat, data []byte) *ImageWidget {
	return InlineImage("").SetBytes(format, data)
}

// Span creates an inline run. Whitespace is preserved by its RichText parent.
func Span(value string) *SpanWidget {
	w := &SpanWidget{}
	w.Widget = widget(span("lu-rich-span").Text(value), w)
	return w
}

func (w *SpanWidget) SetText(value string) *SpanWidget { w.node.Text(value); return w }
func (w *SpanWidget) Text() string                     { return w.node.GetText() }

// Bold selects bold or normal weight for this run.
func (w *SpanWidget) Bold(enabled bool) *SpanWidget {
	if enabled {
		return w.FontWeight(WeightBold)
	}
	return w.FontWeight(WeightNormal)
}

// Color accepts a validated hexadecimal color (#RGB, #RGBA, #RRGGBB or
// #RRGGBBAA). Use ColorValue for the project's typed RGB/RGBA constructors.
func (w *SpanWidget) Color(hex string) *SpanWidget {
	color, err := dom.Hex(hex)
	if err != nil {
		panic(err)
	}
	return w.ColorValue(color)
}

func (w *SpanWidget) ColorValue(value Color) *SpanWidget { return w.Widget.Color(value) }

// StrikeThrough toggles a line through this run.
func (w *SpanWidget) StrikeThrough(enabled bool) *SpanWidget {
	if enabled {
		return w.Decoration(DecorationStrikeThrough)
	}
	return w.Decoration(DecorationNone)
}

// RichTextWidget lays out native inline text runs and links as one paragraph.
// The root is a regular component and supports the common Widget attributes.
type RichTextWidget struct{ *Widget[*RichTextWidget] }

func RichText(items ...Inline) *RichTextWidget {
	w := &RichTextWidget{}
	w.Widget = widget(span("lu-rich-text"), w)
	return w.SetSpans(items...)
}

func inlineChildren(items []Inline) []dom.Element {
	nodes := make([]dom.Element, 0, len(items))
	for _, item := range items {
		if item != nil {
			nodes = append(nodes, item.element())
		}
	}
	return nodes
}

// SetSpans replaces the contents, preserving retained instances included in
// the new list. Removed runs have their resources released by dom.
func (w *RichTextWidget) SetSpans(items ...Inline) *RichTextWidget {
	replaceComponentChildren(w.node, inlineChildren(items)...)
	return w
}

func (w *RichTextWidget) Add(items ...Inline) *RichTextWidget {
	w.node.Children(inlineChildren(items)...)
	return w
}
func (w *RichTextWidget) Clear() *RichTextWidget { clearComponentChildren(w.node); return w }

// SetText replaces all runs with plain text. To preserve styling, update the
// individual SpanWidget using SetText instead.
func (w *RichTextWidget) SetText(value string) *RichTextWidget {
	return w.SetSpans(Span(value))
}

// Text extracts plain text, representing explicit line breaks as newlines and
// inline images using their alternative text.
func (w *RichTextWidget) Text() string {
	var out strings.Builder
	writeInlineText(&out, w.node.JSValue())
	return out.String()
}

func writeInlineText(out *strings.Builder, node js.Value) {
	switch node.Get("nodeType").Int() {
	case 3: // Text node
		out.WriteString(node.Get("nodeValue").String())
	case 1: // Element
		switch node.Get("tagName").String() {
		case "BR":
			out.WriteByte('\n')
			return
		case "IMG":
			out.WriteString(node.Get("alt").String())
			return
		}
		children := node.Get("childNodes")
		for i := 0; i < children.Length(); i++ {
			writeInlineText(out, children.Index(i))
		}
	}
}

func (w *RichTextWidget) Selectable(enabled bool) *RichTextWidget {
	if enabled {
		w.node.UnsafeCSS("user-select", "text")
	} else {
		w.node.UnsafeCSS("user-select", "none")
	}
	return w
}

// Ellipsis and MaxLines apply truncation to the entire paragraph, not its
// individual runs.
func (w *RichTextWidget) Ellipsis(enabled bool) *RichTextWidget {
	setTextEllipsis(w.node, enabled)
	return w
}
func (w *RichTextWidget) MaxLines(lines int) *RichTextWidget {
	setTextMaxLines(w.node, lines)
	return w
}
