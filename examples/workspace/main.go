//go:build js && wasm

package main

import (
	"encoding/json"
	"fmt"

	ui "github.com/23jdd/Linear"
)

func main() {
	ui.SetTitle("Linear — Dock workspace")
	status := ui.Text("Ready").Muted()
	viewport := ui.Text("").Muted()
	reportSize := func(s ui.LayoutSize) {
		viewport.SetText(fmt.Sprintf("%.0f × %.0f px", s.Width, s.Height))
	}
	reportSize(ui.WindowSize())
	cancel := ui.OnWindowResize(reportSize)
	defer cancel()

	editor := ui.Textarea("").Rows(15).SetValue("package main\n\nfunc main() {\n    // Edit your workspace\n}\n")
	capture := ui.Box(ui.EmptyState("No screenshot yet", "Choose Capture screen to select a display.")).Padding(12)
	console := ui.Text("Workspace ready. Drag a tab to another docking area.").Muted()
	tree := ui.Tree(ui.TreeNode{Label: "workspace", Expanded: true, Icon: ui.IconBox, Children: []ui.TreeNode{
		{Label: "main.go", Icon: ui.IconEdit, OnClick: func() { status.SetText("main.go") }},
		{Label: "go.mod", Icon: ui.IconEdit, OnClick: func() { status.SetText("go.mod") }},
	}})
	sidebar := ui.Column(tree).Padding(10)
	properties := ui.PropertyGrid(
		ui.PropertyItem{Name: "Name", Editor: ui.Input("").SetValue("workspace")},
		ui.PropertyItem{Name: "Theme", Editor: ui.ThemeToggle()},
	)
	dock := ui.DockLayout().
		Left(ui.DockPanel("Explorer", sidebar).Key("explorer")).
		Right(ui.DockPanel("Properties", ui.Box(properties).Padding(10)).Key("properties")).
		Bottom(ui.DockPanel("Terminal", ui.Box(console).Padding(10)).Key("terminal")).
		Center(
			ui.DockPanel("main.go", ui.Box(editor).Padding(10)).Key("source").Closable(false),
			ui.DockPanel("Capture", capture).Key("capture"),
		).
		SetRegionSize(ui.DockLeft, 220).SetRegionSize(ui.DockRight, 250).SetRegionSize(ui.DockBottom, 150).
		HeightPx(0).Grow(1).FillWidth().OnLayoutChange(func(state ui.DockLayoutState) {
		status.SetText(fmt.Sprintf("Layout changed · %d panels", len(state.Panels)))
	})
	const layoutKey = "linear.workspace.layout"
	save := func() {
		data, err := json.Marshal(dock.SaveLayout())
		if err == nil {
			err = ui.LocalStorage.Set(layoutKey, string(data))
		}
		if err != nil {
			status.SetText(err.Error())
			return
		}
		status.SetText("Layout saved")
	}
	restore := func() {
		data, ok := ui.LocalStorage.Get(layoutKey)
		if !ok {
			status.SetText("No saved layout")
			return
		}
		var state ui.DockLayoutState
		if err := json.Unmarshal([]byte(data), &state); err != nil {
			status.SetText(err.Error())
			return
		}
		dock.RestoreLayout(state)
		status.SetText("Layout restored")
	}
	printSource := func() {
		doc := ui.Column(ui.Heading("main.go"), ui.Text(editor.Value())).Gap(12).Padding(20)
		if err := ui.Print(doc); err != nil {
			status.SetText(err.Error())
		}
		doc.Dispose()
	}
	screenshot := ui.Button("Capture screen").Variant(ui.Secondary).SetEnabled(ui.ScreenCaptureSupported()).OnClick(func() {
		status.SetText("Choose a screen, window or tab")
		ui.ScreenCapturePNG(func(data []byte, err error) {
			if err != nil {
				status.SetText(err.Error())
				return
			}
			capture.SetChildren(ui.ImageBytes(ui.ImagePNG, data).Alt("Captured screen").FillWidth().Fit(ui.FitContain))
			dock.OpenPanel("capture")
			status.SetText("Screen captured; sharing stopped")
		})
	})
	menu := ui.MenuBar(
		ui.MenuGroup{Label: "File", Items: []ui.MenuItem{{Label: "Print source", OnClick: printSource}, {Label: "Save layout", OnClick: save}, {Label: "Restore layout", OnClick: restore}}},
		ui.MenuGroup{Label: "View", Items: []ui.MenuItem{
			{Label: "Explorer", OnClick: func() { dock.OpenPanel("explorer") }},
			{Label: "Properties", OnClick: func() { dock.OpenPanel("properties") }},
			{Label: "Terminal", OnClick: func() { dock.OpenPanel("terminal") }},
			{Label: "Capture", OnClick: func() { dock.OpenPanel("capture") }},
		}},
	)
	ui.Run(ui.Column(
		menu,
		ui.ToolBar(ui.Button("Save layout").OnClick(save), ui.Button("Restore").Variant(ui.Secondary).OnClick(restore),
			ui.Button("Print").Variant(ui.Secondary).OnClick(printSource), screenshot, ui.Spacer(), ui.ThemeToggle()),
		dock,
		ui.StatusBar(status, ui.Spacer(), viewport),
	).Gap(8).Padding(12).FillWidth().Height(ui.Vh(100)))
}
