//go:build js && wasm

package ui

import (
	"github.com/23jdd/dom"
	"math"
	"strconv"
	"strings"
	"syscall/js"
	"time"
)

type MenuItem struct {
	Label            string
	Icon             IconValue
	Disabled, Danger bool
	OnClick          func()
	// Command, when non-nil, supplies the label, icon and execution callback.
	Command *ActionCommand
}
type MenuWidget struct {
	*Widget[*MenuWidget]
	summary, menu dom.Element
	label         string
	items         []MenuItem
}

func Dropdown(label string, items ...MenuItem) *MenuWidget {
	r := dom.Details().Class("lu-dropdown").Attr("data-linear-details", "")
	s := dom.Summary().Class("lu-button", "lu-secondary", "lu-md").Children(dom.Text(label), makeIcon(IconChevronDown))
	m := div("lu-menu")
	r.Children(s, m)
	w := &MenuWidget{summary: s, menu: m, label: label}
	w.Widget = widget(r, w)
	return w.SetItems(items...)
}
func menuButtons(items []MenuItem, menu dom.Element, close func()) {
	clearComponentChildren(menu)
	for _, item := range items {
		if c := item.Command; c != nil {
			b := dom.Button().Type("button").Class("lu-menu-item")
			if item.Danger {
				b.Class("lu-menu-danger")
			}
			icon, label, key := span("lu-menu-command-icon"), span("lu-menu-command-label"), span("lu-menu-shortcut")
			b.Children(icon, label, key)
			bindCommandView(b, c, func() {
				clearComponentChildren(icon)
				if c.icon != "" {
					icon.Children(makeIcon(c.icon))
				}
				setHidden(icon, c.icon == "")
				label.Text(c.label)
				key.Text(c.chord.String())
				setHidden(key, c.chord.Key == "")
				b.Disabled(item.Disabled || !c.Enabled())
			})
			b.Onclick(func(dom.Event) {
				if !item.Disabled && c.Enabled() {
					close()
					c.Execute()
				}
			})
			menu.Children(b)
			continue
		}
		b := dom.Button().Type("button").Class("lu-menu-item").Disabled(item.Disabled)
		if item.Danger {
			b.Class("lu-menu-danger")
		}
		if item.Icon != "" {
			b.Children(makeIcon(item.Icon))
		}
		b.Children(dom.Text(item.Label))
		b.Onclick(func(dom.Event) {
			close()
			if item.OnClick != nil {
				item.OnClick()
			}
		})
		menu.Children(b)
	}
}
func (w *MenuWidget) SetItems(items ...MenuItem) *MenuWidget {
	w.items = append([]MenuItem(nil), items...)
	menuButtons(w.items, w.menu, func() { w.Close(); w.summary.Focus() })
	return w
}
func (w *MenuWidget) SetText(s string) *MenuWidget {
	w.label = s
	replaceComponentChildren(w.summary, dom.Text(s), makeIcon(IconChevronDown))
	return w
}
func (w *MenuWidget) AlignEnd(v bool) *MenuWidget { w.menu.ToggleClass("lu-menu-end", v); return w }
func (w *MenuWidget) Open() *MenuWidget           { w.node.Prop("open", true); return w }
func (w *MenuWidget) Close() *MenuWidget          { w.node.Prop("open", false); return w }

type PopoverWidget struct {
	*Widget[*PopoverWidget]
	summary, panel dom.Element
}

func Popover(label string, content ...Component) *PopoverWidget {
	r := dom.Details().Class("lu-popover").Attr("data-linear-details", "")
	s := dom.Summary().Class("lu-button", "lu-secondary", "lu-md").Children(dom.Text(label), makeIcon(IconChevronDown))
	p := div("lu-popover-panel").Children(children(content)...)
	r.Children(s, p)
	w := &PopoverWidget{summary: s, panel: p}
	w.Widget = widget(r, w)
	return w
}
func (w *PopoverWidget) SetChildren(items ...Component) *PopoverWidget {
	replaceComponentChildren(w.panel, children(items)...)
	return w
}
func (w *PopoverWidget) AlignEnd(v bool) *PopoverWidget {
	w.panel.ToggleClass("lu-popover-end", v)
	return w
}
func (w *PopoverWidget) Open() *PopoverWidget  { w.node.Prop("open", true); return w }
func (w *PopoverWidget) Close() *PopoverWidget { w.node.Prop("open", false); return w }

