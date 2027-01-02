//go:build js && wasm

package ui

import "github.com/23jdd/dom"

// MenuGroup is one top-level drop-down menu in a MenuBar.
type MenuGroup struct {
	Label string
	Items []MenuItem
}

type MenuBarWidget struct{ *Widget[*MenuBarWidget] }

// MenuBar creates a desktop-style row of menus. Menu items can execute shared
// commands, or use ordinary MenuItem callbacks.
func MenuBar(groups ...MenuGroup) *MenuBarWidget {
	w := &MenuBarWidget{}
	w.Widget = widget(dom.Create("nav").Class("lu-menubar").Attr("aria-label", "Application menu"), w)
	return w.SetMenus(groups...)
}
func (w *MenuBarWidget) SetMenus(groups ...MenuGroup) *MenuBarWidget {
	items := make([]dom.Element, 0, len(groups))
	for _, g := range groups {
		menu := Dropdown(g.Label, g.Items...)
		menu.node.Class("lu-menubar-menu")
		menu.summary.RemoveClass("lu-secondary").Class("lu-ghost")
		items = append(items, menu.element())
	}
	replaceComponentChildren(w.node, items...)
	return w
}

// ToolBar is a compact horizontal container for buttons, menus and other widgets.
func ToolBar(items ...Component) *LayoutWidget {
	w := Row(items...).Align(AlignCenter).Gap(4)
	w.node.Class("lu-toolbar").Attr("role", "toolbar")
	return w
}

// StatusBar is a compact status container. Place it at the bottom of a Column
// using Spacer or normal flex layout; it does not automatically fix to the viewport.
func StatusBar(items ...Component) *LayoutWidget {
	w := Row(items...).Align(AlignCenter).Gap(8)
	w.node.Class("lu-statusbar")
	return w
}

type SplitButtonWidget struct {
	*Widget[*SplitButtonWidget]
	main    *ButtonWidget
	menu    *MenuWidget
	enabled bool
	variant Variant
	size    Size
}

// SplitButton combines a main action with a separate dropdown of alternatives.
func SplitButton(label string, items ...MenuItem) *SplitButtonWidget {
	main := Button(label)
	menu := Dropdown("", items...)
	menu.summary.Attr("aria-label", "More actions").Attr("title", "More actions").Class("lu-split-trigger")
	w := &SplitButtonWidget{main: main, menu: menu, enabled: true, variant: Primary, size: Medium}
	w.Widget = widget(div("lu-split-button").Children(main.element(), menu.element()), w)
	w.on("split-toggle", menu.summary, "click", func(e dom.Event) {
		if !w.enabled {
			e.PreventDefault()
			e.StopPropagation()
		}
	})
	return w.Variant(Primary)
}
func (w *SplitButtonWidget) OnClick(fn func()) *SplitButtonWidget        { w.main.OnClick(fn); return w }
func (w *SplitButtonWidget) Command(c *ActionCommand) *SplitButtonWidget { w.main.Command(c); return w }
func (w *SplitButtonWidget) SetText(label string) *SplitButtonWidget     { w.main.SetText(label); return w }
func (w *SplitButtonWidget) Icon(icon IconValue) *SplitButtonWidget      { w.main.Icon(icon); return w }
func (w *SplitButtonWidget) SetItems(items ...MenuItem) *SplitButtonWidget {
	w.menu.SetItems(items...)
	return w
}
func (w *SplitButtonWidget) Variant(v Variant) *SplitButtonWidget {
	w.main.Variant(v)
	replaceClass(w.menu.summary, variantClass(w.variant), variantClass(v))
	w.menu.summary.RemoveClass("lu-secondary")
	if v == Secondary {
		w.menu.summary.Class("lu-secondary")
	}
	w.variant = v
	return w
}
func (w *SplitButtonWidget) Size(v Size) *SplitButtonWidget {
	w.main.Size(v)
	replaceClass(w.menu.summary, sizeClass(w.size), sizeClass(v))
	w.size = v
	return w
}
func (w *SplitButtonWidget) SetEnabled(v bool) *SplitButtonWidget {
	w.enabled = v
	w.main.SetEnabled(v)
	w.menu.summary.Attr("aria-disabled", boolstr(!v))
	if v {
		w.menu.summary.RemoveAttr("tabindex")
	} else {
		w.menu.summary.Attr("tabindex", "-1")
		w.menu.Close()
	}
	return w
}
func (w *SplitButtonWidget) Open() *SplitButtonWidget {
	if w.enabled {
		w.menu.Open()
	}
	return w
}
func (w *SplitButtonWidget) Close() *SplitButtonWidget { w.menu.Close(); return w }

