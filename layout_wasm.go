//go:build js && wasm

package ui

import "github.com/23jdd/dom"

type LayoutWidget struct {
	*Widget[*LayoutWidget]
	content dom.Element
}

func layout(root dom.Element, items []Component) *LayoutWidget {
	w := &LayoutWidget{content: root}
	w.Widget = widget(root, w)
	return w.Add(items...)
}
func Flex(items ...Component) *LayoutWidget {
	return layout(div("lu-flex").FlexRow().ItemsStretch(), items)
}
func Row(items ...Component) *LayoutWidget { return Flex(items...) }
func Stack(items ...Component) *LayoutWidget {
	return layout(div("lu-flex", "lu-stack").FlexCol().ItemsStretch(), items)
}
func Column(items ...Component) *LayoutWidget { return Stack(items...) }
func Grid(columns int, items ...Component) *LayoutWidget {
	return layout(div("lu-grid").GridCols(max(1, columns)), items)
}
func Container(items ...Component) *LayoutWidget {
	return layout(div("lu-container").MaxW(Px(1200)), items)
}
func Scroll(items ...Component) *LayoutWidget { return layout(div("lu-wasm-scroll"), items) }
func Spacer() *LayoutWidget                   { return Flex().Grow(1) }
func (w *LayoutWidget) Add(items ...Component) *LayoutWidget {
	w.content.Children(children(items)...)
	return w
}
func (w *LayoutWidget) SetChildren(items ...Component) *LayoutWidget {
	replaceComponentChildren(w.content, children(items)...)
	return w
}
func (w *LayoutWidget) Clear() *LayoutWidget         { clearComponentChildren(w.content); return w }
func (w *LayoutWidget) Gap(px float64) *LayoutWidget { w.node.Gap(Px(px)); return w }
func (w *LayoutWidget) GapX(px float64) *LayoutWidget {
	w.node.GapX(Px(px))
	return w
}
func (w *LayoutWidget) GapY(px float64) *LayoutWidget {
	w.node.GapY(Px(px))
	return w
}
func (w *LayoutWidget) Columns(n int) *LayoutWidget { w.node.GridCols(max(1, n)); return w }
func (w *LayoutWidget) Wrap(v bool) *LayoutWidget {
	if v {
		w.node.FlexWrap()
	} else {
		w.node.FlexNowrap()
	}
	return w
}
func (w *LayoutWidget) Direction(v Direction) *LayoutWidget {
	switch v {
	case Vertical:
		w.node.FlexCol()
	case HorizontalReverse:
		w.node.FlexRowReverse()
	case VerticalReverse:
		w.node.FlexColReverse()
	default:
		w.node.FlexRow()
	}
	return w
}
func (w *LayoutWidget) Align(v Alignment) *LayoutWidget {
	switch v {
	case AlignStart:
		w.node.ItemsStart()
	case AlignCenter:
		w.node.ItemsCenter()
	case AlignEnd:
		w.node.ItemsEnd()
	case AlignBaseline:
		w.node.ItemsBaseline()
	default:
		w.node.ItemsStretch()
	}
	return w
}
func (w *LayoutWidget) Justify(v Justification) *LayoutWidget {
	switch v {
	case JustifyCenter:
		w.node.JustifyCenter()
	case JustifyEnd:
		w.node.JustifyEnd()
	case JustifyBetween:
		w.node.JustifyBetween()
	case JustifyAround:
		w.node.JustifyAround()
	case JustifyEvenly:
		w.node.JustifyEvenly()
	default:
		w.node.JustifyStart()
	}
	return w
}

type CardWidget struct {
	*Widget[*CardWidget]
	header, title, description, body dom.Element
}