type DialogWidget struct {
	*Widget[*DialogWidget]
	title, description, body, footer dom.Element
	confirm                          *ButtonWidget
	drawer                           bool
}

func Dialog(title string, content ...Component) *DialogWidget { return modal(title, false, content) }
func Drawer(title string, content ...Component) *DialogWidget { return modal(title, true, content) }
func modal(title string, drawer bool, content []Component) *DialogWidget {
	r := dom.Dialog().Attr("aria-label", title)
	id := uniqueID("dialog")
	r.Id(id)
	t := dom.H2().Text(title)
	d := dom.P()
	setHidden(d, true)
	b := div("lu-dialog-body").Children(children(content)...)
	f := dom.Footer().Class("lu-dialog-footer")
	w := &DialogWidget{title: t, description: d, body: b, footer: f, drawer: drawer}
	w.Widget = widget(r, w)
	closeButton := IconButton(IconClose, "Close").OnClick(func() { w.Close() })
	if drawer {
		r.Class("lu-drawer", "lu-drawer-right")
		b.RemoveClass("lu-dialog-body").Class("lu-drawer-body")
		r.Children(div("lu-drawer-layout").Children(div("lu-drawer-header").Children(div().Children(t, d), closeButton.element()), b))
	} else {
		r.Class("lu-dialog").Children(div("lu-dialog-top").Children(div().Children(t, d), closeButton.element()), b, f)
		f.Children(Button("Cancel").Variant(Secondary).OnClick(func() { w.Close() }).element())
	}
	return w
}
func (w *DialogWidget) SetTitle(s string) *DialogWidget {
	w.title.Text(s)
	w.node.Attr("aria-label", s)
	return w
}
func (w *DialogWidget) SetDescription(s string) *DialogWidget {
	w.description.Text(s)
	setHidden(w.description, s == "")
	return w
}
func (w *DialogWidget) SetChildren(items ...Component) *DialogWidget {
	replaceComponentChildren(w.body, children(items)...)
	return w
}
func (w *DialogWidget) Add(items ...Component) *DialogWidget {
	w.body.Children(children(items)...)
	return w
}
func (w *DialogWidget) Left(v bool) *DialogWidget {
	if w.drawer {
		w.node.ToggleClass("lu-drawer-left", v).ToggleClass("lu-drawer-right", !v)
	}
	return w
}
func (w *DialogWidget) Confirm(label string, fn func()) *DialogWidget {
	if w.drawer {
		return w
	}
	if w.confirm != nil {
		w.confirm.Remove()
		w.confirm = nil
	}
	if label != "" {
		w.confirm = Button(label).OnClick(func() {
			w.Close()
			if fn != nil {
				fn()
			}
		})
		w.footer.Children(w.confirm.element())
	}
	return w
}
func (w *DialogWidget) Open() *DialogWidget {
	if !w.node.GetProp("isConnected").Bool() {
		dom.Body().Children(w.node)
	}
	if !w.node.GetProp("open").Bool() {
		w.node.JSValue().Call("showModal")
	}
	return w
}
func (w *DialogWidget) Close() *DialogWidget {
	if w.node.GetProp("open").Bool() {
		w.node.JSValue().Call("close")
	}
	return w
}
func (w *DialogWidget) IsOpen() bool { return w.node.GetProp("open").Bool() }
func (w *DialogWidget) OnClose(fn func()) *DialogWidget {
	if fn == nil {
		w.on("close", w.node, "close", nil)
	} else {
		w.on("close", w.node, "close", func(dom.Event) { fn() })
	}
	return w
}

func Toast(message string) { ShowToast(message, 5*time.Second) }
func ToastRegion() *PlainWidget {
	root := dom.Id("linear-toasts")
	if root.Exists() {
		return plain(root)
	}
	return plain(div("lu-toasts").Id("linear-toasts").Attr("aria-live", "polite"))
}
func ShowToast(message string, duration time.Duration) {
	r := ToastRegion().element()
	if !r.GetProp("isConnected").Bool() {
		dom.Body().Children(r)
	}
	item := div("lu-toast")
	dismiss := IconButton(IconClose, "Dismiss").Size(Small).OnClick(func() { item.Remove() })
	item.Children(span("lu-toast-mark").Text("✓"), span().Text(message), dismiss.element())
	r.Children(item)
	if duration > 0 {
		time.AfterFunc(duration, func() {
			if item.GetProp("isConnected").Bool() {
				item.Remove()
			}
		})
	}
}

