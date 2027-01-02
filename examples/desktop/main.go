//go:build js && wasm

package main

import (
	"fmt"
	"time"

	ui "github.com/23jdd/Linear"
)

// Each carousel slide uses the same layout and dimensions so navigation
// never changes the height of the surrounding desktop workspace.
func desktopSlide(icon ui.IconValue, title, description string, background ui.Color) ui.Component {
	return ui.Column(
		ui.Icon(icon).WidthPx(24).HeightPx(24).Color(ui.RGB(0xffffff)),
		ui.Text(title).FontSize(16).Bold().Color(ui.RGB(0xffffff)),
		ui.Text(description).FontSize(12).Color(ui.RGB(0xdce2f2)),
	).Gap(6).Align(ui.AlignCenter).Justify(ui.JustifyCenter).
		FillWidth().HeightPx(124).Padding(12).Radius(8).Background(background)
}

func main() {
	ui.SetTitle("Linear — Desktop controls")
	status := ui.Text("Ready").Muted()
	report := func(s string) { status.SetText(s) }
	name := ui.Input("").SetValue("Dashboard")
	color := ui.ColorPicker("").SetValue(ui.RGB(0x535ab8))
	size := ui.NumberSlider("Width").Range(80, 400).SetValue(240)
	preview := ui.Box(ui.Text("Preview").Color(ui.RGB(0xffffff)).Bold()).WidthPx(240).MaxWidth(ui.Percent(100)).HeightPx(80).Padding(14).Radius(8).Background(color.Value())
	previewStage := ui.Row(preview).HeightPx(88).Align(ui.AlignCenter).Justify(ui.JustifyCenter)
	color.OnInput(func(c ui.Color) { preview.Background(c) }).OnChange(func(c ui.Color) { report("Color: " + c.String()) })
	size.OnChange(func(v float64) { preview.WidthPx(v); report(fmt.Sprintf("Width: %.0f px", v)) })
	activity := ui.Timeline(ui.TimelineItem{Title: "Workspace opened", Time: "09:00", Icon: ui.IconCheck, Tone: ui.Success, Description: "Inspector ready"}, ui.TimelineItem{Title: "Appearance updated", Time: "09:12", Icon: ui.IconSettings, Tone: ui.Accent})
	save := ui.Command("Save").Icon(ui.IconCheck).Shortcut(ui.CtrlKey("s")).AllowShortcutInText(true).OnExecute(func() {
		report("Saved " + name.Value())
		activity.Add(ui.TimelineItem{Title: "Saved " + name.Value(), Time: time.Now().Format("15:04"), Tone: ui.Success})
		ui.Toast("Saved")
	})
	copy := ui.Command("Copy name").OnExecute(func() {
		ui.Clipboard.WriteText(name.Value(), func(err error) {
			if err != nil {
				report(err.Error())
			} else {
				report("Copied")
			}
		})
	})
	paste := ui.Command("Paste name").OnExecute(func() {
		ui.Clipboard.ReadText(func(s string) { name.SetValue(s); report("Pasted") }, func(err error) { report(err.Error()) })
	})
	notify := ui.Button("Notify").Variant(ui.Secondary).OnClick(func() {
		show := func() {
			if _, err := ui.Notification.Show("Linear", ui.NotificationOptions{Body: "Workspace is ready"}); err != nil {
				report(err.Error())
			} else {
				report("Notification sent")
			}
		}
		if ui.Notification.Permission() == ui.NotificationGranted {
			show()
			return
		}
		ui.Notification.RequestPermission(func(p ui.NotificationPermission, err error) {
			if err != nil {
				report(err.Error())
				return
			}
			if p == ui.NotificationGranted {
				show()
			} else {
				report("Notification permission: " + string(p))
			}
		})
	})
	menu := ui.MenuBar(ui.MenuGroup{Label: "File", Items: []ui.MenuItem{save.MenuItem()}}, ui.MenuGroup{Label: "Edit", Items: []ui.MenuItem{copy.MenuItem(), paste.MenuItem()}})
	toolbar := ui.ToolBar(ui.Button("").Command(save), ui.SplitButton("Export", ui.MenuItem{Label: "Export PNG", OnClick: func() { report("PNG selected") }}, ui.MenuItem{Label: "Export SVG", OnClick: func() { report("SVG selected") }}).OnClick(func() { report("Export selected") }), ui.Spacer(), notify, ui.ThemeToggle())
	properties := ui.PropertyGrid(ui.PropertyItem{Name: "Name", Editor: name}, ui.PropertyItem{Name: "Accent", Editor: color}, ui.PropertyItem{Name: "Dimensions", Editor: size}, ui.PropertyItem{Name: "Visible", Editor: ui.Switch("").SetChecked(true).OnChange(func(v bool) { preview.SetVisible(v) })})
	calendar := ui.Calendar().OnChange(func(date time.Time) { report("Selected " + date.Format("2006-01-02")) })
	car := ui.Carousel(
		desktopSlide(ui.IconGrid, "Workspace", "24 projects · 8 active", ui.RGB(0x454b9d)),
		desktopSlide(ui.IconCheck, "Activity", "3 updates today", ui.RGB(0x22685c)),
		desktopSlide(ui.IconSettings, "Appearance", "Customize your workspace", ui.RGB(0x3c4e70)),
	).Loop(true).OnChange(func(i int) { report(fmt.Sprintf("Slide %d of 3", i+1)) })
	rows := make([]ui.DataRow, 10000)
	for i := range rows {
		rows[i] = ui.DataRow{ID: fmt.Sprint(i), Cells: []ui.DataCell{
			{Value: fmt.Sprintf("Item %05d", i+1)}, {Value: fmt.Sprint((i * 17) % 1000)}, {Value: "Ready"},
		}}
	}
	grid := ui.DataGrid(
		ui.DataColumn{Label: "Name", Sortable: true},
		ui.DataColumn{Label: "Score", Sortable: true, Numeric: true},
		ui.DataColumn{Label: "Status", Sortable: true},
	).Selectable(true).VirtualScroll(34, 230).ResizableColumns(true).
		SetColumnWidth(0, 400).SetColumnWidth(1, 160).SetColumnWidth(2, 280).
		EditableColumns(0, 1).SetRows(rows...).
		OnCellEdit(func(e ui.CellEditEvent) { report(fmt.Sprintf("Row %s: %s → %s", e.RowID, e.OldValue, e.Value)) })
	ui.Run(ui.Container(ui.Column(ui.Heading("Desktop workspace"), menu, toolbar,
		ui.Row(ui.Column(ui.Card("Properties", ui.Column(properties, previewStage).Gap(10)), ui.Card("Carousel", car)).Gap(12).Grow(1).MinWidth(ui.Px(300)), ui.Column(ui.Card("Calendar", calendar), ui.Card("Activity", activity)).Gap(12).Grow(1).MinWidth(ui.Px(300))).Gap(14).Wrap(true),
		ui.Card("Data grid · 10,000 rows", ui.Column(ui.Text("Double-click a name or score to edit. Drag a header edge to resize.").Muted(), grid).Gap(8)),
		ui.StatusBar(status, ui.Spacer(), ui.Text("Ctrl+S  Save").Muted())).Gap(10)).MaxWidth(ui.Px(1040)).Padding(20))
}
