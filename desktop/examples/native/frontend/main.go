//go:build js && wasm

package main

import (
	"fmt"
	"strconv"
	"strings"

	ui "github.com/23jdd/Linear"
	"github.com/23jdd/Linear/desktop"
	"github.com/23jdd/Linear/desktop/examples/native/frontend/bindings"
)

func main() {
	ui.SetTitle("Linear Desktop")
	ui.SetTheme(ui.Midnight)
	status := ui.Text("Ready").Muted()
	id := ui.Input("User ID").SetValue("1")
	name := ui.Text("No user loaded").FontSize(25).Bold()
	roles := ui.Text("").Muted()
	resource := ui.Link("Download user record", "").SetVisible(false)
	var currentResource string
	load := ui.Button("Get user").OnClick(func() {
		n, err := strconv.Atoi(id.Value())
		if err != nil {
			status.SetText(err.Error())
			return
		}
		go func() {
			status.SetText("Calling native service…")
			user, err := bindings.UserService.GetUser(n)
			if err != nil {
				status.SetText(err.Error())
				return
			}
			name.SetText(user.Name)
			roles.SetText(fmt.Sprintf("User %d · %s", user.ID, strings.Join(user.Roles, ", ")))
			status.SetText("Native RPC completed")
		}()
	})
	export := ui.Button("Export user").Variant(ui.Secondary).OnClick(func() {
		n, err := strconv.Atoi(id.Value())
		if err != nil {
			status.SetText(err.Error())
			return
		}
		go func() {
			file, err := bindings.UserService.ExportUser(n)
			if err != nil {
				status.SetText(err.Error())
				return
			}
			if currentResource != "" {
				_ = bindings.UserService.ReleaseResource(currentResource)
			}
			currentResource = file.ID
			resource.SetHref(file.URL + "?download=1").SetVisible(true)
			status.SetText("HTTP resource ready")
		}()
	})
	content := ui.Container(ui.Column(ui.Header("Linear Desktop", ui.ThemeSelect().WidthPx(140)).SetDescription("Go WASM · Native Go · MessagePack"), ui.Card("Native service", ui.Column(id, ui.Row(load, export).Gap(8), ui.Separator(), name, roles, resource, status).Gap(12))).Gap(16)).MaxWidth(ui.Px(720)).FillWidth().Padding(24)
	window := desktop.CurrentWindow()
	if !window.Available() {
		ui.Run(content)
		return
	}
	runWindow := func(fn func() error) func() {
		return func() {
			go func() {
				if err := fn(); err != nil {
					status.SetText(err.Error())
				}
			}()
		}
	}
	toggleMaximize := func() error {
		maximized, err := window.IsMaximized()
		if err != nil {
			return err
		}
		if maximized {
			return window.Restore()
		}
		return window.Maximize()
	}
	title := ui.Row(ui.Text("Linear Desktop").Bold()).Grow(1).HeightPx(34).Align(ui.AlignCenter).
		OnMouseDown(func(e ui.MouseEvent) {
			if e.Button == 0 {
				runWindow(window.StartDrag)()
			}
		})
	titlebar := ui.Row(title,
		ui.Button("-").Variant(ui.Secondary).OnClick(runWindow(window.Minimize)),
		ui.Button("Max").Variant(ui.Secondary).OnClick(runWindow(toggleMaximize)),
		ui.Button("X").Variant(ui.Secondary).OnClick(runWindow(window.Close)),
	).Align(ui.AlignCenter).Gap(4).Padding(8)
	ui.Run(ui.Column(titlebar, ui.Separator(), content).FillWidth())
}
