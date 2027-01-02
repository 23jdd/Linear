//go:build js && wasm

package ui

import (
	"math"
	"strconv"
	"syscall/js"

	"github.com/23jdd/dom"
)

// DockRegion identifies one of the five docking areas in a workspace.
type DockRegion string

const (
	DockLeft   DockRegion = "left"
	DockRight  DockRegion = "right"
	DockTop    DockRegion = "top"
	DockBottom DockRegion = "bottom"
	DockCenter DockRegion = "center"
)

var dockRegions = []DockRegion{DockTop, DockLeft, DockCenter, DockRight, DockBottom}

func validDockRegion(region DockRegion) bool {
	switch region {
	case DockLeft, DockRight, DockTop, DockBottom, DockCenter:
		return true
	}
	return false
}

// DockPanelWidget houses a retained component. Its key defaults to its title;
// assign a unique Key before adding panels with the same title to a layout.
type DockPanelWidget struct {
	*Widget[*DockPanelWidget]
	key, title string
	closable   bool
}

func DockPanel(title string, content Component) *DockPanelWidget {
	p := &DockPanelWidget{key: title, title: title, closable: true}
	node := div("lu-dock-panel").Attr("role", "tabpanel").Attr("aria-label", title)
	if content != nil {
		node.Children(content.element())
	}
	p.Widget = widget(node, p)
	return p
}
func (p *DockPanelWidget) Key(id string) *DockPanelWidget {
	if id != "" {
		p.key = id
	}
	return p
}
func (p *DockPanelWidget) Closable(v bool) *DockPanelWidget { p.closable = v; return p }
func (p *DockPanelWidget) PanelKey() string                 { return p.key }

// DockPanelState records a panel's region and visibility. The order within
// DockLayoutState.Panels also records the visible tab order.
type DockPanelState struct {
	ID     string     `json:"id"`
	Region DockRegion `json:"region"`
	Closed bool       `json:"closed"`
}

// DockLayoutState is JSON serializable. Only presentation state is stored,
// not the widgets or their application data.
type DockLayoutState struct {
	Panels []DockPanelState       `json:"panels"`
	Active map[DockRegion]string  `json:"active"`
	Sizes  map[DockRegion]float64 `json:"sizes"`
}

type dockEntry struct {
	panel  *DockPanelWidget
	region DockRegion
	closed bool
}
type dockGroup struct {
	root, tabs, body dom.Element
}

type DockLayoutWidget struct {
	*Widget[*DockLayoutWidget]
	groups        map[DockRegion]dockGroup
	handles       map[DockRegion]dom.Element
	panels        map[string]*dockEntry
	order         []string
	active        map[DockRegion]string
	sizes         map[DockRegion]float64
	pool, overlay dom.Element
	dragID        string
	changed       func(DockLayoutState)
}

// DockLayout constructs a five-region IDE-style workspace. Multiple panels
// in the same region form a tab group. Edge regions are resizable.
func DockLayout() *DockLayoutWidget {
	w := &DockLayoutWidget{
		groups: make(map[DockRegion]dockGroup), handles: make(map[DockRegion]dom.Element),
		panels: make(map[string]*dockEntry), active: make(map[DockRegion]string),
		sizes: map[DockRegion]float64{DockLeft: 220, DockRight: 240, DockTop: 130, DockBottom: 160},
		pool:  div("lu-dock-pool"), overlay: div("lu-dock-overlay"),
	}
	root := div("lu-dock")
	w.Widget = widget(root, w)
	for _, region := range dockRegions {
		tabs := div("lu-dock-tabs").Attr("role", "tablist").Attr("aria-label", string(region)+" panels")
		body := div("lu-dock-body")
		group := div("lu-dock-group").Attr("data-dock-region", string(region)).Children(tabs, body)
		w.groups[region] = dockGroup{group, tabs, body}
		if region != DockCenter {
			w.handles[region] = w.resizeHandle(region)
		}
		target := div("lu-dock-drop").Attr("data-dock-target", string(region)).Text(string(region))
		w.overlay.Children(target)
	}
	setHidden(w.pool, true)
	setHidden(w.overlay, true)
	root.Children(w.groups[DockTop].root, w.handles[DockTop],
		div("lu-dock-middle").Children(w.groups[DockLeft].root, w.handles[DockLeft],
			w.groups[DockCenter].root, w.handles[DockRight], w.groups[DockRight].root),
		w.handles[DockBottom], w.groups[DockBottom].root, w.pool, w.overlay)
	w.sync()
	return w
}

