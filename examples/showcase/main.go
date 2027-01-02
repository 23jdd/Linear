//go:build js && wasm

package main

import (
	"fmt"
	"strconv"
	"time"

	ui "github.com/23jdd/Linear"
)

// The overview is intentionally laid out as a single document, rather than a
// collection of independently scrolling columns. It fits a desktop screenshot
// while retaining ordinary, interactive Linear components.
func main() {
	ui.SetTitle("Linear UI - Component showcase")
	ui.SetTheme(ui.Dark)

	var count int
	counter := ui.Text("0").Bold().FontSize(17)
	status := ui.Text("Ready").Muted().FontSize(12)
	notify := func(s string) { status.SetText(s); ui.Toast(s) }
	button := func(label string, fn func()) *ui.ButtonWidget {
		return ui.Button(label).Size(ui.Small).Variant(ui.Secondary).OnClick(fn)
	}
	stack := func(items ...ui.Component) *ui.LayoutWidget { return ui.Column(items...).Gap(6) }
	section := func(title string, items ...ui.Component) *ui.CardWidget {
		return ui.Card("", ui.Column(ui.Text(title).Bold().FontSize(14), stack(items...)).Gap(8))
	}

	// Self-contained sample assets work with the built-in development server.
	logo := []byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 80 80"><rect width="80" height="80" rx="16" fill="#29263d"/><rect x="14" y="14" width="20" height="52" rx="7" fill="#a79bff"/><rect x="40" y="14" width="26" height="22" rx="7" fill="#4a426c" stroke="#a79bff" stroke-width="1.5"/><circle cx="53" cy="25" r="3" fill="#d0c7ff"/><rect x="40" y="42" width="26" height="24" rx="7" fill="#eeebff"/></svg>`)
	icon := ui.IconBytes(ui.ImageSVG, logo)
	ui.SetIconBytes(ui.ImageSVG, logo)

	kinds := []ui.Option{{Value: "design", Label: "Design"}, {Value: "engineering", Label: "Engineering"}, {Value: "ops", Label: "Operations"}}
	choices := []ui.Option{{Value: "a", Label: "Option A"}, {Value: "b", Label: "Option B"}}
	dialog := ui.Dialog("New project", ui.Input("Project name").Placeholder("My project")).SetDescription("Create a new workspace.").Confirm("Create", func() { notify("Project created") })
	drawer := ui.Drawer("Details", ui.Text("Project settings"), ui.Switch("Notifications").SetChecked(true))
	commands := ui.CommandPalette(
		ui.CommandItem{Label: "Create project", Icon: ui.IconPlus, OnClick: func() { dialog.Open() }},
		ui.CommandItem{Label: "Toggle theme", Icon: ui.IconSun, OnClick: ui.ToggleTheme},
	).Shortcut(true)

	// 1. Foundations, typography, feedback and icons.
	foundation := section("Foundation",
		ui.Grid(2,
			stack(
				ui.Heading("Workspace").FontSize(19),
				ui.Label("Components"),
				ui.Row(ui.Button("Primary").Size(ui.Small), button("Secondary", func() { notify("Secondary") }), ui.Button("Ghost").Size(ui.Small).Variant(ui.Ghost)).Gap(5).Wrap(true),
				ui.Row(ui.Button("Outline").Size(ui.Small).Variant(ui.Outline), ui.Button("Danger").Size(ui.Small).Variant(ui.Danger), ui.Tooltip("Add item", ui.IconButton(ui.IconPlus, "Add").Size(ui.Small).OnClick(func() { notify("Added") }))).Gap(5).Align(ui.AlignCenter).Wrap(true),
				ui.Row(ui.Avatar("Lina Quinn").Size(ui.Small), ui.Badge("Active").Tone(ui.Success).Dot(true), ui.Badge("Review").Tone(ui.Warning), ui.Kbd("Ctrl K")).Gap(6).Align(ui.AlignCenter).Wrap(true),
				ui.RichText(ui.Span("Bold").Bold(true), ui.Span(" · Italic").Italic(true), ui.Span(" · Go").Color("#00ADD8"), ui.LineBreak(), ui.InlineImageBytes(ui.ImageSVG, logo).WidthPx(16).HeightPx(16), ui.Span("  "), ui.Link("Documentation", "https://go.dev/doc/").NewTab(true)).FontSize(13),
				ui.Separator().Margin(0),
				ui.Skeleton().HeightPx(9).Width(ui.Percent(75)),
				ui.Skeleton().HeightPx(9).Width(ui.Percent(48)),
			),
			stack(
				ui.Alert("All systems operational", "Changes synced.").Tone(ui.Success),
				ui.EmptyState("No issues", "Create your first issue.").Padding(6).Actions(button("Create", func() { dialog.Open() })),
				ui.Row(ui.IconButton(icon, "Custom icon").Size(ui.Small), ui.Text("Count").Muted(), counter, ui.Spacer(), ui.IconButton(ui.IconPlus, "Increment").Size(ui.Small).OnClick(func() { count++; counter.SetText(strconv.Itoa(count)) })).Gap(6).Align(ui.AlignCenter),
			),
		).Gap(12),
	)

	// 2. Compact, complete form controls.
	form := ui.Form(ui.Row(ui.Input("Email").Type(ui.Email).Name("email").Required(true).Placeholder("alex@example.com").Grow(1), ui.Button("Send").Size(ui.Small).Submit()).Gap(6).Align(ui.AlignEnd)).OnSubmit(func(ui.FormValues) { notify("Form submitted") })
	inputs := section("Inputs & forms",
		ui.Row(
			ui.Input("Input").SetValue("Alex Morgan").OnInput(func(s string) { status.SetText(s) }).Width(ui.Percent(30)).MinWidth(ui.Px(130)).Grow(1),
			ui.Textbox("Textbox").Placeholder("Type here").Width(ui.Percent(30)).MinWidth(ui.Px(130)).Grow(1),
			ui.DatePicker("Date").SetValue("2026-12-31").Width(ui.Percent(30)).MinWidth(ui.Px(130)).Grow(1),
		).Gap(6).Wrap(true),
		ui.Row(
			ui.NumberInput("Number").Range(0, 100).SetNumber(5).Width(ui.Percent(30)).MinWidth(ui.Px(130)).Grow(1),
			ui.Select("Select", kinds...).SetValue("design").Width(ui.Percent(30)).MinWidth(ui.Px(130)).Grow(1),
			ui.Combobox("Combobox", kinds...).SetValue("engineering").Width(ui.Percent(30)).MinWidth(ui.Px(130)).Grow(1),
		).Gap(6).Wrap(true),
		ui.Grid(2,
			ui.Textarea("Textarea").Rows(2).SetValue("A short description."),
			stack(ui.FileUpload("File upload").OnChange(func(files []ui.File) { status.SetText(fmt.Sprintf("%d files", len(files))) }), form),
		).Gap(8),
	)

	// 3. Real data widgets; short sample datasets avoid pushing other cards
	// below the screenshot. The virtual list still contains 100,000 items.
	dataGrid := ui.DataGrid(ui.DataColumn{Label: "Issue", Sortable: true}, ui.DataColumn{Label: "Status", Sortable: true}).Selectable(true).ResizableColumns(true).SetColumnWidth(0, 100).SetColumnWidth(1, 100).EditableColumns(0).SetRows(
		ui.DataRow{ID: "1", Cells: []ui.DataCell{{Value: "LIN-01"}, {Value: "Active", Content: ui.Badge("Active").Tone(ui.Success)}}},
		ui.DataRow{ID: "2", Cells: []ui.DataCell{{Value: "LIN-02"}, {Value: "Review", Content: ui.Badge("Review").Tone(ui.Warning)}}},
	).OnSelectionChange(func(ids []string) { status.SetText(fmt.Sprintf("%d selected", len(ids))) })
	virtual := ui.VirtualList(100000, 24, func(i int) ui.Component {
		return ui.Row(ui.Text(fmt.Sprintf("Item %05d", i+1)).FontSize(12), ui.Spacer(), ui.Icon(ui.IconChevronRight).WidthPx(12)).Padding(3).Align(ui.AlignCenter)
	}).HeightPx(74)
	data := section("Data & navigation",
		ui.Grid(2,
			dataGrid,
			ui.Table("Name", "Role").SetRows([]string{"Alex", "Owner"}),
		).Gap(8),
		ui.Row(
			stack(ui.Label("List"), ui.List(ui.ListItem{Title: "Inbox", Icon: ui.IconBox, OnClick: func() { notify("Inbox") }}, ui.ListItem{Title: "Projects", Icon: icon})).Width(ui.Percent(33)).MinWidth(ui.Px(0)),
			stack(ui.Label("Tree"), ui.Tree(ui.TreeNode{Label: "Workspace", Icon: ui.IconBox, Expanded: true, Children: []ui.TreeNode{{Label: "Issues"}, {Label: "Roadmap"}}})).Width(ui.Percent(33)).MinWidth(ui.Px(0)),
			stack(ui.Label("Virtual list"), ui.Box(virtual).Border(1, ui.RGB(0x45455A)).Radius(6).Clip(true)).Width(ui.Percent(33)).MinWidth(ui.Px(0)),
		).Gap(8),
		ui.Row(ui.Breadcrumb(ui.Crumb{Label: "Workspace"}, ui.Crumb{Label: "Issues"}), ui.Spacer(), ui.Pagination(3).OnChange(func(p int) { status.SetText("Page " + strconv.Itoa(p)) })).Gap(4).Align(ui.AlignCenter).Wrap(true),
	)

	// 4. Selection, navigation, layout and progress controls.
	progress := ui.Progress(62).Label("Completion").Tone(ui.Accent)
	slider := ui.Slider("Slider").Range(0, 100).SetValue(62).AccentColor(ui.RGB(0x8475F5)).OnChange(func(v float64) { progress.SetValue(int(v)) })
	route := ui.Router(
		ui.Route{Path: "/", View: func(ui.RouteContext) ui.Component { return ui.Text("Overview").Muted().FontSize(12) }},
		ui.Route{Path: "/showcase/details", View: func(ui.RouteContext) ui.Component { return ui.Text("Details").Muted().FontSize(12) }},
	)
	navigation := section("Selection & layout",
		ui.Grid(2,
			stack(
				ui.Sidebar("Workspace", ui.NavItem{Label: "Components", Icon: ui.IconGrid, Active: true}, ui.NavItem{Label: "Settings", Icon: icon, OnClick: func() { drawer.Open() }}),
				ui.Row(ui.Checkbox("Checkbox").SetChecked(true), ui.Switch("Switch").SetChecked(true)).Gap(10).Wrap(true),
				ui.Row(ui.Radio("A").Name("mode").SetChecked(true), ui.Radio("B").Name("mode")).Gap(12),
				ui.RadioGroup("Radio group", choices...).SetValue("a"),
			),
			stack(
				ui.Tabs(ui.Tab{Label: "Overview", Content: ui.Text("Tab content")}, ui.Tab{Label: "Activity", Content: ui.Text("Recent activity")}),
				ui.Accordion(ui.AccordionItem{Title: "Settings", Content: ui.Text("Configuration"), Open: true}, ui.AccordionItem{Title: "Help", Content: ui.Text("Documentation")}).Exclusive(true),
				ui.Row(ui.RouteLink("Overview", "/"), ui.RouteLink("Details", "/showcase/details"), route).Gap(8).Wrap(true),
			),
		).Gap(10),
	)

	// 5. Compact geometry, custom Box, Canvas and image examples.
	gradient := ui.Box(ui.Text("Linear gradient").Color(ui.RGB(0xFFFFFF)).At(10, 10)).HeightPx(56).Radius(8).
		BackgroundGradient(ui.LinearGradient(120, ui.Stop(ui.RGB(0x5143C4)), ui.Stop(ui.RGB(0x9069E8)))).
		Shadow(ui.BoxShadow{OffsetY: ui.Px(3), Blur: ui.Px(9), Color: ui.RGBA(0x00000038)}).
		PointerCursor(true).Transition(150*time.Millisecond, ui.TransitionScale).HoverStyle(ui.Style().Scale(1.03)).PressedStyle(ui.Style().Scale(0.97))
	radial := ui.Box(ui.Text("Radial gradient").Color(ui.RGB(0xFFFFFF)).At(10, 10)).HeightPx(56).Radius(8).
		BackgroundGradient(ui.RadialGradientAt(ui.Percent(25), ui.Percent(30), ui.Stop(ui.RGB(0x0E9FD7)), ui.Stop(ui.RGB(0x192A5E))))
	geometry := ui.Text("Measuring layout...").Muted().FontSize(12)
	gradient.OnSizeChanged(func(size ui.LayoutSize) { geometry.SetText(fmt.Sprintf("%.0f × %.0f px", size.Width, size.Height)) })
	clip := ui.Box(ui.Box().WidthPx(66).HeightPx(66).Radius(33).Background(ui.RGB(0x8778ED)).At(36, -12), ui.Text("Box").Bold().At(7, 12)).HeightPx(58).Radius(8).Border(1, ui.RGB(0x6D628F)).Clip(true)
	shape := ui.Box().WidthPx(56).HeightPx(56).BackgroundGradient(ui.LinearGradient(100, ui.Stop(ui.RGB(0x42C7B5)), ui.Stop(ui.RGB(0x7079E8)))).ClipPath(ui.CircleClip(ui.Percent(48), ui.Percent(50), ui.Percent(50)))
	canvas := ui.Canvas(180, 80).FillWidth().HeightPx(58).Radius(7).Draw(func(p *ui.Painter) {
		p.FillColor(ui.RGB(0x222337)).FillRect(0, 0, 180, 80)
		p.FillColor(ui.RGB(0x9989F5)).FillRect(13, 38, 27, 30).FillRect(59, 20, 27, 48).FillRect(105, 30, 27, 38).FillRect(151, 9, 16, 59)
	})
	appearance := section("Appearance & graphics",
		ui.Grid(2, gradient, radial).Gap(8),
		ui.Grid(4, stack(ui.Label("Box"), clip), stack(ui.Label("ClipPath"), shape.AlignSelf(ui.AlignCenter)), stack(ui.Label("Image"), ui.ImageBytes(ui.ImageSVG, logo).WidthPx(58).HeightPx(58).AlignSelf(ui.AlignCenter)), stack(ui.Label("Canvas"), canvas)).Gap(8),
		ui.Row(ui.Label("Resizable"), ui.Spacer(), geometry, button("Bounds", func() { r := gradient.Bounds(); notify(fmt.Sprintf("Bounds %.0f × %.0f", r.Width, r.Height)) })).Gap(6).Align(ui.AlignCenter),
		ui.Resizable(ui.Box(ui.Text("Left").Muted()).Padding(8), ui.Box(ui.Text("Right").Muted()).Padding(8)).HeightPx(50),
		ui.Row(ui.Label("Scroll"), ui.Scroll(ui.Column(ui.Text("Row 1"), ui.Text("Row 2"), ui.Text("Row 3"), ui.Text("Row 4")).Gap(4)).HeightPx(52).Grow(1)).Gap(10).Align(ui.AlignCenter),
	)

	// 6. The two non-modal popup surfaces are initially open and get reserved
	// layout space. Modal dialogs, drawer and palette remain real modal controls
	// accessible from their buttons rather than competing for the top layer.
	dropdown := ui.Dropdown("Dropdown", ui.MenuItem{Label: "Edit", Icon: ui.IconEdit, OnClick: func() { notify("Edit") }}, ui.MenuItem{Label: "Delete", Icon: ui.IconTrash, Danger: true, OnClick: func() { notify("Delete") }}).Open()
	popover := ui.Popover("Popover", ui.Text("Panel content"), ui.Switch("Enabled").SetChecked(true)).Open()
	interactions := section("Menus & overlays",
		ui.Grid(2, ui.Box(dropdown).HeightPx(116), ui.Box(popover).HeightPx(116)).Gap(8),
		ui.Row(button("Dialog", func() { dialog.Open() }), button("Drawer", func() { drawer.Open() }), button("Command palette", func() { commands.Open() })).Gap(6).Wrap(true),
		ui.ContextMenu(ui.Text("Context menu"), ui.MenuItem{Label: "Copy", OnClick: func() { notify("Copied") }}, ui.MenuItem{Label: "Rename", Icon: ui.IconEdit, OnClick: func() { notify("Rename") }}).Padding(6),
		ui.Row(button("Show toast", func() { notify("Saved successfully") }), ui.Spacer(), ui.Kbd("Ctrl K")).Gap(8).Align(ui.AlignCenter),
		ui.Grid(2, slider, progress).Gap(10).Align(ui.AlignCenter),
	)

	// All six chart geometries appear side by side on a desktop.
	chart := func(kind ui.ChartKind, title string, data []float64, color string) *ui.ChartWidget {
		return ui.Chart(kind).Viewport(360, 180).SetTitle(title).SetLabels("M", "T", "W", "T", "F").SetSeries(ui.ChartSeries{Name: title, Color: color, Values: data}).ShowLegend(false)
	}
	line := chart(ui.ChartLine, "Line", []float64{4, 7, 5, 9, 11}, "#A59BFF")
	chartGrid := ui.Grid(6,
		line,
		chart(ui.ChartArea, "Area", []float64{2, 5, 3, 8, 6}, "#63C9B9"),
		chart(ui.ChartBar, "Bar", []float64{4, 7, 3, 8, 5}, "#8CBBF0"),
		ui.Chart(ui.ChartScatter).Viewport(360, 180).SetTitle("Scatter").SetSeries(ui.ChartSeries{Name: "Points", Color: "#EEB768", Points: []ui.ChartPoint{{X: 1, Y: 3}, {X: 2, Y: 6}, {X: 3, Y: 4}, {X: 4, Y: 9}, {X: 5, Y: 7}}}).ShowLegend(false),
		ui.Chart(ui.ChartPie).Viewport(360, 180).SetTitle("Pie").SetSlices(ui.ChartSlice{Label: "Design", Value: 40, Color: "#A59BFF"}, ui.ChartSlice{Label: "Engineering", Value: 35, Color: "#63C9B9"}, ui.ChartSlice{Label: "Ops", Value: 25, Color: "#EEB768"}).ShowLegend(false),
		ui.Chart(ui.ChartDonut).Viewport(360, 180).SetTitle("Donut").SetSlices(ui.ChartSlice{Label: "Done", Value: 65, Color: "#A59BFF"}, ui.ChartSlice{Label: "Open", Value: 35, Color: "#8CBBF0"}).ShowLegend(false),
	).Gap(12)
	chartCard := section("Charts", chartGrid)
	// Desktop controls share the same themed widgets and imperative callbacks.
	save := ui.Command("Save").Icon(ui.IconCheck).Shortcut(ui.CtrlKey("s")).OnExecute(func() { notify("Saved") })
	desktopGrid := ui.Grid(3,
		stack(ui.MenuBar(ui.MenuGroup{Label: "File", Items: []ui.MenuItem{save.MenuItem()}}),
			ui.ToolBar(ui.Button("").Command(save).Size(ui.Small), ui.SplitButton("Export", ui.MenuItem{Label: "PNG", OnClick: func() { notify("PNG") }}).Size(ui.Small).OnClick(func() { notify("Export") })),
			ui.PropertyGrid(ui.PropertyItem{Name: "Accent", Editor: ui.ColorPicker("").SetValue(ui.RGB(0x8475F5))}, ui.PropertyItem{Name: "Size", Editor: ui.NumberSlider("px").Range(0, 200).SetValue(80)}), ui.StatusBar(ui.Text("Ready"), ui.Spacer(), ui.Text("Ctrl+S"))),
		ui.Calendar().OnChange(func(t time.Time) { notify(t.Format("2006-01-02")) }),
		stack(ui.Timeline(ui.TimelineItem{Title: "Created", Time: "09:00", Tone: ui.Info}, ui.TimelineItem{Title: "Saved", Time: "10:00", Icon: ui.IconCheck, Tone: ui.Success}),
			ui.Carousel(ui.Box(ui.Text("First slide")).HeightPx(68).Padding(10), ui.Box(ui.Text("Second slide")).HeightPx(68).Padding(10)).Loop(true)),
	).Gap(10)
	desktopCard := section("Desktop controls", desktopGrid)

	panels := ui.Grid(3, foundation, inputs, data, navigation, appearance, interactions).Gap(10)
	header := ui.Header("Linear UI — Component showcase", status, button("Update chart", func() { line.SetSeriesValue(0, 4, 15) }), ui.ThemeToggle().Size(ui.Small)).SetDescription("Go WebAssembly · Imperative components")
	root := ui.Container(ui.Column(header, panels, chartCard, desktopCard, dialog, drawer, commands, ui.ToastRegion()).Gap(10)).MaxWidth(ui.Px(1920)).FillWidth().Padding(12)
	// Reflow on smaller screens, without shrinking text or clipping components.
	root.OnSizeChanged(func(size ui.LayoutSize) {
		switch {
		case size.Width >= 1440:
			panels.Columns(3)
			desktopGrid.Columns(3)
			chartGrid.Columns(6)
		case size.Width >= 920:
			panels.Columns(2)
			desktopGrid.Columns(3)
			chartGrid.Columns(3)
		default:
			panels.Columns(1)
			desktopGrid.Columns(1)
			if size.Width >= 560 {
				chartGrid.Columns(2)
			} else {
				chartGrid.Columns(1)
			}
		}
	})
	ui.Run(root)
}
