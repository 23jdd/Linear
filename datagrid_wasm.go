//go:build js && wasm

package ui

import (
	"math"
	"sort"
	"strconv"
	"strings"
	"syscall/js"

	"github.com/23jdd/dom"
)

type DataColumn struct {
	Label             string
	Sortable, Numeric bool
}
type DataCell struct {
	Value   string
	Content Component
}
type DataRow struct {
	ID                 string
	Cells              []DataCell
	Selected, Disabled bool
}

// CellEditEvent identifies the changed cell by its stable row ID and zero-based
// column index, independent of the current sort order.
type CellEditEvent struct {
	RowID           string
	Column          int
	OldValue, Value string
}

type gridRow struct {
	data          DataRow
	node, checked dom.Element
	cells         []dom.Element
	index         int
}
type gridEditor struct {
	row         *gridRow
	column      int
	input, cell dom.Element
}
type DataGridWidget struct {
	*Widget[*DataGridWidget]
	table, cols, head, body, pool, selectAll dom.Element
	columns                                  []DataColumn
	rows                                     []*gridRow
	byID                                     map[string]*gridRow
	rendered                                 map[*gridRow]bool
	headers, colNodes                        []dom.Element
	top, bottom                              dom.Element
	selectable, resizable, fixed, virtual    bool
	widths                                   []float64
	rowHeight, viewportHeight                float64
	overscan, first, end                     int
	windowValid                              bool
	sortIndex                                int
	ascending                                bool
	editable                                 map[int]bool
	editor                                   *gridEditor
	selection                                func([]string)
	sortChanged                              func(int, bool)
	widthChanged                             func(int, float64)
	cellEdited                               func(CellEditEvent)
}

func DataGrid(columns ...DataColumn) *DataGridWidget {
	root := div("lu-table-wrap", "lu-data-grid")
	w := &DataGridWidget{
		table: dom.Table().Class("lu-table"), cols: dom.Create("colgroup"),
		head: dom.Thead(), body: dom.Tbody(), pool: div(),
		columns: append([]DataColumn(nil), columns...), sortIndex: -1,
		byID: make(map[string]*gridRow), rendered: make(map[*gridRow]bool),
		rowHeight: 36, viewportHeight: 320, overscan: 3,
	}
	w.widths = make([]float64, len(columns))
	setHidden(w.pool, true)
	w.table.Children(w.cols, w.head, w.body)
	root.Children(w.table, w.pool)
	w.Widget = widget(root, w)
	root.Listen("scroll", func(dom.Event) {
		if w.virtual {
			w.syncWindow()
		}
	})
	w.renderHead()
	w.syncWindow()
	return w
}

func (w *DataGridWidget) Selectable(v bool) *DataGridWidget {
	if w.selectable != v {
		w.selectable = v
		w.resetWindow()
		w.renderHead()
		w.syncWindow()
	}
	return w
}

// VirtualScroll enables fixed-height row virtualization. Both sizes are CSS
// pixels; the viewport includes the sticky header. Use Virtual(false) to disable.
func (w *DataGridWidget) VirtualScroll(rowHeight, viewportHeight float64) *DataGridWidget {
	if finiteNumber(rowHeight) {
		w.rowHeight = max(24, rowHeight)
	}
	if finiteNumber(viewportHeight) {
		w.viewportHeight = max(1, viewportHeight)
	}
	w.Widget.HeightPx(w.viewportHeight)
	w.virtual = true
	w.node.Class("lu-grid-virtual")
	w.node.JSValue().Get("style").Call("setProperty", "--lu-grid-row-height", Px(w.rowHeight).String())
	w.applyWidths()
	w.resetWindow()
	w.syncWindow()
	return w
}

// Virtual selects whether the grid renders a bounded window or all rows.
func (w *DataGridWidget) Virtual(v bool) *DataGridWidget {
	if v {
		return w.VirtualScroll(w.rowHeight, w.viewportHeight)
	}
	if w.virtual {
		w.virtual = false
		w.node.RemoveClass("lu-grid-virtual")
		w.applyWidths()
		w.resetWindow()
		w.syncWindow()
	}
	return w
}