func (w *DockLayoutWidget) Left(items ...Component) *DockLayoutWidget { return w.add(DockLeft, items) }
func (w *DockLayoutWidget) Right(items ...Component) *DockLayoutWidget {
	return w.add(DockRight, items)
}
func (w *DockLayoutWidget) Top(items ...Component) *DockLayoutWidget { return w.add(DockTop, items) }
func (w *DockLayoutWidget) Bottom(items ...Component) *DockLayoutWidget {
	return w.add(DockBottom, items)
}
func (w *DockLayoutWidget) Center(items ...Component) *DockLayoutWidget {
	return w.add(DockCenter, items)
}

func (w *DockLayoutWidget) add(region DockRegion, items []Component) *DockLayoutWidget {
	for _, item := range items {
		if item == nil {
			continue
		}
		p, ok := item.(*DockPanelWidget)
		if !ok {
			title := string(region)
			if region == DockCenter {
				title = "Workspace"
			}
			id := string(region)
			for i := 2; w.panels[id] != nil; i++ {
				id = string(region) + "-" + strconv.Itoa(i)
			}
			p = DockPanel(title, item).Key(id).Closable(false)
		}
		if p.key == "" {
			panic("Linear: dock panel key must not be empty")
		}
		if old := w.panels[p.key]; old != nil {
			if old.panel != p {
				panic("Linear: duplicate dock panel key: " + p.key)
			}
			w.move(p.key, region, false)
			continue
		}
		w.panels[p.key] = &dockEntry{panel: p, region: region}
		w.order = append(w.order, p.key)
		if w.active[region] == "" {
			w.active[region] = p.key
		}
	}
	w.sync()
	return w
}

func (w *DockLayoutWidget) regionIDs(region DockRegion) []string {
	var ids []string
	for _, id := range w.order {
		entry := w.panels[id]
		if entry.region == region && !entry.closed {
			ids = append(ids, id)
		}
	}
	return ids
}

// Select chooses an open panel. It does not call OnLayoutChange.
func (w *DockLayoutWidget) Select(id string) *DockLayoutWidget {
	if e := w.panels[id]; e != nil && !e.closed {
		w.active[e.region] = id
		w.sync()
	}
	return w
}
func (w *DockLayoutWidget) Active(region DockRegion) string { return w.active[region] }

// MovePanel moves (or reopens) a retained panel as a tab in another area.
func (w *DockLayoutWidget) MovePanel(id string, region DockRegion) *DockLayoutWidget {
	w.move(id, region, false)
	return w
}
func (w *DockLayoutWidget) move(id string, region DockRegion, notify bool) {
	e := w.panels[id]
	if e == nil || !validDockRegion(region) {
		return
	}
	if e.region != region {
		for i, key := range w.order {
			if key == id {
				w.order = append(w.order[:i], w.order[i+1:]...)
				break
			}
		}
		w.order = append(w.order, id)
	}
	e.region, e.closed = region, false
	w.active[region] = id
	w.sync()
	if notify {
		w.notify()
	}
}

// ClosePanel hides a closable panel without destroying its content.
func (w *DockLayoutWidget) ClosePanel(id string) *DockLayoutWidget {
	w.close(id, false)
	return w
}
func (w *DockLayoutWidget) close(id string, notify bool) {
	if e := w.panels[id]; e != nil && e.panel.closable && !e.closed {
		e.closed = true
		w.sync()
		if notify {
			w.notify()
		}
	}
}
func (w *DockLayoutWidget) OpenPanel(id string) *DockLayoutWidget {
	if e := w.panels[id]; e != nil {
		w.move(id, e.region, false)
	}
	return w
}
func (w *DockLayoutWidget) PanelRegion(id string) (region DockRegion, open bool) {
	if e := w.panels[id]; e != nil {
		return e.region, !e.closed
	}
	return "", false
}

