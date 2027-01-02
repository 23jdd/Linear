//go:build js && wasm

package ui

import (
	"syscall/js"
	"testing"

	"github.com/23jdd/dom"
)

func TestDataGridVirtualRows(t *testing.T) {
	rows := make([]DataRow, 10000)
	for i := range rows {
		rows[i] = DataRow{ID: str(i), Cells: []DataCell{{Value: str(i)}, {Value: "Ready"}}, Disabled: i == 2}
	}
	custom := Button("Retained").OnClick(func() {})
	rows[5].Cells[1].Content = custom
	grid := DataGrid(DataColumn{Label: "ID", Sortable: true, Numeric: true}, DataColumn{Label: "Status"}).
		Selectable(true).VirtualScroll(32, 220).Overscan(2).SetRows(rows...)
	dom.Body().Children(grid.element())
	defer grid.Remove()
	grid.RefreshViewport()
	if grid.Count() != 10000 || grid.RenderedCount() > 15 || grid.RenderedCount() == 0 {
		t.Fatalf("rows: %d, rendered: %d", grid.Count(), grid.RenderedCount())
	}
	grid.SetSelected("5", "9000", "2")
	grid.ScrollTo(5000)
	first, end := grid.RenderedRange()
	if first > 5000 || end <= 5000 || grid.RenderedCount() > 15 {
		t.Fatalf("invalid render range %d:%d (%d)", first, end, grid.RenderedCount())
	}
	if len(grid.Selected()) != 2 || !grid.pool.Contains(custom.element()) {
		t.Fatal("offscreen selection or custom content lost")
	}
	grid.Sort(0, false).ScrollTo(0)
	if grid.rows[0].data.ID != "9999" || grid.rows[9999].data.ID != "0" {
		t.Fatal("numeric sorting")
	}
	grid.ScrollTo(9994)
	if !grid.byID["5"].node.Exists() || !grid.byID["5"].checked.IsChecked() ||
		!grid.byID["5"].node.Contains(custom.element()) {
		t.Fatal("offscreen state did not restore")
	}
	grid.SetRows(rows[:3]...).Virtual(false)
	if grid.RenderedCount() != 3 || grid.Count() != 3 {
		t.Fatal("replace and disable virtualization")
	}
	grid.SetRows()
	if grid.RenderedCount() != 0 || !grid.body.Query(".lu-grid-empty").Exists() {
		t.Fatal("empty grid")
	}
}

func TestDataGridResizeAndEdit(t *testing.T) {
	var edits []CellEditEvent
	resizes := 0
	grid := DataGrid(DataColumn{Label: "Name", Sortable: true}, DataColumn{Label: "Number", Numeric: true, Sortable: true}).
		ResizableColumns(true).SetColumnWidth(0, 140).SetColumnWidth(1, 100).
		EditableColumns(1).
		OnCellEdit(func(e CellEditEvent) { edits = append(edits, e) }).
		OnColumnResize(func(int, float64) { resizes++ }).
		SetRows(DataRow{ID: "a", Cells: []DataCell{{Value: "A"}, {Value: "3"}}},
			DataRow{ID: "b", Cells: []DataCell{{Value: "B"}, {Value: "12"}}},
			DataRow{ID: "c", Cells: []DataCell{{Value: "C"}, {Value: "13", Content: Badge("Custom")}}},
			DataRow{ID: "d", Disabled: true})
	dom.Body().Children(grid.element())
	defer grid.Remove()
	handle := grid.headers[0].Query(".lu-grid-resize")
	if actual := grid.headers[0].GetProp("offsetWidth").Float(); actual < 139 || actual > 141 {
		t.Fatalf("actual column width: %v, want 140", actual)
	}
	dispatchDesktopKey(handle, "ArrowRight", false, false, false)
	if grid.ColumnWidth(0) != 148 || resizes != 1 {
		t.Fatalf("keyboard resize: %v (%d)", grid.ColumnWidth(0), resizes)
	}
	pointer := func(name string, x int) {
		handle.JSValue().Call("dispatchEvent", js.Global().Get("PointerEvent").New(name, map[string]any{
			"button": 0, "clientX": x, "pointerId": 7, "bubbles": true, "cancelable": true,
		}))
	}
	pointer("pointerdown", 100)
	pointer("pointermove", 136)
	pointer("pointerup", 136)
	if grid.ColumnWidth(0) != 184 || resizes != 2 {
		t.Fatalf("drag resize: %v (%d)", grid.ColumnWidth(0), resizes)
	}
	if actual := grid.headers[0].GetProp("offsetWidth").Float(); actual < 183 || actual > 185 {
		t.Fatalf("actual width after drag: %v, want 184", actual)
	}
	grid.SetColumnWidth(0, 1)
	if grid.ColumnWidth(0) != 48 || resizes != 2 {
		t.Fatal("width minimum or programmatic callback")
	}
	row := grid.byID["a"]
	if row.cells[0].HasAttr("tabindex") || grid.byID["c"].cells[1].HasAttr("tabindex") || grid.byID["d"].cells[1].HasAttr("tabindex") {
		t.Fatal("noneditable cell")
	}
	grid.Sort(1, true)
	dispatchDesktopKey(row.cells[1], "Enter", false, false, false)
	if grid.editor == nil {
		t.Fatal("Enter did not start edit")
	}
	grid.editor.input.Value("20")
	dispatchDesktopKey(grid.editor.input, "Enter", false, true, false)
	if grid.editor == nil {
		t.Fatal("IME Enter committed edit")
	}
	dispatchDesktopKey(grid.editor.input, "Enter", false, false, false)
	if v, ok := grid.Cell("a", 1); !ok || v != "20" || len(edits) != 1 || edits[0] != (CellEditEvent{RowID: "a", Column: 1, OldValue: "3", Value: "20"}) {
		t.Fatalf("commit: %q %v %#v", v, ok, edits)
	}
	if grid.rows[2].data.ID != "a" {
		t.Fatal("edit must update sorted order")
	}
	dispatchDesktopKey(row.cells[1], "Enter", false, false, false)
	grid.editor.input.Value("discard")
	dispatchDesktopKey(grid.editor.input, "Escape", false, false, false)
	if v, _ := grid.Cell("a", 1); v != "20" || len(edits) != 1 {
		t.Fatal("cancel")
	}
	dispatchDesktopKey(row.cells[1], "Enter", false, false, false)
	grid.editor.input.Value("21")
	grid.editor.input.JSValue().Call("blur")
	if v, _ := grid.Cell("a", 1); v != "21" || len(edits) != 2 {
		t.Fatal("blur commit")
	}
	grid.SetCell("a", 1, "7")
	if v, _ := grid.Cell("a", 1); v != "7" || len(edits) != 2 {
		t.Fatal("silent setter")
	}
}
