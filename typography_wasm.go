//go:build js && wasm

package ui

import "github.com/23jdd/dom"

type FontWeight = dom.FontWeight

const (
	WeightThin       = dom.WeightThin
	WeightExtraLight = dom.WeightExtraLight
	WeightLight      = dom.WeightLight
	WeightNormal     = dom.WeightNormal
	WeightMedium     = dom.WeightMedium
	WeightSemibold   = dom.WeightSemibold
	WeightBold       = dom.WeightBold
	WeightExtraBold  = dom.WeightExtraBold
	WeightBlack      = dom.WeightBlack
)

type TextAlignment uint8

const (
	TextLeft TextAlignment = iota
	TextCenter
	TextRight
	TextJustify
)

type TextDecoration uint8

const (
	DecorationNone TextDecoration = iota
	DecorationUnderline
	DecorationOverline
	DecorationStrikeThrough
)

type TextWrap uint8

const (
	WrapNormal TextWrap = iota
	WrapNone
	WrapPreserve
	WrapAnywhere
)

type FontKind uint8

const (
	FontSans FontKind = iota
	FontSerif
	FontMono
)

func (w *Widget[T]) FontFamily(names ...string) T {
	if len(names) == 0 {
		w.node.RemoveCSS("font-family")
	} else {
		w.node.FontFamily(dom.FontFamilies(names...))
	}
	return w.self
}
func (w *Widget[T]) Font(kind FontKind) T {
	switch kind {
	case FontMono:
		w.node.FontMono()
	case FontSerif:
		w.node.FontSerif()
	default:
		w.node.FontSans()
	}
	return w.self
}
func (w *Widget[T]) FontWeight(value FontWeight) T { w.node.FontWeight(value); return w.self }
func (w *Widget[T]) Italic(enabled bool) T {
	if enabled {
		w.node.Italic()
	} else {
		w.node.NotItalic()
	}
	return w.self
}
func (w *Widget[T]) TextAlign(value TextAlignment) T {
	switch value {
	case TextCenter:
		w.node.TextCenter()
	case TextRight:
		w.node.TextRight()
	case TextJustify:
		w.node.TextJustify()
	default:
		w.node.TextLeft()
	}
	return w.self
}
func (w *Widget[T]) LineHeight(multiplier float64) T {
	w.node.Leading(max(0, multiplier))
	return w.self
}
func (w *Widget[T]) LetterSpacing(px float64) T { w.node.Tracking(Px(px)); return w.self }
func (w *Widget[T]) TextIndent(px float64) T    { w.node.TextIndent(Px(px)); return w.self }
func (w *Widget[T]) Decoration(value TextDecoration) T {
	switch value {
	case DecorationUnderline:
		w.node.Underline()
	case DecorationOverline:
		w.node.Overline()
	case DecorationStrikeThrough:
		w.node.LineThrough()
	default:
		w.node.NoUnderline()
	}
	return w.self
}
func (w *Widget[T]) Underline(enabled bool) T {
	if enabled {
		return w.Decoration(DecorationUnderline)
	}
	return w.Decoration(DecorationNone)
}
func (w *Widget[T]) DecorationColor(color Color) T { w.node.DecorationColor(color); return w.self }
func (w *Widget[T]) WrapText(mode TextWrap) T {
	w.node.BreakNormal()
	switch mode {
	case WrapNone:
		w.node.WhitespaceNowrap()
	case WrapPreserve:
		w.node.WhitespacePreWrap()
	case WrapAnywhere:
		w.node.WhitespacePreWrap().BreakAnywhere()
	default:
		w.node.WhitespaceNormal()
	}
	return w.self
}
func (w *TextWidget) SetMuted(enabled bool) *TextWidget {
	w.node.ToggleClass("lu-muted", enabled)
	return w
}
func (w *TextWidget) Ellipsis(enabled bool) *TextWidget {
	setTextEllipsis(w.node, enabled)
	return w
}
func setTextEllipsis(node dom.Element, enabled bool) {
	setTextMaxLines(node, 0)
	if enabled {
		node.InlineBlock().Truncate()
	} else {
		for _, p := range []string{"display", "overflow", "text-overflow", "white-space"} {
			node.RemoveCSS(p)
		}
	}
}
func (w *TextWidget) MaxLines(lines int) *TextWidget {
	setTextMaxLines(w.node, lines)
	return w
}
func setTextMaxLines(node dom.Element, lines int) {
	for _, p := range []string{"display", "overflow", "text-overflow", "white-space", "-webkit-line-clamp", "-webkit-box-orient", "line-clamp"} {
		node.RemoveCSS(p)
	}
	if lines > 0 {
		node.WhitespacePreWrap().LineClamp(lines)
	}
}
func (w *TextWidget) Selectable(enabled bool) *TextWidget {
	if enabled {
		w.node.UnsafeCSS("user-select", "text")
	} else {
		w.node.UnsafeCSS("user-select", "none")
	}
	return w
}