// SetRegionSize sets an edge's desired width or height in CSS pixels.
// The actual visible size is constrained by the available workspace.
func (w *DockLayoutWidget) SetRegionSize(region DockRegion, pixels float64) *DockLayoutWidget {
	if _, ok := w.sizes[region]; ok && finiteNumber(pixels) {
		w.sizes[region] = min(16384, max(80, pixels))
		w.applySizes()
	}
	return w
}
func (w *DockLayoutWidget) RegionSize(region DockRegion) float64 { return w.sizes[region] }
func (w *DockLayoutWidget) applySizes() {
	for region, value := range w.sizes {
		w.node.UnsafeCSS("--lu-dock-"+string(region), Px(value).String())
		w.handles[region].Attr("aria-valuenow", strconv.Itoa(int(value)))
	}
}

func (w *DockLayoutWidget) notify() {
	if w.changed != nil {
		w.changed(w.SaveLayout())
	}
}

// OnLayoutChange reports user tab selection, drag/drop, closing and resizing.
// Programmatic layout methods do not invoke this callback.
func (w *DockLayoutWidget) OnLayoutChange(fn func(DockLayoutState)) *DockLayoutWidget {
	w.changed = fn
	return w
}
func (w *DockLayoutWidget) SaveLayout() DockLayoutState {
	s := DockLayoutState{Active: make(map[DockRegion]string), Sizes: make(map[DockRegion]float64)}
	for _, id := range w.order {
		e := w.panels[id]
		s.Panels = append(s.Panels, DockPanelState{ID: id, Region: e.region, Closed: e.closed})
	}
	for region, id := range w.active {
		s.Active[region] = id
	}
	for region, size := range w.sizes {
		s.Sizes[region] = size
	}
	return s
}

// RestoreLayout applies saved state to panels already added to the workspace.
// Unknown IDs, invalid regions and duplicate records are ignored; new panels
// not present in the saved state keep their original placement.
func (w *DockLayoutWidget) RestoreLayout(state DockLayoutState) *DockLayoutWidget {
	seen := make(map[string]bool)
	order := make([]string, 0, len(w.order))
	for _, saved := range state.Panels {
		e := w.panels[saved.ID]
		if e == nil || seen[saved.ID] || !validDockRegion(saved.Region) {
			continue
		}
		seen[saved.ID] = true
		e.region, e.closed = saved.Region, saved.Closed && e.panel.closable
		order = append(order, saved.ID)
	}
	for _, id := range w.order {
		if !seen[id] {
			order = append(order, id)
		}
	}
	w.order = order
	for region, id := range state.Active {
		if validDockRegion(region) {
			w.active[region] = id
		}
	}
	for region, size := range state.Sizes {
		w.SetRegionSize(region, size)
	}
	w.sync()
	return w
}

func (w *DockLayoutWidget) sync() {
	if w.dragID != "" {
		w.endDrag()
	}
	// Move retained nodes before rebuilding headers. Content is never cleared
	// or reconstructed when docking, selecting, or closing a panel.
	for _, id := range w.order {
		e := w.panels[id]
		destination := w.groups[e.region].body
		if e.closed {
			destination = w.pool
		}
		node := e.panel.element()
		if !node.JSValue().Get("parentNode").Equal(destination.JSValue()) {
			destination.Children(node)
		}
	}
	for _, region := range dockRegions {
		group := w.groups[region]
		ids := w.regionIDs(region)
		active := w.active[region]
		valid := false
		for _, id := range ids {
			if id == active {
				valid = true
				break
			}
		}
		if !valid {
			active = ""
			if len(ids) != 0 {
				active = ids[0]
			}
			w.active[region] = active
		}
		setHidden(group.root, len(ids) == 0 && region != DockCenter)
		if region != DockCenter {
			setHidden(w.handles[region], len(ids) == 0)
		}
		clearComponentChildren(group.tabs)
		for _, id := range ids {
			entry := w.panels[id]
			selected := id == active
			setHidden(entry.panel.node, !selected)
			group.tabs.Children(w.makeTab(id, entry, selected))
		}
	}
	w.applySizes()
}

