//go:build js && wasm

package ui

import (
	"syscall/js"
	"testing"

	"github.com/23jdd/dom"
)

func TestSliderTextAndAccentColors(t *testing.T) {
	r := Slider("R").MaxWidth(Px(300)).Range(0, 255).SetValue(128).Color(RGB(0xff0000)).AccentColor(RGB(0xff0000))
	g := Slider("G").Range(0, 255).Color(RGB(0x00ff00)).AccentColor(RGB(0x00ff00))
	b := Slider("B").Range(0, 255).Color(RGB(0x0000ff)).AccentColor(RGB(0x0000ff))
	defaultSlider := Slider("Default")
	Mount(Column(r, g, b, defaultSlider))
	computed := func(node dom.Element, property string) string {
		return js.Global().Call("getComputedStyle", node.JSValue()).Call("getPropertyValue", property).String()
	}
	for _, tc := range []struct {
		slider *SliderWidget
		want   string
	}{
		{r, "rgb(255, 0, 0)"}, {g, "rgb(0, 255, 0)"}, {b, "rgb(0, 0, 255)"},
	} {
		if got := computed(tc.slider.label, "color"); got != tc.want {
			t.Fatalf("label color = %q, want %q", got, tc.want)
		}
		if got := computed(tc.slider.output, "color"); got != tc.want {
			t.Fatalf("value color = %q, want %q", got, tc.want)
		}
		if got := computed(tc.slider.control, "accent-color"); got != tc.want {
			t.Fatalf("accent color = %q, want %q", got, tc.want)
		}
	}
	r.Color(RGB(0x0000ff)).SetValue(200)
	if computed(r.label, "color") != "rgb(0, 0, 255)" || computed(r.output, "color") != "rgb(0, 0, 255)" ||
		computed(r.control, "accent-color") != "rgb(255, 0, 0)" || r.Value() != 200 {
		t.Fatal("updating slider text color or value changed its accent")
	}
	r.AccentColor(RGB(0x00ff00))
	if computed(r.control, "accent-color") != "rgb(0, 255, 0)" || computed(r.output, "color") != "rgb(0, 0, 255)" {
		t.Fatal("updating slider accent affected text color")
	}
	r.ClearColor().ClearAccentColor()
	if computed(r.label, "color") != computed(defaultSlider.label, "color") ||
		computed(r.output, "color") != computed(defaultSlider.output, "color") ||
		computed(r.control, "accent-color") != computed(defaultSlider.control, "accent-color") {
		t.Fatal("clearing colors must restore theme defaults")
	}
}
