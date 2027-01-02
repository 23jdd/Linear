//go:build js && wasm

package ui

import (
	"github.com/23jdd/dom"
)

type TableWidget struct {
	*Widget[*TableWidget]
	table, head, body, caption dom.Element
}

func Table(headers ...string) *TableWidget {
	root := div("lu-table-wrap")
	table := dom.Table().Class("lu-table")
	caption := dom.Create("caption")
	setHidden(caption, true)
	head := dom.Thead()
	body := dom.Tbody()
	table.Children(caption, head, body)
	root.Children(table)
	w := &TableWidget{table: table, head: head, body: body, caption: caption}
	w.Widget = widget(root, w)
	return w.SetHeaders(headers...)
}
func (w *TableWidget) SetHeaders(headers ...string) *TableWidget {
	row := dom.Tr()
	for _, h := range headers {
		row.Children(dom.Th().Attr("scope", "col").Text(h))
	}
	replaceComponentChildren(w.head, row)
	return w
}
func (w *TableWidget) SetRows(rows ...[]string) *TableWidget {
	clearComponentChildren(w.body)
	for _, row := range rows {
		w.AddRow(row...)
	}
	return w
}
func (w *TableWidget) AddRow(cells ...string) *TableWidget {
	row := dom.Tr()
	for _, c := range cells {
		row.Children(dom.Td().Text(c))
	}
	w.body.Children(row)
	return w
}
func (w *TableWidget) Caption(s string) *TableWidget {
	w.caption.Text(s)
	setHidden(w.caption, s == "")
	return w
}

type ListItem struct {
	Title, Description string
	Icon               IconValue
	Active             bool
	OnClick            func()
	Trailing           Component
}
type ListWidget struct{ *Widget[*ListWidget] }

func List(items ...ListItem) *ListWidget {
	w := &ListWidget{}
	w.Widget = widget(dom.Ul().Class("lu-list"), w)
	return w.SetItems(items...)
}
func (w *ListWidget) SetItems(items ...ListItem) *ListWidget {
	for _, item := range items {
		if item.Trailing != nil {
			item.Trailing.element().Detach()
		}
	}
	clearComponentChildren(w.node)
	for _, item := range items {
		row := dom.Li().Class("lu-list-row")
		if item.Active {
			row.Class("lu-nav-active")
		}
		main := div("lu-list-main")
		if item.OnClick != nil {
			main = dom.Button().Type("button").Class("lu-list-main").Onclick(func(dom.Event) { item.OnClick() })
		}
		if item.Icon != "" {
			main.Children(makeIcon(item.Icon))
		}
		text := span("lu-list-copy").Children(dom.Strong().Text(item.Title))
		if item.Description != "" {
			text.Children(dom.Small().Text(item.Description))
		}
		main.Children(text)
		row.Children(main)
		if item.Trailing != nil {
			row.Children(div("lu-list-trailing").Children(item.Trailing.element()))
		}
		w.node.Children(row)
	}
	return w
}

type TreeNode struct {
	Label            string
	Icon             IconValue
	Expanded, Active bool
	Children         []TreeNode
	OnClick          func()
}
type TreeWidget struct{ *Widget[*TreeWidget] }

func Tree(nodes ...TreeNode) *TreeWidget {
	w := &TreeWidget{}
	w.Widget = widget(dom.Nav().Class("lu-tree").Attr("aria-label", "Tree"), w)
	return w.SetNodes(nodes...)
}
func (w *TreeWidget) SetNodes(nodes ...TreeNode) *TreeWidget {
	replaceComponentChildren(w.node, treeNodes(nodes))
	return w
}
func treeNodes(nodes []TreeNode) dom.Element {
	list := dom.Ul().Class("lu-tree-items")
	for _, n := range nodes {
		li := dom.Li()
		if len(n.Children) > 0 {
			summary := dom.Summary().Class("lu-tree-row").Children(makeIcon(IconChevronRight))
			if n.Icon != "" {
				summary.Children(makeIcon(n.Icon))
			}
			summary.Children(dom.Text(n.Label))
			li.Children(dom.Details().Prop("open", n.Expanded).Children(summary, treeNodes(n.Children)))
		} else {
			row := dom.Span().Class("lu-tree-row", "lu-tree-leaf")
			if n.OnClick != nil {
				row = dom.Button().Type("button").Class("lu-tree-row", "lu-tree-leaf").Onclick(func(dom.Event) { n.OnClick() })
			}
			if n.Active {
				row.Class("lu-nav-active")
			}
			if n.Icon != "" {
				row.Children(makeIcon(n.Icon))
			}
			row.Children(dom.Text(n.Label))
			li.Children(row)
		}
		list.Children(li)
	}
	return list
}

