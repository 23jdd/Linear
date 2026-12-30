//go:build js && wasm

package ui

import (
	"bytes"
	"image"
	"image/png"
	"strings"
	"syscall/js"
	"testing"
	"time"
)

func computedStyle(el Component, property string) string {
	return js.Global().Call("getComputedStyle", el.element().JSValue()).Call("getPropertyValue", property).String()
}
func TestTypographyAndImage(t *testing.T) {
	label := Text("Text").FontSize(20).FontWeight(WeightBold).Italic(true).TextAlign(TextCenter).LetterSpacing(1).WidthPx(100).Ellipsis(true)
	var data bytes.Buffer
	if err := png.Encode(&data, image.NewRGBA(image.Rect(0, 0, 1, 1))); err != nil {
		t.Fatal(err)
	}
	img := ImageBytes(ImagePNG, data.Bytes()).Alt("example").Fit(FitCover)
	Mount(Column(label, img))
	if computedStyle(label, "font-size") != "20px" || computedStyle(label, "font-weight") != "700" ||
		computedStyle(label, "font-style") != "italic" || computedStyle(label, "text-overflow") != "ellipsis" {
		t.Fatal("text styling was not applied")
	}
	label.MaxLines(2)
	if computedStyle(label, "-webkit-line-clamp") != "2" {
		t.Fatal("line clamp not applied")
	}
	if !strings.HasPrefix(img.Source(), "data:image/png;base64,") || computedStyle(img, "object-fit") != "cover" {
		t.Fatal("image source or fit not applied")
	}
}
func TestCanvasDraw(t *testing.T) {
	canvas := Canvas(16, 16)
	Mount(canvas)
	canvas.Draw(func(p *Painter) { p.Clear().FillColor(RGB(0xFF0000)).FillRect(0, 0, 16, 16) })
	pixel := canvas.ctx.Call("getImageData", 8, 8, 1, 1).Get("data")
	if pixel.Index(0).Int() != 255 || pixel.Index(1).Int() != 0 || pixel.Index(3).Int() != 255 {
		t.Fatal("canvas draw did not change pixels")
	}
	canvas.Clear()
	if canvas.ctx.Call("getImageData", 8, 8, 1, 1).Get("data").Index(3).Int() != 0 {
		t.Fatal("clear did not erase bitmap")
	}
}
func TestKeyboardAndMouseEvents(t *testing.T) {
	box := Box().Focusable(true).WidthPx(100).HeightPx(100)
	key := ""
	buttons := 0
	box.OnKeyDown(func(e KeyEvent) { key = e.Key; e.PreventDefault() }).OnMouseMove(func(e MouseEvent) { buttons = e.Buttons })
	Mount(box)
	k := js.Global().Get("KeyboardEvent").New("keydown", map[string]any{"key": "Enter", "bubbles": true, "cancelable": true})
	box.node.JSValue().Call("dispatchEvent", k)
	m := js.Global().Get("MouseEvent").New("mousemove", map[string]any{"buttons": 1, "clientX": 12, "clientY": 12, "bubbles": true})
	box.node.JSValue().Call("dispatchEvent", m)
	if key != KeyEnter || !k.Get("defaultPrevented").Bool() || buttons != 1 {
		t.Fatal("input event callback or preventDefault failed")
	}
}
func TestAnimationAndTheme(t *testing.T) {
	box := Box().WidthPx(60).HeightPx(60).Transition(200*time.Millisecond, TransitionOpacity)
	Mount(box)
	if computedStyle(box, "transition-property") != "opacity" {
		t.Fatal("transition property not applied")
	}
	a := box.Animate(AnimationOptions{Duration: time.Second}, Frame().Opacity(1), Frame().Opacity(0))
	a.Pause().Seek(500 * time.Millisecond)
	a.Cancel()
	SetThemePalette(ThemePalette{Accent: RGB(0x123456), Radius: 9, RadiusSet: true})
	defer ResetThemePalette()
	if v := computedStyle(box, "--lu-primary"); strings.TrimSpace(v) != "#123456" {
		t.Fatalf("custom palette = %q", v)
	}
}
func TestVirtualListWindow(t *testing.T) {
	list := VirtualList(10000, 32, func(i int) Component { return Text(str(i)) }).HeightPx(160).Overscan(2)
	Mount(list)
	list.RefreshViewport()
	if n := list.RenderedCount(); n > 12 || n == 0 {
		t.Fatalf("rendered %d of 10000", n)
	}
	list.ScrollTo(5000)
	first, end := list.RenderedRange()
	if first > 5000 || end <= 5000 || list.RenderedCount() > 12 {
		t.Fatalf("invalid render window %d:%d", first, end)
	}
	list.SetCount(3)
	if list.RenderedCount() != 3 {
		t.Fatalf("reduced list rendered %d rows", list.RenderedCount())
	}
}
func TestRouterNavigation(t *testing.T) {
	old := CurrentLocation().Href
	defer func() { _ = ReplaceLocation(old) }()
	router := Router(
		Route{Path: "/", View: func(ctx RouteContext) Component { return Label("Home") }},
		Route{Path: "/detail/:id", View: func(ctx RouteContext) Component { return Label(ctx.Params["id"] + ":" + ctx.Query.Get("name")) }},
	)
	Mount(router)
	if err := router.Replace("/detail/42?name=hello"); err != nil {
		t.Fatal(err)
	}
	if router.node.GetText() != "42:hello" {
		t.Fatalf("route view: %q", router.node.GetText())
	}
	router.Close()
	if err := ReplaceLocation("/"); err != nil {
		t.Fatal(err)
	}
	if router.node.GetText() != "" {
		t.Fatal("closed router should not receive new routes")
	}
}