func (w *DataGridWidget) HeightPx(height float64) *DataGridWidget {
	if finiteNumber(height) {
		w.viewportHeight = max(1, height)
		w.Widget.HeightPx(w.viewportHeight)
		if w.virtual {
			w.syncWindow()
		}
	}
	return w
}

func (w *DataGridWidget) Overscan(rows int) *DataGridWidget {
	w.overscan = max(0, rows)
	if w.virtual {
		w.syncWindow()
	}
	return w
}
func (w *DataGridWidget) RenderedRange() (first, end int)  { return w.first, w.end }
func (w *DataGridWidget) RenderedCount() int               { return len(w.rendered) }
func (w *DataGridWidget) Count() int                       { return len(w.rows) }
func (w *DataGridWidget) RefreshViewport() *DataGridWidget { w.syncWindow(); return w }

// ScrollTo uses the current sorted display order (zero-based).
func (w *DataGridWidget) ScrollTo(index int) *DataGridWidget {
	if len(w.rows) == 0 {
		return w
	}
	index = clamp(index, 0, len(w.rows)-1)
	if w.virtual {
		w.node.Prop("scrollTop", float64(index)*w.rowHeight)
		w.syncWindow()
	} else if w.rows[index].node.Exists() {
		w.rows[index].node.JSValue().Call("scrollIntoView", map[string]any{"block": "nearest", "inline": "nearest"})
	}
	return w
}

func (w *DataGridWidget) renderHead() {
	clearComponentChildren(w.head)
	w.headers = nil
	w.selectAll = dom.Element{}
	tr := dom.Tr()
	if w.selectable {
		all := dom.Input().Type("checkbox").Attr("aria-label", "Select all rows")
		w.selectAll = all
		all.Onchange(func(dom.Event) {
			for _, r := range w.rows {
				if !r.data.Disabled {
					w.selectRow(r, all.IsChecked())
				}
			}
			w.selectionChanged()
		})
		tr.Children(dom.Th().Class("lu-grid-select").Attr("scope", "col").Children(all))
	}
	for i, c := range w.columns {
		th := dom.Th().Attr("scope", "col")
		if c.Sortable {
			mark := span("lu-sort-indicator").Text("↕")
			b := dom.Button().Type("button").Class("lu-sort-button").Children(dom.Text(c.Label), mark)
			th.Attr("aria-sort", "none")
			if w.sortIndex == i {
				if w.ascending {
					th.Attr("aria-sort", "ascending")
					mark.Text("↑")
				} else {
					th.Attr("aria-sort", "descending")
					mark.Text("↓")
				}
			}
			b.Onclick(func(dom.Event) {
				ascending := w.sortIndex != i || !w.ascending
				w.Sort(i, ascending)
				if w.sortChanged != nil {
					w.sortChanged(i, ascending)
				}
			})
			th.Children(b)
		} else {
			th.Text(c.Label)
		}
		if w.resizable {
			th.Children(w.resizeHandle(i))
		}
		w.headers = append(w.headers, th)
		tr.Children(th)
	}
	w.head.Children(tr)
	w.rebuildCols()
	w.syncSelectAll()
}

func (w *DataGridWidget) SetRows(rows ...DataRow) *DataGridWidget {
	w.cancelEdit()
	// Reused custom components keep their listeners and local state.
	for _, r := range rows {
		for _, c := range r.Cells {
			if c.Content != nil {
				c.Content.element().Detach()
			}
		}
	}
	clearComponentChildren(w.body)
	clearComponentChildren(w.pool)
	w.rows = nil
	clear(w.byID)
	clear(w.rendered)
	w.windowValid = false
	for _, r := range rows {
		r.Cells = append([]DataCell(nil), r.Cells...)
		row := &gridRow{data: r}
		w.rows = append(w.rows, row)
		w.byID[r.ID] = row
		for _, c := range r.Cells {
			if c.Content != nil {
				w.pool.Children(c.Content.element())
			}
		}
	}
	w.sortRows()
	w.node.Prop("scrollTop", 0)
	w.syncWindow()
	w.syncSelectAll()
	return w
}

func gridValue(r *gridRow, column int) string {
	if column < 0 || column >= len(r.data.Cells) {
		return ""
	}
	return r.data.Cells[column].Value
}