// PropertyItem pairs a property name with a caller-owned editor Component.
// This avoids reflection and preserves typed, imperative editor state.
type PropertyItem struct {
	Name   string
	Editor Component
}
type PropertyGridWidget struct {
	*Widget[*PropertyGridWidget]
	items []PropertyItem
}

// PropertyGrid creates a two-column property inspector from arbitrary editors.
func PropertyGrid(items ...PropertyItem) *PropertyGridWidget {
	w := &PropertyGridWidget{}
	w.Widget = widget(div("lu-property-grid"), w)
	return w.SetItems(items...)
}
func (w *PropertyGridWidget) SetItems(items ...PropertyItem) *PropertyGridWidget {
	w.items = append([]PropertyItem(nil), items...)
	nodes := make([]dom.Element, 0, len(items))
	for _, item := range items {
		editor := div("lu-property-editor")
		if item.Editor != nil {
			editor.Children(item.Editor.element())
		}
		nodes = append(nodes, div("lu-property-row").Children(span("lu-property-name").Text(item.Name), editor))
	}
	replaceComponentChildren(w.node, nodes...)
	return w
}
func (w *PropertyGridWidget) Add(items ...PropertyItem) *PropertyGridWidget {
	return w.SetItems(append(append([]PropertyItem(nil), w.items...), items...)...)
}
func (w *PropertyGridWidget) Clear() *PropertyGridWidget { return w.SetItems() }
func (w *PropertyGridWidget) LabelWidth(px float64) *PropertyGridWidget {
	w.node.UnsafeCSS("--lu-property-label", Px(max(0, px)).String())
	return w
}

// TimelineItem describes one time-ordered activity or milestone. The order is
// supplied by the caller and the Time field is a display label.
type TimelineItem struct {
	Title, Time, Description string
	Icon                     IconValue
	Tone                     Tone
}
type TimelineWidget struct {
	*Widget[*TimelineWidget]
	items []TimelineItem
}

// Timeline creates a vertical activity/milestone timeline.
func Timeline(items ...TimelineItem) *TimelineWidget {
	w := &TimelineWidget{}
	w.Widget = widget(div("lu-timeline").Attr("role", "list"), w)
	return w.SetItems(items...)
}
func (w *TimelineWidget) SetItems(items ...TimelineItem) *TimelineWidget {
	w.items = append([]TimelineItem(nil), items...)
	clearComponentChildren(w.node)
	for _, item := range items {
		marker := span("lu-timeline-marker").Attr("data-tone", string(item.Tone))
		if item.Icon != "" {
			marker.Children(makeIcon(item.Icon))
		}
		content := div("lu-timeline-copy").Children(div("lu-timeline-heading").Children(dom.Strong().Text(item.Title), span("lu-muted").Text(item.Time)))
		if item.Description != "" {
			content.Children(span("lu-timeline-description").Text(item.Description))
		}
		w.node.Children(div("lu-timeline-item").Attr("role", "listitem").Children(marker, content))
	}
	return w
}
func (w *TimelineWidget) Add(items ...TimelineItem) *TimelineWidget {
	return w.SetItems(append(append([]TimelineItem(nil), w.items...), items...)...)
}
func (w *TimelineWidget) Clear() *TimelineWidget { return w.SetItems() }
