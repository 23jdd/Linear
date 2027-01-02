//go:build js && wasm

package main

import (
	_ "embed"
	"fmt"
	"strings"
	"time"

	ui "github.com/23jdd/Linear"
	"github.com/23jdd/Linear/desktop/examples/starter/frontend/bindings"
)

//go:embed logo.svg
var logo []byte

func main() {
	ui.SetTitle("linear-starter")
	ui.SetIconBytes(ui.ImageSVG, logo)
	ui.SetTheme(ui.System)

	name := ui.Input("Your name").Placeholder("Enter your name").FillWidth().Grow(1)
	greeting := ui.Text("Ready when you are.").FontSize(23).Bold()
	status := ui.Text("Send your first request to the native Go process.").Muted().FontSize(12)
	platform := ui.Text("—").Bold()
	version := ui.Text("—").Bold()
	latency := ui.Text("—").Bold()
	button := ui.Button("Say hello").Icon(ui.IconArrowRight).Shrink(0)

	// A regular Go callback directly updates the existing widgets. No rendering
	// pass or state binding is needed; only the RPC runs in a goroutine.
	busy := false
	send := func() {
		if busy {
			return
		}
		value := strings.TrimSpace(name.Value())
		if value == "" {
			status.SetText("Please enter your name first.")
			name.Focus()
			return
		}
		busy = true
		button.SetLoading(true)
		status.SetText("Calling Native Go…")
		start := time.Now()
		go func() {
			defer func() {
				busy = false
				button.SetLoading(false)
			}()
			result, err := bindings.StarterService.Greet(value)
			if err != nil {
				status.SetText(err.Error())
				return
			}
			greeting.SetText(result.Message)
			platform.SetText(result.Platform + "/" + result.Architecture)
			version.SetText(result.GoVersion)
			latency.SetText(fmt.Sprintf("%.1f ms", float64(time.Since(start).Microseconds())/1000))
			status.SetText("Native response received via HTTP + MessagePack.")
		}()
	}
	button.OnClick(send)
	name.OnKeyDown(func(e ui.KeyEvent) {
		if e.Key == "Enter" && !e.Composing {
			send()
		}
	})

	metric := func(label string, value *ui.TextWidget) ui.Component {
		return ui.Column(ui.Text(label).Muted().FontSize(11), value).Gap(6).Grow(1)
	}

	ui.Run(ui.Column(
		ui.Row(
			ui.ImageBytes(ui.ImageSVG, logo).WidthPx(34).HeightPx(34),
			ui.Text("Linear Desktop").Bold().FontSize(15),
			ui.Spacer(),
			ui.ThemeSelect().WidthPx(126),
		).Align(ui.AlignCenter).Gap(10).Padding(18),
		ui.Separator(),
		ui.Scroll(ui.Container(ui.Column(
			ui.Column(
				ui.ImageBytes(ui.ImageSVG, logo).WidthPx(80).HeightPx(80),
				ui.Heading("Hello from Go.").FontSize(34).Bold(),
				ui.Text("Your first app, written entirely in Go.").Muted().FontSize(14),
			).Align(ui.AlignCenter).Gap(8).PaddingTop(8).PaddingBottom(12),
			ui.Card("Try a native call", ui.Column(
				ui.Row(name, button).Align(ui.AlignEnd).Gap(10).Wrap(true),
				ui.Separator(),
				greeting,
				status,
			).Gap(12)),
			ui.Card("Native runtime", ui.Row(
				metric("Platform", platform),
				metric("Go version", version),
				metric("Round trip", latency),
			).Gap(16).Wrap(true)),
			ui.Row(ui.Text("Go WASM").FontSize(12).Bold(), ui.Text("↔").Muted(), ui.Text("Native Go").FontSize(12).Bold()).Align(ui.AlignCenter).Justify(ui.JustifyCenter).Gap(10),
		).Gap(18)).MaxWidth(ui.Px(620)).FillWidth().Padding(24)).Grow(1).FillWidth(),
	).FillWidth().Height(ui.Vh(100)))
}