func (w *DataGridWidget) sortRows() {
	index := w.sortIndex
	if index < 0 {
		return
	}
	sort.SliceStable(w.rows, func(i, j int) bool {
		a, b := gridValue(w.rows[i], index), gridValue(w.rows[j], index)
		cmp := strings.Compare(strings.ToLower(a), strings.ToLower(b))
		if w.columns[index].Numeric {
			x, e1 := strconv.ParseFloat(a, 64)
			y, e2 := strconv.ParseFloat(b, 64)
			xok, yok := e1 == nil && finiteNumber(x), e2 == nil && finiteNumber(y)
			switch {
			case xok && yok:
				cmp = 0
				if x < y {
					cmp = -1
				} else if x > y {
					cmp = 1
				}
			case xok:
				cmp = -1
			case yok:
				cmp = 1
			}
		}
		if w.ascending {
			return cmp < 0
		}
		return cmp > 0
	})
}
func (w *DataGridWidget) Sort(index int, ascending bool) *DataGridWidget {
	if index < 0 || index >= len(w.columns) || !w.columns[index].Sortable {
		return w
	}
	w.sortIndex, w.ascending = index, ascending
	w.resetWindow()
	w.sortRows()
	w.renderHead()
	w.syncWindow()
	return w
}

func (w *DataGridWidget) columnCount() int {
	n := len(w.columns)
	if w.selectable {
		n++
	}
	return max(n, 1)
}
func (w *DataGridWidget) spacer() dom.Element {
	return dom.Tr().Class("lu-grid-spacer").Attr("aria-hidden", "true").Children(dom.Td().Attr("colspan", str(w.columnCount())))
}
func (w *DataGridWidget) resetWindow() {
	w.cancelEdit()
	for r := range w.rendered {
		w.unmountRow(r)
	}
	clearComponentChildren(w.body)
	w.windowValid = false
}
func (w *DataGridWidget) unmountRow(r *gridRow) {
	if w.editor != nil && w.editor.row == r {
		w.cancelEdit()
	}
	// Keep user-supplied component instances alive while their rows are hidden.
	for _, c := range r.data.Cells {
		if c.Content != nil {
			w.pool.Children(c.Content.element())
		}
	}
	r.node.Remove()
	r.node, r.checked, r.cells = dom.Element{}, dom.Element{}, nil
	delete(w.rendered, r)
}
func (w *DataGridWidget) mountRow(r *gridRow, index int) {
	r.index = index
	r.node = dom.Tr().Class("lu-grid-row").Attr("data-row-id", r.data.ID).Attr("aria-rowindex", str(index+2))
	if w.selectable {
		r.checked = dom.Input().Type("checkbox").Attr("aria-label", "Select row "+r.data.ID).Checked(r.data.Selected).Disabled(r.data.Disabled)
		r.checked.Onchange(func(dom.Event) { r.data.Selected = r.checked.IsChecked(); w.selectionChanged() })
		r.node.Children(dom.Td().Class("lu-grid-select").Children(r.checked))
	}
	r.cells = make([]dom.Element, len(w.columns))
	for i := range w.columns {
		td := dom.Td().Class("lu-grid-cell")
		r.cells[i] = td
		w.renderCell(r, i, td)
		if w.canEdit(r, i) {
			td.Class("lu-grid-editable").Attr("tabindex", "0")
			td.Listen("dblclick", func(dom.Event) { w.startEdit(r, i, td) })
			td.Onkeydown(func(e dom.Event) {
				if e.Key() == "Enter" && e.JSValue().Get("target").Equal(td.JSValue()) && !e.JSValue().Get("isComposing").Truthy() {
					e.PreventDefault()
					w.startEdit(r, i, td)
				}
			})
		}
		r.node.Children(td)
	}
	w.rendered[r] = true
}
func (w *DataGridWidget) renderCell(r *gridRow, i int, td dom.Element) {
	box := div("lu-grid-cell-content")
	if i < len(r.data.Cells) && r.data.Cells[i].Content != nil {
		box.Children(r.data.Cells[i].Content.element())
	} else {
		box.Text(gridValue(r, i))
	}
	replaceComponentChildren(td, box)
}
func (w *DataGridWidget) syncWindow() {
	n := len(w.rows)
	first, end := 0, n
	if w.virtual {
		height := w.node.GetProp("clientHeight").Float()
		if height <= 0 {
			height = w.viewportHeight
		}
		header := w.head.GetProp("offsetHeight").Float()
		if header <= 0 {
			header = 42
		}
		height = max(1, height-header)
		scroll := min(max(0, w.node.GetProp("scrollTop").Float()), max(0, float64(n)*w.rowHeight-height))
		first = max(0, int(math.Floor(scroll/w.rowHeight))-w.overscan)
		end = min(n, int(math.Ceil((scroll+height)/w.rowHeight))+w.overscan)
	}
	if w.windowValid && w.first == first && w.end == end {
		return
	}
	if !w.windowValid {
		clearComponentChildren(w.body)
		if n == 0 {
			w.body.Children(dom.Tr().Children(dom.Td().Class("lu-grid-empty").Attr("colspan", str(w.columnCount())).Text("No records")))
		} else if w.virtual {
			w.top, w.bottom = w.spacer(), w.spacer()
			w.body.Children(w.top, w.bottom)
		}
	}
	w.first, w.end, w.windowValid = first, end, true
	for r := range w.rendered {
		// Each retained row carries its current display index. Sort resets the window.
		if r.index < first || r.index >= end {
			w.unmountRow(r)
		}
	}
	if n == 0 {
		return
	}
	var next dom.Element
	if w.virtual {
		w.top.Query("td").H(Px(float64(first) * w.rowHeight))
		w.bottom.Query("td").H(Px(float64(n-end) * w.rowHeight))
		next = w.bottom
	}
	for i := end - 1; i >= first; i-- {
		r := w.rows[i]
		if !w.rendered[r] {
			w.mountRow(r, i)
			if next.Exists() {
				w.body.JSValue().Call("insertBefore", r.node.JSValue(), next.JSValue())
			} else {
				w.body.Children(r.node)
			}
		}
		next = r.node
	}
}