type ContextMenuWidget struct {
	*Widget[*ContextMenuWidget]
	content, trigger, menu dom.Element
}

func ContextMenu(content Component, items ...MenuItem) *ContextMenuWidget {
	r := div("lu-context")
	c := div("lu-context-content").Children(content.element())
	b := dom.Button().Class("lu-button", "lu-ghost", "lu-sm", "lu-context-trigger").Type("button").Attr("aria-label", "More actions").Children(makeIcon(IconMore))
	m := div("lu-context-menu").Attr("data-linear-context-menu", "").Attr("role", "menu")
	setHidden(m, true)
	r.Children(c, b, m)
	w := &ContextMenuWidget{content: c, trigger: b, menu: m}
	w.Widget = widget(r, w)
	r.On("contextmenu", func(e dom.Event) { e.PreventDefault(); w.openAt(e.ClientX(), e.ClientY()) })
	b.Onclick(func(dom.Event) {
		if !m.GetProp("hidden").Bool() {
			w.Close()
			return
		}
		rect := b.JSValue().Call("getBoundingClientRect")
		w.openAt(rect.Get("left").Float(), rect.Get("bottom").Float()+4)
	})
	m.Onkeydown(func(e dom.Event) {
		list := m.QueryAll("button:not(:disabled)")
		if len(list) == 0 {
			return
		}
		i := -1
		active := dom.Query(":focus")
		for j, x := range list {
			if active.Exists() && x.JSValue().Equal(active.JSValue()) {
				i = j
				break
			}
		}
		switch e.Key() {
		case "ArrowDown":
			e.PreventDefault()
			list[(i+1)%len(list)].Focus()
		case "ArrowUp":
			e.PreventDefault()
			list[(i-1+len(list)*2)%len(list)].Focus()
		case "Escape":
			e.PreventDefault()
			w.Close()
			b.Focus()
		}
	})
	return w.SetItems(items...)
}
func (w *ContextMenuWidget) SetItems(items ...MenuItem) *ContextMenuWidget {
	menuButtons(items, w.menu, func() { w.Close(); w.trigger.Focus() })
	return w
}
func (w *ContextMenuWidget) SetContent(content Component) *ContextMenuWidget {
	replaceComponentChildren(w.content, content.element())
	return w
}
func (w *ContextMenuWidget) Close() *ContextMenuWidget {
	setHidden(w.menu, true)
	w.trigger.Attr("aria-expanded", "false")
	return w
}
func (w *ContextMenuWidget) openAt(x, y float64) {
	for _, m := range dom.QueryAll("[data-linear-context-menu]") {
		setHidden(m, true)
	}
	setHidden(w.menu, false)
	w.trigger.Attr("aria-expanded", "true")
	width := w.menu.GetProp("offsetWidth").Float()
	height := w.menu.GetProp("offsetHeight").Float()
	x = math.Max(6, math.Min(x, js.Global().Get("innerWidth").Float()-width-6))
	y = math.Max(6, math.Min(y, js.Global().Get("innerHeight").Float()-height-6))
	// Generated, numeric-only positioning is private; application code has no CSS.
	w.menu.UnsafeCSS("left", strconv.FormatFloat(x, 'f', 1, 64)+"px").UnsafeCSS("top", strconv.FormatFloat(y, 'f', 1, 64)+"px")
	if first := w.menu.Query("button:not(:disabled)"); first.Exists() {
		first.Focus()
	}
}

type CommandItem struct {
	Label, Description, Keywords string
	Icon                         IconValue
	Disabled                     bool
	OnClick                      func()
}
type CommandPaletteWidget struct {
	*Widget[*CommandPaletteWidget]
	search, list, empty dom.Element
	items               []CommandItem
	buttons             []dom.Element
	highlight           int
}