type AccordionItem struct {
	Title   string
	Content Component
	Open    bool
}
type AccordionWidget struct {
	*Widget[*AccordionWidget]
	id        string
	exclusive bool
	items     []dom.Element
}

func Accordion(items ...AccordionItem) *AccordionWidget {
	w := &AccordionWidget{id: uniqueID("accordion")}
	w.Widget = widget(div("lu-accordion"), w)
	return w.SetItems(items...)
}
func (w *AccordionWidget) SetItems(items ...AccordionItem) *AccordionWidget {
	for _, i := range items {
		if i.Content != nil {
			i.Content.element().Detach()
		}
	}
	clearComponentChildren(w.node)
	w.items = nil
	for _, i := range items {
		d := dom.Details().Prop("open", i.Open)
		if w.exclusive {
			d.Attr("name", w.id)
		}
		panel := div("lu-accordion-panel")
		if i.Content != nil {
			panel.Children(i.Content.element())
		}
		d.Children(dom.Summary().Children(span().Text(i.Title), makeIcon(IconChevronDown)), panel)
		w.items = append(w.items, d)
		w.node.Children(d)
	}
	return w
}
func (w *AccordionWidget) Exclusive(v bool) *AccordionWidget {
	w.exclusive = v
	for _, d := range w.items {
		if v {
			d.Attr("name", w.id)
		} else {
			d.RemoveAttr("name")
		}
	}
	return w
}
func (w *AccordionWidget) SetOpen(index int, v bool) *AccordionWidget {
	if index >= 0 && index < len(w.items) {
		w.items[index].Prop("open", v)
	}
	return w
}

type Tab struct {
	Label    string
	Content  Component
	Disabled bool
}
type TabsWidget struct {
	*Widget[*TabsWidget]
	id              string
	bar             dom.Element
	tabs            []Tab
	buttons, panels []dom.Element
	active          int
	changed         func(int)
}

func Tabs(tabs ...Tab) *TabsWidget {
	root := div("lu-tabs")
	bar := div("lu-tab-list").Attr("role", "tablist")
	root.Children(bar)
	w := &TabsWidget{bar: bar, id: uniqueID("tabs"), active: -1}
	w.Widget = widget(root, w)
	return w.SetTabs(tabs...)
}
func (w *TabsWidget) SetTabs(tabs ...Tab) *TabsWidget {
	for _, t := range tabs {
		if t.Content != nil {
			t.Content.element().Detach()
		}
	}
	clearComponentChildren(w.bar)
	for _, p := range w.panels {
		p.Remove()
	}
	w.tabs = append([]Tab(nil), tabs...)
	w.buttons = nil
	w.panels = nil
	for i, t := range tabs {
		bid, pid := w.id+"-tab-"+str(i), w.id+"-panel-"+str(i)
		b := dom.Button().Type("button").Class("lu-tab").Text(t.Label).Id(bid).Attr("role", "tab").Attr("aria-controls", pid).Disabled(t.Disabled)
		p := div("lu-tab-panel").Id(pid).Attr("role", "tabpanel").Attr("aria-labelledby", bid).Attr("tabindex", "0")
		if t.Content != nil {
			p.Children(t.Content.element())
		}
		b.Onclick(func(dom.Event) { w.selectTab(i, true) })
		b.Onkeydown(func(e dom.Event) {
			idx := w.nextTab(i, e.Key())
			if idx >= 0 {
				e.PreventDefault()
				w.selectTab(idx, true)
				w.buttons[idx].Focus()
			}
		})
		w.buttons = append(w.buttons, b)
		w.panels = append(w.panels, p)
		w.bar.Children(b)
		w.node.Children(p)
	}
	if w.active < 0 || w.active >= len(w.tabs) || w.tabs[w.active].Disabled {
		w.active = -1
		for i, t := range w.tabs {
			if !t.Disabled {
				w.active = i
				break
			}
		}
	}
	w.selectTab(w.active, false)
	return w
}
func (w *TabsWidget) nextTab(i int, key string) int {
	n := len(w.tabs)
	if n == 0 {
		return -1
	}
	step, start := 0, i
	switch key {
	case "ArrowRight":
		step = 1
	case "ArrowLeft":
		step = -1
	case "Home":
		step = 1
		start = -1
	case "End":
		step = -1
		start = n
	default:
		return -1
	}
	for j := 1; j <= n; j++ {
		p := (start + j*step + n*2) % n
		if !w.tabs[p].Disabled {
			return p
		}
	}
	return -1
}
func (w *TabsWidget) selectTab(i int, notify bool) {
	if i >= 0 && (i >= len(w.tabs) || w.tabs[i].Disabled) {
		return
	}
	old := w.active
	w.active = i
	for j, b := range w.buttons {
		selected := i == j
		b.Attr("aria-selected", boolstr(selected))
		if selected {
			b.Attr("tabindex", "0")
		} else {
			b.Attr("tabindex", "-1")
		}
		setHidden(w.panels[j], !selected)
	}
	if notify && old != i && w.changed != nil {
		w.changed(i)
	}
}
func (w *TabsWidget) SetActive(i int) *TabsWidget       { w.selectTab(i, false); return w }
func (w *TabsWidget) Active() int                       { return w.active }
func (w *TabsWidget) OnChange(fn func(int)) *TabsWidget { w.changed = fn; return w }