func (w *DockLayoutWidget) makeTab(id string, entry *dockEntry, selected bool) dom.Element {
	region := entry.region
	tab := dom.Button().Type("button").Class("lu-dock-tab").Text(entry.panel.title).
		Attr("role", "tab").Attr("aria-selected", boolstr(selected)).Attr("data-dock-id", id)
	if !selected {
		tab.Attr("tabindex", "-1")
	}
	suppressClick := false
	tab.Onclick(func(dom.Event) {
		if suppressClick {
			suppressClick = false
			return
		}
		if w.active[region] != id {
			w.Select(id)
			w.focusTab(region, id)
			w.notify()
		}
	})
	tab.Onkeydown(func(e dom.Event) {
		if e.AltKey() {
			var destination DockRegion
			switch e.Key() {
			case "ArrowLeft":
				destination = DockLeft
			case "ArrowRight":
				destination = DockRight
			case "ArrowUp":
				destination = DockTop
			case "ArrowDown":
				destination = DockBottom
			case "Home":
				destination = DockCenter
			default:
				return
			}
			e.PreventDefault()
			w.move(id, destination, false)
			w.focusTab(destination, id)
			w.notify()
			return
		}
		ids := w.regionIDs(region)
		for i, key := range ids {
			if key != id {
				continue
			}
			next := i
			switch e.Key() {
			case "ArrowLeft":
				next = (i + len(ids) - 1) % len(ids)
			case "ArrowRight":
				next = (i + 1) % len(ids)
			case "Home":
				next = 0
			case "End":
				next = len(ids) - 1
			default:
				return
			}
			e.PreventDefault()
			if next != i {
				w.Select(ids[next])
				w.focusTab(region, ids[next])
				w.notify()
			}
			return
		}
	})
	// Pointer capture keeps docking independent of native HTML drag/drop,
	// which is inconsistent for buttons and touch input.
	var pressed bool
	var pointer int
	var startX, startY float64
	tab.Onpointerdown(func(e dom.Event) {
		if e.Button() != MouseLeft || pressed {
			return
		}
		pressed = true
		suppressClick = false
		pointer = e.JSValue().Get("pointerId").Int()
		startX, startY = e.ClientX(), e.ClientY()
		_, _ = jsOperation(func() js.Value { return tab.JSValue().Call("setPointerCapture", pointer) })
	})
	updateDrag := func(e dom.Event) {
		if w.dragID == "" && math.Hypot(e.ClientX()-startX, e.ClientY()-startY) >= 6 {
			w.dragID = id
			suppressClick = true
			setHidden(w.overlay, false)
		}
		if w.dragID == id {
			w.highlightDrop(w.dropRegion(e.ClientX(), e.ClientY()))
		}
	}
	tab.Onpointermove(func(e dom.Event) {
		if pressed && e.JSValue().Get("pointerId").Int() == pointer {
			updateDrag(e)
			if w.dragID == id {
				e.PreventDefault()
			}
		}
	})
	tab.Onpointerup(func(e dom.Event) {
		if !pressed || e.JSValue().Get("pointerId").Int() != pointer {
			return
		}
		pressed = false
		updateDrag(e)
		if w.dragID != id {
			return
		}
		e.PreventDefault()
		e.StopPropagation()
		destination := w.dropRegion(e.ClientX(), e.ClientY())
		w.endDrag()
		if validDockRegion(destination) {
			w.move(id, destination, false)
			w.focusTab(destination, id)
			w.notify()
		}
	})
	cancel := func(e dom.Event) {
		if e.JSValue().Get("pointerId").Int() == pointer && pressed {
			pressed = false
			if w.dragID == id {
				w.endDrag()
			}
		}
	}
	tab.On("pointercancel", cancel)
	tab.On("lostpointercapture", cancel)
	wrapper := div("lu-dock-tab-item").Children(tab)
	wrapper.ToggleClass("lu-dock-selected", selected)
	if entry.panel.closable {
		close := dom.Button().Type("button").Class("lu-dock-close").Attr("aria-label", "Close "+entry.panel.title).Children(makeIcon(IconClose))
		close.Onclick(func(dom.Event) { w.close(id, true) })
		wrapper.Children(close)
	}
	return wrapper
}