func CommandPalette(items ...CommandItem) *CommandPaletteWidget {
	root := dom.Dialog().Class("lu-command-palette").Attr("aria-label", "Command palette")
	search := dom.Input().Class("lu-command-input").Type("search").Placeholder("Search commands…").Attr("aria-label", "Search commands").Attr("autofocus", "")
	list := div("lu-command-list")
	empty := dom.P().Class("lu-command-empty").Text("No matching commands.")
	w := &CommandPaletteWidget{search: search, list: list, empty: empty, highlight: -1}
	w.Widget = widget(root, w)
	root.Children(div("lu-command-search").Children(makeIcon(IconSearch), search, IconButton(IconClose, "Close").OnClick(func() { w.Close() }).element()), list, div("lu-command-footer").Children(span().Text("↑ ↓ Navigate"), span().Text("Enter Select"), span().Text("Esc Close")))
	search.Oninput(func(dom.Event) { w.filter() })
	search.Onkeydown(func(e dom.Event) {
		indices := w.visible()
		if len(indices) == 0 {
			return
		}
		switch e.Key() {
		case "ArrowDown", "ArrowUp":
			e.PreventDefault()
			p := -1
			for i, v := range indices {
				if v == w.highlight {
					p = i
					break
				}
			}
			if e.Key() == "ArrowDown" {
				p = (p + 1) % len(indices)
			} else {
				p = (p - 1 + len(indices)*2) % len(indices)
			}
			w.setHighlight(indices[p])
		case "Enter":
			e.PreventDefault()
			if w.highlight >= 0 {
				w.activate(w.highlight)
			}
		}
	})
	root.On("close", func(dom.Event) { search.Value(""); w.filter() })
	return w.SetItems(items...)
}
func (w *CommandPaletteWidget) SetItems(items ...CommandItem) *CommandPaletteWidget {
	w.items = append([]CommandItem(nil), items...)
	w.buttons = nil
	clearComponentChildren(w.list)
	for i, item := range w.items {
		b := dom.Button().Type("button").Class("lu-command-item").Disabled(item.Disabled)
		if item.Icon != "" {
			b.Children(makeIcon(item.Icon))
		}
		copy := span("lu-command-copy").Children(dom.Strong().Text(item.Label))
		if item.Description != "" {
			copy.Children(dom.Small().Text(item.Description))
		}
		b.Children(copy, makeIcon(IconChevronRight))
		b.Onclick(func(dom.Event) { w.activate(i) })
		w.buttons = append(w.buttons, b)
		w.list.Children(b)
	}
	w.list.Children(w.empty)
	w.filter()
	return w
}
func (w *CommandPaletteWidget) visible() []int {
	out := []int{}
	for i, b := range w.buttons {
		if !w.items[i].Disabled && !b.GetProp("hidden").Bool() {
			out = append(out, i)
		}
	}
	return out
}
func (w *CommandPaletteWidget) filter() {
	q := strings.Fields(strings.ToLower(w.search.GetValue()))
	n := 0
	for i, item := range w.items {
		h := strings.ToLower(item.Label + " " + item.Description + " " + item.Keywords)
		match := true
		for _, word := range q {
			if !strings.Contains(h, word) {
				match = false
				break
			}
		}
		setHidden(w.buttons[i], !match)
		if match {
			n++
		}
	}
	setHidden(w.empty, n > 0)
	w.setHighlight(-1)
	if v := w.visible(); len(v) > 0 {
		w.setHighlight(v[0])
	}
}
func (w *CommandPaletteWidget) setHighlight(i int) {
	w.highlight = i
	for n, b := range w.buttons {
		setFlag(b, "data-lu-highlight", i == n)
	}
	if i >= 0 {
		w.buttons[i].JSValue().Call("scrollIntoView", map[string]any{"block": "nearest"})
	}
}
func (w *CommandPaletteWidget) activate(i int) {
	if i < 0 || i >= len(w.items) || w.items[i].Disabled {
		return
	}
	fn := w.items[i].OnClick
	w.Close()
	if fn != nil {
		fn()
	}
}
func (w *CommandPaletteWidget) Shortcut(v bool) *CommandPaletteWidget {
	setFlag(w.node, "data-linear-command-shortcut", v)
	return w
}
func (w *CommandPaletteWidget) Open() *CommandPaletteWidget {
	if !w.node.GetProp("isConnected").Bool() {
		dom.Body().Children(w.node)
	}
	if !w.node.GetProp("open").Bool() {
		w.node.JSValue().Call("showModal")
	}
	w.search.Focus()
	return w
}
func (w *CommandPaletteWidget) Close() *CommandPaletteWidget {
	if w.node.GetProp("open").Bool() {
		w.node.JSValue().Call("close")
	}
	return w
}

