//go:build js && wasm

package main

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"strconv"
	"time"

	ui "github.com/23jdd/Linear"
)

// All demonstration assets are produced using Go.
func sampleImage() []byte {
	img := image.NewRGBA(image.Rect(0, 0, 240, 120))
	for y := 0; y < 120; y++ {
		for x := 0; x < 240; x++ {
			img.SetRGBA(x, y, color.RGBA{R: uint8(40 + x/2), G: uint8(80 + y), B: uint8(180 + x/4), A: 255})
		}
	}
	var out bytes.Buffer
	_ = png.Encode(&out, img)
	return out.Bytes()
}

func main() {
	ui.SetTitle("Linear - Advanced widgets")
	// Embed an original compact icon directly in the Go application.
	ui.SetIconBytes(ui.ImageSVG, []byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 32 32"><rect width="32" height="32" rx="8" fill="#6366f1"/><path d="M9 8h6v11h8v5H9z" fill="#ffffff"/></svg>`))

	typography := ui.Card("Typography", ui.Column(
		ui.Text("Typed, imperative typography").FontSize(22).FontWeight(ui.WeightBold),
		ui.RichText(
			ui.Span("Hello "),
			ui.Span("World").Bold(true),
			ui.Span(" Go").Color("#00ADD8"),
			ui.Span(" WASM").Italic(true),
			ui.LineBreak(),
			ui.InlineImageBytes(ui.ImagePNG, sampleImage()).WidthPx(32).HeightPx(16).Radius(3).Alt("Gradient"),
			ui.Span(" "),
			ui.Link("Go documentation", "https://go.dev/doc/").NewTab(true),
		).FontSize(18),
		ui.Text("Italic and underlined").Italic(true).Underline(true).Color(ui.RGB(0x818CF8)),
		ui.Text("Monospaced 0123456789").Font(ui.FontMono).LetterSpacing(1),
		ui.Text("Centered multi-line text\nwith controlled line height.").TextAlign(ui.TextCenter).LineHeight(1.7).FillWidth(),
		ui.Text("This single-line text is intentionally much too long to fit in the available space.").WidthPx(240).Ellipsis(true),
		ui.Text("This description wraps across lines, but is capped at two lines. The rest of the text remains in the component.").WidthPx(240).MaxLines(2).Muted(),
	).Gap(10))

	img := ui.ImageBytes(ui.ImagePNG, sampleImage()).Alt("Color gradient created in Go").
		WidthPx(240).HeightPx(120).Fit(ui.FitCover).Radius(12)
	imageCard := ui.Card("Image", img)

	canvas := ui.Canvas(320, 180).Radius(8).TouchGestures(false)
	paint := func() {
		canvas.Draw(func(p *ui.Painter) {
			p.Clear().FillColor(ui.RGB(0x202430)).FillRect(0, 0, 320, 180)
			p.BeginPath().StrokeColor(ui.RGB(0x818CF8)).LineWidth(3).MoveTo(20, 120).LineTo(85, 70).QuadTo(130, 10, 180, 75).LineTo(300, 26).Stroke()
			p.BeginPath().FillColor(ui.RGB(0x51CFA0)).Circle(260, 115, 22).Fill()
			p.Font(14, ui.WeightMedium, "Segoe UI").FillColor(ui.RGB(0xE8EAF1)).FillText("Draw with your pointer", 18, 158)
		})
	}
	paint()
	lastX, lastY := 0.0, 0.0
	drawing := false
	canvas.OnPointerDown(func(e ui.PointerEvent) {
		e.PreventDefault()
		drawing = true
		lastX, lastY = canvas.CanvasPoint(e.X, e.Y)
		canvas.CapturePointer(e.ID)
	}).OnPointerMove(func(e ui.PointerEvent) {
		if !drawing {
			return
		}
		x, y := canvas.CanvasPoint(e.X, e.Y)
		canvas.Draw(func(p *ui.Painter) {
			p.BeginPath().StrokeColor(ui.RGB(0xF5C66D)).LineWidth(3).LineCap(ui.CapRound).MoveTo(lastX, lastY).LineTo(x, y).Stroke()
		})
		lastX, lastY = x, y
	}).OnPointerUp(func(e ui.PointerEvent) { drawing = false; canvas.ReleasePointer(e.ID) }).OnPointerCancel(func(e ui.PointerEvent) { drawing = false })
	canvasCard := ui.Card("Canvas", ui.Column(canvas, ui.Button("Clear").Variant(ui.Secondary).OnClick(paint)).Gap(8))

	inputStatus := ui.Text("Click this box, then press any key or move the mouse.").Muted()
	inputBox := ui.Box(ui.Text("Input target").At(12, 12)).WidthPx(220).HeightPx(70).
		Border(1, ui.RGB(0x818CF8)).Radius(8).Focusable(true)
	inputBox.OnClick(func() { inputBox.Focus() }).OnKeyDown(func(e ui.KeyEvent) { inputStatus.SetText("Key: " + e.Key) }).
		OnMouseMove(func(e ui.MouseEvent) { inputStatus.SetText(fmt.Sprintf("Mouse: %.0f, %.0f", e.LocalX, e.LocalY)) }).
		OnWheel(func(e ui.WheelEvent) { inputStatus.SetText(fmt.Sprintf("Wheel: %.0f", e.DeltaY)) })
	inputCard := ui.Card("Keyboard and mouse", ui.Column(inputBox, inputStatus).Gap(8))

	block := ui.Box().WidthPx(48).HeightPx(48).Background(ui.RGB(0x6366F1)).Radius(10).
		Transition(300*time.Millisecond, ui.TransitionTranslate, ui.TransitionRotate)
	moved := false
	animationCard := ui.Card("Animation and transition", ui.Column(
		ui.Box(block).HeightPx(68),
		ui.Row(ui.Button("Transition").OnClick(func() {
			moved = !moved
			if moved {
				block.Translate(120, 0).Rotate(35)
			} else {
				block.Translate(0, 0).Rotate(0)
			}
		}),
			ui.Button("Pulse").Variant(ui.Secondary).OnClick(func() {
				block.Animate(ui.AnimationOptions{Duration: 600 * time.Millisecond, Easing: ui.EaseInOut}, ui.Frame().Scale(1), ui.Frame().Scale(1.45), ui.Frame().Scale(1))
			})).Gap(8),
	).Gap(8))

	list := ui.VirtualList(100000, 32, func(i int) ui.Component {
		return ui.Row(ui.Text("Issue "+strconv.Itoa(i+1)), ui.Spacer(), ui.Badge("Active").Tone(ui.Success)).Align(ui.AlignCenter).Padding(4).HeightPx(32)
	}).HeightPx(240)
	scrollStyles := []ui.ScrollbarStyle{ui.ScrollbarThin, ui.ScrollbarRounded, ui.ScrollbarHover, ui.ScrollbarClassic, ui.ScrollbarHidden, ui.ScrollbarNative}
	scrollNames := []string{"Thin", "Rounded", "Hover", "Classic", "Hidden", "Native"}
	scrollOptions := make([]ui.Option, 0, len(scrollNames))
	for i, name := range scrollNames {
		scrollOptions = append(scrollOptions, ui.Option{Value: strconv.Itoa(i), Label: name})
	}
	scrollStyle := ui.Select("Scrollbar", scrollOptions...).SetValue("0").OnChange(func(value string) {
		if i, err := strconv.Atoi(value); err == nil && i >= 0 && i < len(scrollStyles) {
			list.Scrollbar(scrollStyles[i]).RefreshViewport()
		}
	})
	virtualCard := ui.Card("Virtual list", ui.Column(ui.Text("100,000 records"), scrollStyle, list,
		ui.Button("Jump to 50,000").OnClick(func() { list.ScrollTo(49999) })).Gap(8))

	outlet := ui.Router(
		ui.Route{Path: "/", View: func(ctx ui.RouteContext) ui.Component { return ui.Text("Home") }},
		ui.Route{Path: "/details/:id", View: func(ctx ui.RouteContext) ui.Component { return ui.Text("Issue " + ctx.Params["id"]) }},
	)
	routingCard := ui.Card("Router", ui.Column(
		ui.Row(ui.RouteLink("Home", "/"), ui.RouteLink("Issue 42", "/details/42"), ui.Link("Go docs", "https://go.dev/doc/").NewTab(true), ui.Button("Back").Variant(ui.Secondary).OnClick(ui.Back)).Align(ui.AlignCenter).Wrap(true).Gap(12), outlet,
	).Gap(12))

	themeCard := ui.Card("Theme", ui.Row(
		ui.Button("Custom palette").OnClick(func() {
			ui.SetThemePalette(ui.ThemePalette{
				Accent: ui.RGB(0x16856C), AccentHover: ui.RGB(0x0F755E), Focus: ui.RGB(0x39BFA0), Radius: 14, RadiusSet: true,
			})
		}),
		ui.Button("Reset").Variant(ui.Secondary).OnClick(ui.ResetThemePalette),
		ui.ThemeToggle(),
	).Wrap(true).Gap(8))

	shadow := ui.BoxShadow{OffsetY: ui.Px(6), Blur: ui.Px(18), Color: ui.RGBA(0x00000040)}
	linear := ui.Box(ui.Text("Hover and press").At(16, 16)).
		FillWidth().HeightPx(96).Radius(12).Color(ui.RGB(0xFFFFFF)).
		BackgroundGradient(ui.LinearGradient(120,
			ui.Stop(ui.RGB(0x6466F1)), ui.Stop(ui.RGB(0x8B5CF6)))).
		Shadow(shadow).PointerCursor(true).
		Transition(150*time.Millisecond, ui.TransitionScale, ui.TransitionShadow).
		HoverStyle(ui.Style().Scale(1.02).
			Shadow(ui.BoxShadow{OffsetY: ui.Px(10), Blur: ui.Px(24), Color: ui.RGBA(0x6366F166)})).
		PressedStyle(ui.Style().Scale(0.96))
	radial := ui.Box(ui.Text("Radial gradient").At(16, 16)).
		FillWidth().HeightPx(96).Radius(12).Color(ui.RGB(0xFFFFFF)).
		BackgroundGradient(ui.RadialGradientAt(ui.Percent(25), ui.Percent(25),
			ui.Stop(ui.RGB(0x3B82F6)), ui.Stop(ui.RGB(0x172554))))
	measurement := ui.Text("Waiting for layout...").Muted()
	linear.OnSizeChanged(func(size ui.LayoutSize) {
		r := linear.Bounds()
		measurement.SetText(fmt.Sprintf("Layout: %.1f × %.1f px | Bounds: %.1f, %.1f", size.Width, size.Height, r.X, r.Y))
	})
	appearanceCard := ui.Card("Appearance and measurement", ui.Column(
		linear, radial, measurement,
		ui.Button("Measure bounds").Variant(ui.Secondary).OnClick(func() {
			r := linear.Bounds()
			ui.Toast(fmt.Sprintf("Viewport: %.1f, %.1f — %.1f × %.1f", r.X, r.Y, r.Width, r.Height))
		}),
	).Gap(14))

	ui.Run(ui.Container(ui.Column(ui.Header("Advanced widgets"), ui.Grid(2, typography, imageCard, canvasCard, inputCard, animationCard, virtualCard, routingCard, themeCard, appearanceCard).Gap(16)).Gap(16)).Padding(24))
}
