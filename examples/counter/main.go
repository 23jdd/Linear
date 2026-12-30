//go:build js && wasm

package main

import (
	"strconv"

	ui "github.com/23jdd/Linear"
)

func main() {
	count := 0

	label := ui.Text("0").FontSize(32).Bold().ID("counter")
	increase := ui.Button("增加").OnClick(func() {
		count++
		label.SetText(strconv.Itoa(count))
	}).ID("increase")
	decrease := ui.Button("减少").Variant(ui.Secondary).OnClick(func() {
		count--
		label.SetText(strconv.Itoa(count))
	}).ID("decrease")
	reset := ui.Button("重置").Variant(ui.Ghost).OnClick(func() {
		count = 0
		label.SetText("0")
	}).ID("reset")

	ui.Run(
		ui.Container(
			ui.Card("Counter", ui.Stack(label, ui.Row(increase, decrease, reset).Gap(8)).Gap(16)).SetDescription("直接修改 Go 控件实例，而非重新渲染页面"),
		).MaxWidth(ui.Px(440)).Padding(24),
	)
}