type ResizableWidget struct {
	*Widget[*ResizableWidget]
	first, second, handle   dom.Element
	value, minimum, maximum float64
	vertical                bool
	changed                 func(float64)
}

func Resizable(first, second Component) *ResizableWidget {
	r := div("lu-resizable")
	a := div("lu-resizable-pane").Children(first.element())
	b := div("lu-resizable-pane").Children(second.element())
	h := div("lu-resizable-handle").Attr("role", "separator").Attr("aria-label", "Resize panels").Attr("tabindex", "0").Children(span())
	r.Children(a, h, b)
	w := &ResizableWidget{first: a, second: b, handle: h, minimum: 15, maximum: 85}
	w.Widget = widget(r, w)
	w.Direction(Horizontal)
	w.SetValue(50)
	h.Onpointerdown(func(e dom.Event) {
		if e.Button() != 0 {
			return
		}
		e.PreventDefault()
		h.Focus()
		h.JSValue().Call("setPointerCapture", e.JSValue().Get("pointerId"))
		setFlag(h, "data-dragging", true)
	})
	h.Onpointermove(func(e dom.Event) {
		if !h.HasAttr("data-dragging") {
			return
		}
		r := w.node.JSValue().Call("getBoundingClientRect")
		total := r.Get("width").Float()
		pos := e.ClientX() - r.Get("left").Float()
		if w.vertical {
			total = r.Get("height").Float()
			pos = e.ClientY() - r.Get("top").Float()
		}
		if total > 0 {
			w.change(pos / total * 100)
		}
	})
	for _, event := range []string{"pointerup", "pointercancel", "lostpointercapture"} {
		h.On(event, func(dom.Event) { setFlag(h, "data-dragging", false) })
	}
	h.Onkeydown(func(e dom.Event) {
		v := w.value
		d := 2.0
		if e.ShiftKey() {
			d = 10
		}
		switch e.Key() {
		case "ArrowRight", "ArrowDown":
			v += d
		case "ArrowLeft", "ArrowUp":
			v -= d
		case "Home":
			v = w.minimum
		case "End":
			v = w.maximum
		default:
			return
		}
		e.PreventDefault()
		w.change(v)
	})
	return w
}
func (w *ResizableWidget) Direction(d Direction) *ResizableWidget {
	w.vertical = d == Vertical || d == VerticalReverse
	if w.vertical {
		w.node.Attr("data-orientation", "vertical")
		w.handle.Attr("aria-orientation", "horizontal")
	} else {
		w.node.Attr("data-orientation", "horizontal")
		w.handle.Attr("aria-orientation", "vertical")
	}
	return w
}
func (w *ResizableWidget) Bounds(lo, hi float64) *ResizableWidget {
	lo = min(max(lo, 0), 99)
	hi = min(max(hi, lo+1), 100)
	w.minimum, w.maximum = lo, hi
	return w.SetValue(w.value)
}
func (w *ResizableWidget) SetValue(v float64) *ResizableWidget {
	w.value = math.Round(min(max(v, w.minimum), w.maximum))
	w.node.UnsafeCSS("--lu-split", strconv.FormatFloat(w.value, 'f', 0, 64)+"%")
	w.handle.Attr("aria-valuemin", fmtFloat(w.minimum)).Attr("aria-valuemax", fmtFloat(w.maximum)).Attr("aria-valuenow", fmtFloat(w.value))
	return w
}
func fmtFloat(v float64) string                                       { return strconv.FormatFloat(v, 'g', -1, 64) }
func (w *ResizableWidget) Value() float64                             { return w.value }
func (w *ResizableWidget) OnResize(fn func(float64)) *ResizableWidget { w.changed = fn; return w }
func (w *ResizableWidget) change(v float64) {
	previous := w.value
	w.SetValue(v)
	if previous != w.value && w.changed != nil {
		w.changed(w.value)
	}
}
