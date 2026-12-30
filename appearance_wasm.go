//go:build js && wasm

package ui

import (
	"math"
	"strconv"
	"strings"

	"github.com/23jdd/dom"
)

// Gradient is a typed background gradient. Its zero value removes the image.
type Gradient struct{ image dom.ImageValue }
type ColorStop = dom.ColorStop

// Stop positions a color automatically between the surrounding stops.
func Stop(color Color) ColorStop { return dom.Stop(color) }

// StopAt positions a color explicitly, for example Percent(40) or Px(50).
func StopAt(color Color, position DefiniteLength) ColorStop {
	return dom.StopAt(color, position)
}

// LinearGradient takes an angle in degrees (90 points right, 180 points down).
// All gradient constructors require at least two color stops.
func LinearGradient(degrees float64, stops ...ColorStop) Gradient {
	return Gradient{dom.LinearGradient(dom.Deg(degrees), stops...)}
}

// RadialGradient creates a circular gradient centered in the widget.
func RadialGradient(stops ...ColorStop) Gradient {
	return Gradient{dom.RadialGradient(stops...)}
}

// RadialGradientAt positions the center using typed lengths or percentages.
func RadialGradientAt(x, y DefiniteLength, stops ...ColorStop) Gradient {
	return Gradient{dom.RadialGradientAt(x, y, stops...)}
}

// BackgroundGradient sets the background image independently of the solid
// Background color, which remains visible underneath translucent stops.
func (w *Widget[T]) BackgroundGradient(value Gradient) T {
	w.node.BgImage(value.image)
	return w.self
}

func (w *Widget[T]) ClearGradient() T {
	w.node.RemoveCSS("background-image")
	return w.self
}

// BoxShadow describes an outer or inset shadow using typed lengths and color.
type BoxShadow = dom.BoxShadow

// Shadow replaces the box's shadow layers. No arguments explicitly hides shadows.
func (w *Widget[T]) Shadow(shadows ...BoxShadow) T {
	w.node.Shadow(shadows...)
	return w.self
}

// ClearShadow restores the widget's default/theme shadow.
func (w *Widget[T]) ClearShadow() T {
	w.node.RemoveCSS("box-shadow")
	return w.self
}

// WidgetStyle is an immutable, partial appearance override for a widget state.
// It never changes the widget's ordinary properties or event callbacks.
type WidgetStyle struct{ values map[string]string }

func Style() WidgetStyle { return WidgetStyle{} }

func (s WidgetStyle) with(property, value string) WidgetStyle {
	values := make(map[string]string, len(s.values)+1)
	for name, current := range s.values {
		values[name] = current
	}
	values[property] = value
	return WidgetStyle{values: values}
}

// Background uses a solid color and hides any background gradient in this state.
func (s WidgetStyle) Background(value Color) WidgetStyle {
	return s.with("background-color", value.String()).with("background-image", "none")
}

func (s WidgetStyle) BackgroundGradient(value Gradient) WidgetStyle {
	return s.with("background-image", value.image.String())
}
func (s WidgetStyle) Color(value Color) WidgetStyle {
	return s.with("color", value.String())
}
func (s WidgetStyle) BorderColor(value Color) WidgetStyle {
	return s.with("border-color", value.String())
}
func (s WidgetStyle) Radius(px float64) WidgetStyle {
	return s.with("border-radius", Px(max(0, px)).String())
}
func (s WidgetStyle) Opacity(value float64) WidgetStyle {
	return s.with("opacity", appearanceNumber(min(max(value, 0), 1)))
}
func (s WidgetStyle) Scale(value float64) WidgetStyle {
	return s.with("scale", appearanceNumber(value))
}
func (s WidgetStyle) Translate(x, y float64) WidgetStyle {
	return s.with("translate", Px(x).String()+" "+Px(y).String())
}
func (s WidgetStyle) Rotate(degrees float64) WidgetStyle {
	return s.with("rotate", dom.Deg(degrees).String())
}
func (s WidgetStyle) Shadow(shadows ...BoxShadow) WidgetStyle {
	if len(shadows) == 0 {
		return s.with("box-shadow", "none")
	}
	values := make([]string, len(shadows))
	for i, shadow := range shadows {
		values[i] = shadow.String()
	}
	return s.with("box-shadow", strings.Join(values, ", "))
}

func appearanceNumber(value float64) string {
	if math.IsNaN(value) || math.IsInf(value, 0) {
		panic("ui: invalid appearance value")
	}
	return strconv.FormatFloat(value, 'f', -1, 64)
}

var stateProperties = [...]string{
	"background-color", "background-image", "color", "border-color", "border-radius",
	"opacity", "scale", "translate", "rotate", "box-shadow",
}

// stateAppearanceCSS is a fixed-size stylesheet shared by all widgets. The
// per-widget typed values live on their root node, not in generated rules.
// A property marker prevents inherited custom properties from styling children.
// Pressed rules come last, so they override overlapping hover properties.
func stateAppearanceCSS() string {
	var out strings.Builder
	for _, state := range []struct{ name, selector string }{
		{"hover", ":hover"}, {"pressed", ":active"},
	} {
		if state.name == "hover" {
			out.WriteString("@media (hover:hover){")
		}
		for _, property := range stateProperties {
			name := "lu-" + state.name + "-" + property
			out.WriteString("[data-" + name + "]" + state.selector +
				":not(:disabled):not([aria-disabled=\"true\"]){" +
				property + ":var(--" + name + ")!important;}\n")
		}
		if state.name == "hover" {
			out.WriteString("}\n")
		}
	}
	return out.String()
}

func (w *Widget[T]) stateAppearance(state string, style WidgetStyle) T {
	// Install even for dialogs opened before Run. Mount reuses the same sheet.
	installTheme()
	for _, property := range stateProperties {
		name := "lu-" + state + "-" + property
		if value, ok := style.values[property]; ok {
			w.node.Attr("data-"+name, "").UnsafeCSS("--"+name, value)
		} else if w.node.HasAttr("data-" + name) {
			w.node.RemoveAttr("data-" + name).RemoveCSS("--" + name)
		}
	}
	return w.self
}

// HoverStyle replaces the partial appearance while a hover-capable pointer is
// over the widget. Empty Style() restores the built-in hover appearance.
func (w *Widget[T]) HoverStyle(style WidgetStyle) T {
	return w.stateAppearance("hover", style)
}

// PressedStyle replaces the partial appearance while the widget is natively active.
// Pressed takes precedence over hover for properties that both specify.
func (w *Widget[T]) PressedStyle(style WidgetStyle) T {
	return w.stateAppearance("pressed", style)
}

func (w *Widget[T]) ClearHoverStyle() T   { return w.HoverStyle(Style()) }
func (w *Widget[T]) ClearPressedStyle() T { return w.PressedStyle(Style()) }
