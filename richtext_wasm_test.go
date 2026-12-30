//go:build js && wasm

package ui

import (
	"syscall/js"
	"testing"
)

var _ Component = (*RichTextWidget)(nil)
var _ Inline = (*SpanWidget)(nil)
var _ Inline = (*LinkWidget)(nil)
var _ Inline = (*LineBreakWidget)(nil)
var _ Inline = (*ImageWidget)(nil)

func TestRichTextInlineRuns(t *testing.T) {
	word := Span("World").Bold(true)
	colored := Span(" Go").Color("#00ADD8")
	italic := Span(" WASM").Italic(true)
	link := Link(" docs", "/docs")
	rich := RichText(Span("Hello "), word, colored, italic, link).FontSize(18)
	Mount(rich)
	if rich.Text() != "Hello World Go WASM docs" {
		t.Fatalf("incorrect text or whitespace: %q", rich.Text())
	}
	computed := func(w *SpanWidget, property string) string {
		return js.Global().Call("getComputedStyle", w.node.JSValue()).Call("getPropertyValue", property).String()
	}
	if got := computed(word, "font-weight"); got != "700" && got != "bold" {
		t.Fatalf("incorrect bold weight: %q", got)
	}
	if got := computed(colored, "color"); got != "rgb(0, 173, 216)" {
		t.Fatalf("incorrect color: %q", got)
	}
	if computed(italic, "font-style") != "italic" || computed(word, "display") != "inline" {
		t.Fatal("text styles or native inline flow not applied")
	}
	if node := rich.node.JSValue().Call("querySelector", "a"); !node.Equal(link.node.JSValue()) {
		t.Fatal("link lost native anchor semantics")
	}
}

func TestRichTextRetainedUpdate(t *testing.T) {
	count := Span("0").ColorValue(RGB(0x6366F1)).Bold(true)
	label := RichText(Span("Count: "), count)
	Mount(label)
	original := count.node.JSValue()
	count.SetText("12").Bold(false)
	if label.Text() != "Count: 12" || !count.node.JSValue().Equal(original) {
		t.Fatal("changing a span should update it in place")
	}
	label.SetSpans(count, Span(" items"))
	if label.Text() != "12 items" || !label.node.JSValue().Get("firstChild").Equal(original) {
		t.Fatal("SetSpans did not retain the supplied node")
	}
	label.Add(Span(" <b>literal</b>"))
	if label.Text() != "12 items <b>literal</b>" || !label.node.JSValue().Call("querySelector", "b").IsNull() {
		t.Fatal("text must not be interpreted as HTML")
	}
	label.SetText("plain")
	if label.Text() != "plain" {
		t.Fatal("SetText did not replace runs")
	}
	label.Clear()
	if label.Text() != "" {
		t.Fatal("Clear did not remove text")
	}
}

func TestSpanRejectsNonHexColor(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("non-hex input should be rejected")
		}
	}()
	Span("bad").Color("red;display:none")
}

func TestRichTextLineBreakAndInlineImage(t *testing.T) {
	img := InlineImage("").Alt("Logo").WidthPx(20).HeightPx(16)
	breakLine := LineBreak()
	rich := RichText(Span("First"), breakLine, img, Span(" second"))
	Mount(rich)
	if rich.Text() != "First\nLogo second" {
		t.Fatalf("inline plain-text representation mismatch: %q", rich.Text())
	}
	if !rich.node.JSValue().Call("querySelector", "br").Equal(breakLine.node.JSValue()) {
		t.Fatal("missing native line break")
	}
	style := js.Global().Call("getComputedStyle", img.node.JSValue())
	if style.Get("display").String() != "inline-block" || style.Get("verticalAlign").String() != "middle" ||
		style.Get("width").String() != "20px" || style.Get("height").String() != "16px" {
		t.Fatal("inline image layout or explicitly specified dimensions not applied")
	}
	img.Alt("Updated")
	if rich.Text() != "First\nUpdated second" {
		t.Fatal("updated alt text not reflected")
	}
}
