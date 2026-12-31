//go:build js && wasm

package main

import (
	"fmt"
	"strconv"
	"time"

	ui "github.com/23jdd/Linear"
)

func main() {
	ui.SetTitle("Linear UI — Components")
	count := 0
	counter := ui.Text("0").FontSize(30).Bold()
	status := ui.Text("Ready").Muted()
	name := ui.Input("Name").Placeholder("Type your name").OnInput(func(s string) { status.SetText("Hello, " + s) })
	kinds := []ui.Option{{Value: "design", Label: "Design"}, {Value: "engineering", Label: "Engineering"}, {Value: "ops", Label: "Operations"}}
	notify := func(s string) { status.SetText(s); ui.Toast(s) }
	dialog := ui.Dialog("New project", ui.Input("Project name").Placeholder("My project")).SetDescription("Create a new workspace.").Confirm("Create", func() { notify("Project created") })
	drawer := ui.Drawer("Details", ui.Text("An imperative drawer."), ui.Switch("Notifications").SetChecked(true))
	commands := ui.CommandPalette(ui.CommandItem{Label: "Create project", Icon: ui.IconPlus, OnClick: func() { dialog.Open() }}, ui.CommandItem{Label: "Toggle theme", OnClick: ui.ToggleTheme}).Shortcut(true)
	progress := ui.Progress(62).Label("Completion").Tone(ui.Accent)
	slider := ui.Slider("Progress").Range(0, 100).SetValue(62).OnChange(func(v float64) { progress.SetValue(int(v)) })
	grid := ui.DataGrid(ui.DataColumn{Label: "Issue", Sortable: true}, ui.DataColumn{Label: "Status"}, ui.DataColumn{Label: "Points", Sortable: true, Numeric: true}).Selectable(true).SetRows(
		ui.DataRow{ID: "1", Cells: []ui.DataCell{{Value: "LIN-01"}, {Value: "Active", Content: ui.Badge("Active").Tone(ui.Success)}, {Value: "3"}}},
		ui.DataRow{ID: "2", Cells: []ui.DataCell{{Value: "LIN-02"}, {Value: "Review", Content: ui.Badge("Review").Tone(ui.Warning)}, {Value: "5"}}},
	).OnSelectionChange(func(ids []string) { status.SetText(fmt.Sprintf("%d selected", len(ids))) })
	line := ui.Chart(ui.ChartLine).SetData(ui.ChartProps{Kind: ui.ChartLine, Title: "Issue activity", Labels: []string{"Mon", "Tue", "Wed", "Thu", "Fri"}, Series: []ui.ChartSeries{{Name: "Created", Values: []float64{4, 7, 5, 9, 11}}, {Name: "Resolved", Values: []float64{2, 4, 6, 5, 9}}}})
	basic := ui.Card("Basics", ui.Stack(
		ui.Heading("Workspace"), ui.Label("Status"), ui.Row(ui.Icon(ui.IconGrid), ui.Avatar("Lina Quinn"), ui.Badge("Active").Tone(ui.Success).Dot(true), ui.Kbd("Ctrl K")).Align(ui.AlignCenter).Gap(8),
		ui.Box(
			ui.Box().WidthPx(72).HeightPx(72).Radius(36).Background(ui.RGB(0x6366F1)).At(82, -20),
			ui.Text("Custom Box").Bold().At(12, 12),
		).WidthPx(144).HeightPx(56).Radius(10).Border(1, ui.RGB(0x80849B)).Clip(true),
		ui.Row(ui.Button("Primary"), ui.Button("Secondary").Variant(ui.Secondary), ui.Button("Ghost").Variant(ui.Ghost), ui.IconButton(ui.IconPlus, "Add"), ui.Tooltip("Save changes", ui.Button("Save").Variant(ui.Outline))).Gap(8).Wrap(true),
		ui.Separator(), ui.Skeleton().WidthPx(180).HeightPx(16), ui.Alert("All systems operational", "Direct, typed updates.").Tone(ui.Success), ui.EmptyState("No issues", "Create a new issue.").Actions(ui.Button("Create").OnClick(func() { dialog.Open() })),
	).Gap(12))
	// Inline assets are embedded, so the showcase has no external image
	// dependency and works with the development server's SPA fallback.
	inlineLogo := []byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24"><rect width="24" height="24" rx="6" fill="#6366f1"/><path d="M7 6h3v10h7v3H7z" fill="#fff"/></svg>`)
	customIcon := ui.IconBytes(ui.ImageSVG, inlineLogo)
	richCount := 0
	richValue := ui.Span("0").Color("#00ADD8").Bold(true)
	richRoute := ui.Router(
		ui.Route{Path: "/", View: func(ui.RouteContext) ui.Component { return ui.Text("Overview").Muted() }},
		ui.Route{Path: "/showcase/details", View: func(ui.RouteContext) ui.Component { return ui.Text("Details").Muted() }},
	)
	rich := ui.Card("Rich text & links", ui.Column(
		ui.RichText(
			ui.Span("Hello "),
			ui.Span("World").Bold(true),
			ui.Span(" Go").Color("#00ADD8"),
			ui.Span(" WASM").Italic(true),
			ui.LineBreak(),
			ui.InlineImageBytes(ui.ImageSVG, inlineLogo).Alt("Linear").WidthPx(18).HeightPx(18),
			ui.Span("  Inline image and "),
			ui.Link("Go docs", "https://go.dev/doc/").NewTab(true),
		).FontSize(18).LineHeight(1.6),
		ui.RichText(
			ui.Span("Underlined").Underline(true),
			ui.Span("  /  "),
			ui.Span("Strikethrough").StrikeThrough(true),
			ui.Span("  /  Monospace").Font(ui.FontMono),
		),
		ui.Separator(),
		ui.Row(
			ui.Button("Custom icon").Icon(customIcon).Variant(ui.Secondary),
			ui.IconButton(customIcon, "Custom icon"),
		).Gap(8),
		ui.RichText(ui.Span("Live span: "), richValue).FontSize(20),
		ui.Row(
			ui.Button("Increase").OnClick(func() {
				richCount++
				richValue.SetText(strconv.Itoa(richCount))
			}),
			ui.Button("Reset").Variant(ui.Secondary).OnClick(func() {
				richCount = 0
				richValue.SetText("0")
			}),
		).Gap(8),
		ui.Separator(),
		ui.RichText(
			ui.RouteLink("Overview", "/"),
			ui.Span("  /  "),
			ui.RouteLink("Details", "/showcase/details"),
		),
		richRoute,
	).Gap(12))

	gradient := ui.Box(ui.Text("Hover & press").At(16, 16)).
		FillWidth().HeightPx(88).Radius(10).Color(ui.RGB(0xFFFFFF)).
		BackgroundGradient(ui.LinearGradient(120,
			ui.Stop(ui.RGB(0x4F46E5)), ui.Stop(ui.RGB(0xA855F7)))).
		Shadow(ui.BoxShadow{OffsetY: ui.Px(5), Blur: ui.Px(15), Color: ui.RGBA(0x00000038)}).
		PointerCursor(true).
		Transition(150*time.Millisecond, ui.TransitionScale, ui.TransitionShadow).
		HoverStyle(ui.Style().Scale(1.02).Shadow(ui.BoxShadow{
			OffsetY: ui.Px(7), Blur: ui.Px(20), Color: ui.RGBA(0x6366F160),
		})).
		PressedStyle(ui.Style().Scale(0.96))
	geometry := ui.Text("Waiting for layout...").Muted()
	gradient.OnSizeChanged(func(size ui.LayoutSize) {
		geometry.SetText(fmt.Sprintf("Layout: %.1f × %.1f px", size.Width, size.Height))
	})
	appearance := ui.Card("Appearance", ui.Column(
		gradient,
		ui.Box(ui.Text("Radial gradient").At(16, 16)).
			FillWidth().HeightPx(88).Radius(10).Color(ui.RGB(0xFFFFFF)).
			BackgroundGradient(ui.RadialGradientAt(ui.Percent(25), ui.Percent(25),
				ui.Stop(ui.RGB(0x0EA5E9)), ui.Stop(ui.RGB(0x172554)))),
		geometry,
		ui.Button("Measure bounds").Variant(ui.Secondary).OnClick(func() {
			r := gradient.Bounds()
			notify(fmt.Sprintf("Bounds: %.1f, %.1f · %.1f × %.1f px", r.X, r.Y, r.Width, r.Height))
		}),
	).Gap(14))
	forms := ui.Card("Inputs", ui.Stack(
		name, ui.Textarea("Description").Rows(3), ui.Grid(2, ui.DatePicker("Due date"), ui.NumberInput("Estimate").Range(0, 100).SetNumber(5)).Gap(10),
		ui.Select("Team", kinds...), ui.Combobox("Find a team", kinds...), ui.Checkbox("Include completed").SetChecked(true),
		ui.Row(ui.Radio("Option A").Name("mode").SetChecked(true), ui.Radio("Option B").Name("mode")).Gap(12),
		ui.RadioGroup("Department", kinds...).SetValue("design"), ui.Switch("Enable notifications"), slider, progress,
		ui.FileUpload("Attachment").OnChange(func(files []ui.File) { status.SetText(fmt.Sprintf("%d files", len(files))) }),
		ui.Form(ui.Input("Email").Type(ui.Email).Name("email").Required(true), ui.Button("Submit").Submit()).OnSubmit(func(v ui.FormValues) { notify("Form submitted") }),
	).Gap(12))
	data := ui.Card("Data and navigation", ui.Stack(
		grid, ui.Table("Name", "Role").SetRows([]string{"Alex", "Owner"}, []string{"Taylor", "Member"}),
		ui.List(ui.ListItem{Title: "Inbox", Icon: ui.IconBox, Description: "5 new issues", OnClick: func() { notify("Inbox") }}, ui.ListItem{Title: "Projects", Icon: customIcon}),
		ui.Tree(ui.TreeNode{Label: "Workspace", Expanded: true, Children: []ui.TreeNode{{Label: "Issues"}, {Label: "Roadmap"}}}),
		ui.Accordion(ui.AccordionItem{Title: "Settings", Content: ui.Text("Configuration"), Open: true}, ui.AccordionItem{Title: "Help", Content: ui.Text("Documentation")}).Exclusive(true),
		ui.Tabs(ui.Tab{Label: "Overview", Content: ui.Text("Overview")}, ui.Tab{Label: "Activity", Content: ui.Text("Activity")}),
		ui.Breadcrumb(ui.Crumb{Label: "Workspace"}, ui.Crumb{Label: "Issues"}), ui.Pagination(8).OnChange(func(p int) { status.SetText("Page " + strconv.Itoa(p)) }),
	).Gap(14))
	interactions := ui.Card("Interactions", ui.Stack(
		counter, ui.Row(ui.Button("Increase").OnClick(func() { count++; counter.SetText(strconv.Itoa(count)) }), ui.Button("Reset").Variant(ui.Secondary).OnClick(func() { count = 0; counter.SetText("0") })).Gap(8),
		ui.Row(ui.Dropdown("Actions", ui.MenuItem{Label: "Edit", Icon: ui.IconEdit, OnClick: func() { notify("Edit") }}, ui.MenuItem{Label: "Delete", Danger: true, OnClick: func() { notify("Delete") }}), ui.Popover("Options", ui.Switch("Enabled")), ui.Button("Dialog").OnClick(func() { dialog.Open() }), ui.Button("Drawer").OnClick(func() { drawer.Open() })).Wrap(true).Gap(8),
		ui.Button("Command palette").OnClick(func() { commands.Open() }), ui.Button("Toast").OnClick(func() { notify("Saved successfully") }),
		ui.ContextMenu(ui.Card("", ui.Text("Right click here")), ui.MenuItem{Label: "Copy", OnClick: func() { notify("Copied") }}),
		ui.Resizable(ui.Card("Left", ui.Text("Resize me")), ui.Card("Right", ui.Text("Drag the handle"))).HeightPx(125),
	).Gap(12))
	charts := ui.Card("Charts", ui.Stack(line, ui.Button("Update chart").Variant(ui.Secondary).OnClick(func() { line.SetSeriesValue(0, 4, 15) }),
		ui.Chart(ui.ChartArea).SetLabels("A", "B", "C").SetSeries(ui.ChartSeries{Name: "Area", Values: []float64{2, 5, 3}}),
		ui.Chart(ui.ChartBar).SetLabels("A", "B", "C").SetSeries(ui.ChartSeries{Name: "Bar", Values: []float64{4, 7, 3}}),
		ui.Chart(ui.ChartScatter).SetSeries(ui.ChartSeries{Name: "Scatter", Points: []ui.ChartPoint{{X: 1, Y: 3}, {X: 4, Y: 5}, {X: 6, Y: 2}}}),
		ui.Grid(2, ui.Chart(ui.ChartPie).SetSlices(ui.ChartSlice{Label: "Design", Value: 40}, ui.ChartSlice{Label: "Engineering", Value: 60}),
			ui.Chart(ui.ChartDonut).SetSlices(ui.ChartSlice{Label: "Done", Value: 65}, ui.ChartSlice{Label: "Open", Value: 35})).Gap(12),
	).Gap(12))
	sidebar := ui.Sidebar("Linear", ui.NavItem{Label: "Components", Icon: ui.IconGrid, Active: true}, ui.NavItem{Label: "Settings", Icon: ui.IconSettings, OnClick: func() { drawer.Open() }}).WidthPx(210).Shrink(0).SetFooter(ui.ThemeToggle())
	ui.Run(ui.Row(sidebar, ui.Scroll(ui.Container(ui.Stack(ui.Header("Components", ui.Button("Search").Icon(ui.IconSearch).Variant(ui.Secondary).OnClick(func() { commands.Open() })).SetDescription("Go WASM component toolkit"), status, ui.Grid(2, basic, rich, forms, interactions, data, appearance).Gap(16), charts, dialog, drawer, commands, ui.ToastRegion()).Gap(16)).Padding(24)).Grow(1)).Height(ui.Percent(100)).Gap(0))
}