func (w *DataGridWidget) selectRow(r *gridRow, selected bool) {
	r.data.Selected = selected
	if r.checked.Exists() {
		r.checked.Checked(selected)
	}
}
func (w *DataGridWidget) Selected() []string {
	values := []string{}
	if w.selectable {
		for _, r := range w.rows {
			if r.data.Selected && !r.data.Disabled {
				values = append(values, r.data.ID)
			}
		}
	}
	return values
}
func (w *DataGridWidget) SetSelected(ids ...string) *DataGridWidget {
	if !w.selectable {
		return w
	}
	set := make(map[string]bool, len(ids))
	for _, id := range ids {
		set[id] = true
	}
	for _, r := range w.rows {
		if !r.data.Disabled {
			w.selectRow(r, set[r.data.ID])
		}
	}
	w.syncSelectAll()
	return w
}
func (w *DataGridWidget) syncSelectAll() {
	if !w.selectable || !w.selectAll.Exists() {
		return
	}
	n, selected := 0, 0
	for _, r := range w.rows {
		if !r.data.Disabled {
			n++
			if r.data.Selected {
				selected++
			}
		}
	}
	w.selectAll.Checked(n > 0 && selected == n).Prop("indeterminate", selected > 0 && selected < n).Disabled(n == 0)
}
func (w *DataGridWidget) selectionChanged() {
	w.syncSelectAll()
	if w.selection != nil {
		w.selection(w.Selected())
	}
}
func (w *DataGridWidget) OnSelectionChange(fn func([]string)) *DataGridWidget {
	w.selection = fn
	return w
}
func (w *DataGridWidget) OnSort(fn func(int, bool)) *DataGridWidget { w.sortChanged = fn; return w }