func Card(title string, items ...Component) *CardWidget {
	root := dom.Section().Class("lu-card")
	h := dom.Header().Class("lu-card-header")
	t := dom.H3()
	p := dom.P()
	b := div("lu-card-body")
	root.Children(h.Children(t, p), b.Children(children(items)...))
	w := &CardWidget{header: h, title: t, description: p, body: b}
	w.Widget = widget(root, w)
	return w.SetTitle(title).SetDescription("")
}
func (w *CardWidget) SetTitle(s string) *CardWidget {
	w.title.Text(s)
	setHidden(w.title, s == "")
	w.updateHeader()
	return w
}
func (w *CardWidget) SetDescription(s string) *CardWidget {
	w.description.Text(s)
	setHidden(w.description, s == "")
	w.updateHeader()
	return w
}
func (w *CardWidget) updateHeader() {
	setHidden(w.header, w.title.GetText() == "" && w.description.GetText() == "")
}
func (w *CardWidget) Add(items ...Component) *CardWidget {
	w.body.Children(children(items)...)
	return w
}
func (w *CardWidget) SetChildren(items ...Component) *CardWidget {
	replaceComponentChildren(w.body, children(items)...)
	return w
}
func (w *CardWidget) Clear() *CardWidget { clearComponentChildren(w.body); return w }

type HeaderWidget struct {
	*Widget[*HeaderWidget]
	title, description, actions dom.Element
}

func Header(title string, actions ...Component) *HeaderWidget {
	root := dom.Header().Class("lu-header")
	t := dom.H2().Text(title)
	d := dom.P()
	setHidden(d, true)
	a := div("lu-header-actions").Children(children(actions)...)
	root.Children(div("lu-header-text").Children(t, d), a)
	w := &HeaderWidget{title: t, description: d, actions: a}
	w.Widget = widget(root, w)
	return w
}
func (w *HeaderWidget) SetTitle(s string) *HeaderWidget { w.title.Text(s); return w }
func (w *HeaderWidget) SetDescription(s string) *HeaderWidget {
	w.description.Text(s)
	setHidden(w.description, s == "")
	return w
}
func (w *HeaderWidget) SetActions(items ...Component) *HeaderWidget {
	replaceComponentChildren(w.actions, children(items)...)
	return w
}

type NavItem struct {
	Label            string
	Icon             IconValue
	Active, Disabled bool
	OnClick          func()
}
type SidebarWidget struct {
	*Widget[*SidebarWidget]
	title, nav, footer dom.Element
	items              []NavItem
	active             int
}

func Sidebar(title string, items ...NavItem) *SidebarWidget {
	root := dom.Aside().Class("lu-sidebar")
	t := div("lu-sidebar-title").Text(title)
	n := dom.Nav().Class("lu-sidebar-nav").Attr("aria-label", title)
	f := div("lu-sidebar-footer")
	root.Children(t, n, f)
	w := &SidebarWidget{title: t, nav: n, footer: f, active: -1}
	w.Widget = widget(root, w)
	return w.SetItems(items...)
}
func (w *SidebarWidget) SetTitle(v string) *SidebarWidget {
	w.title.Text(v)
	w.nav.Attr("aria-label", v)
	return w
}
func (w *SidebarWidget) SetFooter(items ...Component) *SidebarWidget {
	replaceComponentChildren(w.footer, children(items)...)
	return w
}
func (w *SidebarWidget) SetItems(items ...NavItem) *SidebarWidget {
	w.items = append([]NavItem(nil), items...)
	w.active = -1
	clearComponentChildren(w.nav)
	for i, item := range w.items {
		b := dom.Button().Type("button").Class("lu-nav-item").Disabled(item.Disabled)
		if item.Icon != "" {
			b.Children(makeIcon(item.Icon))
		}
		b.Children(dom.Text(item.Label))
		if item.Disabled {
			b.Class("lu-nav-disabled")
		}
		if item.Active {
			w.active = i
		}
		b.Onclick(func(dom.Event) {
			w.SetActive(i)
			if item.OnClick != nil {
				item.OnClick()
			}
		})
		w.nav.Children(b)
	}
	return w.SetActive(w.active)
}
func (w *SidebarWidget) SetActive(i int) *SidebarWidget {
	if i >= 0 && i < len(w.items) && !w.items[i].Disabled {
		w.active = i
	} else {
		w.active = -1
	}
	for j, n := range w.nav.ChildNodes() {
		n.ToggleClass("lu-nav-active", j == w.active)
		if j == w.active {
			n.Attr("aria-current", "page")
		} else {
			n.RemoveAttr("aria-current")
		}
	}
	return w
}
