//go:build js && wasm

package main

import (
	"fmt"
	"time"

	ui "github.com/23jdd/Linear"
	"github.com/23jdd/Linear/fetch"
)

// A tiny HTTP client using only Linear widgets and the Go fetch package. The
// default data URL works without an external API; enter any accessible URL
// (subject to browser CORS rules) to try a real HTTP endpoint.
func main() {
	ui.SetTitle("Linear — Fetch example")
	url := ui.Input("Request URL").SetValue("data:application/json,%7B%22name%22%3A%22Tom%22%7D")
	status := ui.Text("Ready").Muted()
	body := ui.Text("")
	var task *fetch.Task
	var generation int
	send := ui.Button("Send GET").OnClick(func() {
		generation++
		id := generation
		if task != nil {
			task.Cancel()
		}
		status.SetText("Loading…")
		body.SetText("")
		task = fetch.Get(url.Value()).Timeout(10 * time.Second).
			OnSuccess(func(resp *fetch.Response) {
				if id != generation {
					return
				}
				status.SetText(fmt.Sprintf("HTTP %d %s", resp.Status, resp.StatusText))
				text, _ := resp.Text()
				body.SetText(text)
			}).OnError(func(err error) {
			if id != generation {
				return
			}
			status.SetText(err.Error())
		}).OnFinally(func() {
			if id == generation {
				task = nil
			}
		}).SendAsync()
	})
	cancel := ui.Button("Cancel").Variant(ui.Secondary).OnClick(func() {
		if task != nil {
			task.Cancel()
		}
	})
	ui.Run(ui.Container(ui.Column(ui.Heading("Fetch API"), url, ui.Row(send, cancel).Gap(8), status,
		ui.Box(body).Border(1, ui.RGB(0x555568)).Radius(8).Padding(12)).Gap(12)).MaxWidth(ui.Px(700)).Padding(24))
}