type Crumb struct {
	Label   string
	OnClick func()
}
type BreadcrumbWidget struct{ *Widget[*BreadcrumbWidget] }

func Breadcrumb(items ...Crumb) *BreadcrumbWidget {
	w := &BreadcrumbWidget{}
	w.Widget = widget(dom.Nav().Class("lu-breadcrumb").Attr("aria-label", "Breadcrumb"), w)
	return w.SetItems(items...)
}
func (w *BreadcrumbWidget) SetItems(items ...Crumb) *BreadcrumbWidget {
	clearComponentChildren(w.node)
	for i, item := range items {
		if i > 0 {
			w.node.Children(makeIcon(IconChevronRight))
		}
		n := span().Text(item.Label)
		if i == len(items)-1 {
			n.Attr("aria-current", "page")
		} else if item.OnClick != nil {
			n = dom.Button().Type("button").Class("lu-button", "lu-ghost", "lu-sm").Text(item.Label).Onclick(func(dom.Event) { item.OnClick() })
		}
		w.node.Children(n)
	}
	return w
}

type PaginationWidget struct {
	*Widget[*PaginationWidget]
	page, total int
	changed     func(int)
}

func Pagination(total int) *PaginationWidget {
	w := &PaginationWidget{page: 1, total: max(0, total)}
	w.Widget = widget(dom.Nav().Class("lu-pagination").Attr("aria-label", "Pagination"), w)
	w.render()
	return w
}
func (w *PaginationWidget) SetPage(v int) *PaginationWidget {
	w.page = clamp(v, 1, max(1, w.total))
	w.render()
	return w
}
func (w *PaginationWidget) Page() int { return w.page }
func (w *PaginationWidget) SetTotal(v int) *PaginationWidget {
	w.total = max(0, v)
	return w.SetPage(w.page)
}
func (w *PaginationWidget) OnChange(fn func(int)) *PaginationWidget { w.changed = fn; return w }
func (w *PaginationWidget) choose(p int) {
	if p == w.page {
		return
	}
	w.SetPage(p)
	if w.changed != nil {
		w.changed(w.page)
	}
}
func (w *PaginationWidget) render() {
	clearComponentChildren(w.node)
	if w.total == 0 {
		return
	}
	prev := IconButton(IconChevronLeft, "Previous page").Size(Small).Variant(Secondary).SetEnabled(w.page > 1).OnClick(func() { w.choose(w.page - 1) })
	w.node.Children(prev.element())
	pages := []int{1}
	for p := max(2, w.page-1); p <= min(w.total-1, w.page+1); p++ {
		pages = append(pages, p)
	}
	if w.total > 1 {
		pages = append(pages, w.total)
	}
	last := 0
	for _, p := range pages {
		if last != 0 && p-last > 1 {
			w.node.Children(span("lu-muted").Text("…"))
		}
		b := Button(str(p)).Size(Small).Variant(Ghost).OnClick(func() { w.choose(p) })
		if p == w.page {
			b.node.Class("lu-page-active").Attr("aria-current", "page")
		}
		w.node.Children(b.element())
		last = p
	}
	w.node.Children(IconButton(IconChevronRight, "Next page").Size(Small).Variant(Secondary).SetEnabled(w.page < w.total).OnClick(func() { w.choose(w.page + 1) }).element())
}