// ResizableColumns enables drag handles and keyboard resizing in the header.
func (w *DataGridWidget) ResizableColumns(v bool) *DataGridWidget {
	if v {
		w.initWidths()
	}
	w.resizable = v
	w.renderHead()
	return w
}
func (w *DataGridWidget) initWidths() {
	if w.fixed {
		return
	}
	for i := range w.widths {
		width := float64(160)
		if i < len(w.headers) {
			if measured := w.headers[i].GetProp("offsetWidth").Float(); measured > 0 {
				width = measured
			}
		}
		w.widths[i] = max(48, width)
	}
	w.fixed = true
}
func (w *DataGridWidget) rebuildCols() {
	w.cols.Clear()
	w.colNodes = nil
	if w.selectable {
		w.cols.Children(dom.Create("col").W(Px(44)))
	}
	for range w.columns {
		c := dom.Create("col")
		w.colNodes = append(w.colNodes, c)
		w.cols.Children(c)
	}
	w.applyWidths()
}
func (w *DataGridWidget) applyWidths() {
	if !w.fixed {
		return
	}
	width := float64(0)
	if w.selectable {
		width = 44
	}
	for i, v := range w.widths {
		w.colNodes[i].JSValue().Get("style").Call("setProperty", "width", Px(v).String())
		width += v
	}
	w.table.Class("lu-grid-fixed")
	w.table.JSValue().Get("style").Call("setProperty", "width", Px(width).String())
}

// SetColumnWidth sets a column's width in CSS pixels, with a 48px minimum.
func (w *DataGridWidget) SetColumnWidth(column int, width float64) *DataGridWidget {
	if column < 0 || column >= len(w.columns) || !finiteNumber(width) {
		return w
	}
	w.initWidths()
	w.widths[column] = min(16384, max(48, width))
	w.applyWidths()
	if h := w.headers[column].Query(".lu-grid-resize"); h.Exists() {
		h.Attr("aria-valuenow", str(int(w.widths[column])))
	}
	return w
}
func (w *DataGridWidget) ColumnWidth(column int) float64 {
	if column < 0 || column >= len(w.columns) {
		return 0
	}
	if w.fixed {
		return w.widths[column]
	}
	return w.headers[column].GetProp("offsetWidth").Float()
}
func (w *DataGridWidget) OnColumnResize(fn func(int, float64)) *DataGridWidget {
	w.widthChanged = fn
	return w
}
func (w *DataGridWidget) resizeHandle(i int) dom.Element {
	h := span("lu-grid-resize").Attr("role", "separator").Attr("aria-orientation", "vertical").Attr("tabindex", "0").
		Attr("aria-label", "Resize "+w.columns[i].Label).Attr("aria-valuemin", "48").Attr("aria-valuemax", "16384").Attr("aria-valuenow", str(int(w.widths[i])))
	drag := false
	var startX, startWidth float64
	var pointer int
	apply := func(width float64) {
		old := w.ColumnWidth(i)
		w.SetColumnWidth(i, width)
		if w.widthChanged != nil && old != w.ColumnWidth(i) {
			w.widthChanged(i, w.ColumnWidth(i))
		}
	}
	h.Listen("pointerdown", func(e dom.Event) {
		if e.Button() != MouseLeft {
			return
		}
		e.PreventDefault()
		e.StopPropagation()
		drag = true
		startX, startWidth = e.ClientX(), w.ColumnWidth(i)
		pointer = e.JSValue().Get("pointerId").Int()
		h.Attr("data-dragging", "")
		_, _ = jsOperation(func() js.Value { return h.JSValue().Call("setPointerCapture", pointer) })
	})
	h.Listen("pointermove", func(e dom.Event) {
		if drag && e.JSValue().Get("pointerId").Int() == pointer {
			apply(startWidth + e.ClientX() - startX)
		}
	})
	end := func(e dom.Event) {
		if e.JSValue().Get("pointerId").Int() == pointer {
			drag = false
			h.RemoveAttr("data-dragging")
		}
	}
	for _, name := range []string{"pointerup", "pointercancel", "lostpointercapture"} {
		h.Listen(name, end)
	}
	h.Onkeydown(func(e dom.Event) {
		delta := float64(0)
		switch e.Key() {
		case "ArrowLeft":
			delta = -8
		case "ArrowRight":
			delta = 8
		default:
			return
		}
		e.PreventDefault()
		e.StopPropagation()
		apply(w.ColumnWidth(i) + delta)
	})
	return h
}