func (w *DockLayoutWidget) focusTab(region DockRegion, id string) {
	for _, tab := range w.groups[region].tabs.QueryAll("[data-dock-id]") {
		if key, _ := tab.GetAttr("data-dock-id"); key == id {
			tab.Focus()
			return
		}
	}
}
func (w *DockLayoutWidget) endDrag() {
	w.dragID = ""
	setHidden(w.overlay, true)
	for _, target := range w.overlay.QueryAll(".lu-dock-drop") {
		target.RemoveClass("lu-dock-over")
	}
}
func (w *DockLayoutWidget) dropRegion(x, y float64) DockRegion {
	inside := func(node dom.Element) bool {
		rect := node.JSValue().Call("getBoundingClientRect")
		return rect.Get("width").Float() > 0 && rect.Get("height").Float() > 0 &&
			x >= rect.Get("left").Float() && x <= rect.Get("right").Float() &&
			y >= rect.Get("top").Float() && y <= rect.Get("bottom").Float()
	}
	// The five overlay targets take precedence over existing panel regions.
	for _, target := range w.overlay.QueryAll("[data-dock-target]") {
		if inside(target) {
			region, _ := target.GetAttr("data-dock-target")
			return DockRegion(region)
		}
	}
	for _, region := range dockRegions {
		if inside(w.groups[region].root) {
			return region
		}
	}
	return ""
}

func (w *DockLayoutWidget) highlightDrop(region DockRegion) {
	for _, target := range w.overlay.QueryAll("[data-dock-target]") {
		key, _ := target.GetAttr("data-dock-target")
		target.ToggleClass("lu-dock-over", DockRegion(key) == region)
	}
}

func (w *DockLayoutWidget) resizeHandle(region DockRegion) dom.Element {
	h := div("lu-dock-handle").Attr("role", "separator").Attr("tabindex", "0").
		Attr("aria-label", "Resize "+string(region)+" dock").Attr("aria-valuemin", "80").Attr("aria-valuemax", "16384")
	horizontal := region == DockLeft || region == DockRight
	if horizontal {
		h.Attr("aria-orientation", "vertical").Class("lu-dock-handle-x")
	} else {
		h.Attr("aria-orientation", "horizontal").Class("lu-dock-handle-y")
	}
	direction := float64(1)
	if region == DockRight || region == DockBottom {
		direction = -1
	}
	var pointer int
	var dragging bool
	var start, size float64
	coord := func(e dom.Event) float64 {
		if horizontal {
			return e.ClientX()
		}
		return e.ClientY()
	}
	measured := func() float64 {
		rect := actualSize(w.groups[region].root.JSValue())
		if horizontal && rect.Width > 0 {
			return rect.Width
		}
		if !horizontal && rect.Height > 0 {
			return rect.Height
		}
		return w.RegionSize(region)
	}
	apply := func(value float64) {
		area := w.ActualSize()
		limit := area.Height * .45
		if horizontal {
			limit = area.Width * .45
		}
		if limit > 0 {
			value = min(value, max(80, limit))
		}
		old := w.RegionSize(region)
		w.SetRegionSize(region, value)
		if old != w.RegionSize(region) {
			w.notify()
		}
	}
	h.Onpointerdown(func(e dom.Event) {
		if e.Button() != MouseLeft {
			return
		}
		e.PreventDefault()
		dragging = true
		pointer = e.JSValue().Get("pointerId").Int()
		start, size = coord(e), measured()
		h.Class("lu-dock-resizing")
		_, _ = jsOperation(func() js.Value { return h.JSValue().Call("setPointerCapture", pointer) })
	})
	h.Onpointermove(func(e dom.Event) {
		if dragging && pointer == e.JSValue().Get("pointerId").Int() {
			apply(size + (coord(e)-start)*direction)
		}
	})
	end := func(e dom.Event) {
		if pointer == e.JSValue().Get("pointerId").Int() {
			dragging = false
			h.RemoveClass("lu-dock-resizing")
		}
	}
	for _, name := range []string{"pointerup", "pointercancel", "lostpointercapture"} {
		h.On(name, end)
	}
	h.Onkeydown(func(e dom.Event) {
		delta := float64(0)
		switch e.Key() {
		case "ArrowRight":
			if horizontal {
				delta = 8
			}
		case "ArrowLeft":
			if horizontal {
				delta = -8
			}
		case "ArrowDown":
			if !horizontal {
				delta = 8
			}
		case "ArrowUp":
			if !horizontal {
				delta = -8
			}
		}
		if delta != 0 {
			e.PreventDefault()
			apply(measured() + delta*direction)
		}
	})
	return h
}