// Editable enables double-click/Enter editing of every plain-text column.
// Disabled rows and custom component cells remain non-editable.
func (w *DataGridWidget) Editable(v bool) *DataGridWidget {
	var cols []int
	if v {
		for i := range w.columns {
			cols = append(cols, i)
		}
	}
	return w.EditableColumns(cols...)
}
func (w *DataGridWidget) EditableColumns(columns ...int) *DataGridWidget {
	w.editable = make(map[int]bool, len(columns))
	for _, i := range columns {
		if i >= 0 && i < len(w.columns) {
			w.editable[i] = true
		}
	}
	w.resetWindow()
	w.syncWindow()
	return w
}
func (w *DataGridWidget) canEdit(r *gridRow, i int) bool {
	return w.editable[i] && !r.data.Disabled && (i >= len(r.data.Cells) || r.data.Cells[i].Content == nil)
}
func (w *DataGridWidget) startEdit(r *gridRow, i int, td dom.Element) {
	if !w.canEdit(r, i) || w.editor != nil {
		return
	}
	input := dom.Input().Type("text").Class("lu-grid-editor").Value(gridValue(r, i)).Attr("aria-label", "Edit "+w.columns[i].Label)
	editor := &gridEditor{row: r, column: i, input: input, cell: td}
	w.editor = editor
	td.Class("lu-grid-editing")
	replaceComponentChildren(td, input)
	input.Onkeydown(func(e dom.Event) {
		if e.JSValue().Get("isComposing").Truthy() {
			return
		}
		switch e.Key() {
		case "Enter":
			e.PreventDefault()
			e.StopPropagation()
			w.finishEdit(editor, true, true)
		case "Escape":
			e.PreventDefault()
			e.StopPropagation()
			w.finishEdit(editor, false, true)
		}
	})
	input.Onblur(func(dom.Event) { w.finishEdit(editor, true, false) })
	input.Focus()
	input.JSValue().Call("select")
}
func (w *DataGridWidget) cancelEdit() {
	if w.editor != nil {
		w.finishEdit(w.editor, false, false)
	}
}
func (w *DataGridWidget) finishEdit(e *gridEditor, commit, focus bool) {
	if w.editor != e {
		return
	}
	w.editor = nil
	old, value := gridValue(e.row, e.column), e.input.GetValue()
	e.cell.RemoveClass("lu-grid-editing")
	if commit && value != old {
		w.writeCell(e.row, e.column, value)
	} else {
		w.renderCell(e.row, e.column, e.cell)
	}
	if focus && e.row.node.Exists() && len(e.row.cells) > e.column {
		e.row.cells[e.column].Focus()
	}
	if commit && value != old && w.cellEdited != nil {
		w.cellEdited(CellEditEvent{RowID: e.row.data.ID, Column: e.column, OldValue: old, Value: value})
	}
}
func (w *DataGridWidget) writeCell(r *gridRow, column int, value string) {
	for len(r.data.Cells) <= column {
		r.data.Cells = append(r.data.Cells, DataCell{})
	}
	r.data.Cells[column].Value = value
	if w.sortIndex == column {
		w.resetWindow()
		w.sortRows()
		w.syncWindow()
	} else if w.rendered[r] && r.data.Cells[column].Content == nil {
		w.renderCell(r, column, r.cells[column])
	}
}

// SetCell updates the stored value without firing OnCellEdit. Custom Content
// keeps rendering itself; its Value is still used for sort and Cell.
func (w *DataGridWidget) SetCell(rowID string, column int, value string) *DataGridWidget {
	r := w.byID[rowID]
	if r == nil || column < 0 || column >= len(w.columns) {
		return w
	}
	if w.editor != nil && w.editor.row == r && w.editor.column == column {
		w.cancelEdit()
	}
	w.writeCell(r, column, value)
	return w
}
func (w *DataGridWidget) Cell(rowID string, column int) (string, bool) {
	r := w.byID[rowID]
	if r == nil || column < 0 || column >= len(w.columns) {
		return "", false
	}
	return gridValue(r, column), true
}
func (w *DataGridWidget) OnCellEdit(fn func(CellEditEvent)) *DataGridWidget {
	w.cellEdited = fn
	return w
}
