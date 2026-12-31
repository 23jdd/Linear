//go:build js && wasm

package ui

import (
	"github.com/23jdd/dom"
	"net/url"
	"syscall/js"
)

// Location is a read-only snapshot of the application's browser location.
type Location struct {
	Href, Path, Search, Hash string
	Query                    url.Values
}
type RouteContext struct {
	Location
	Params map[string]string
}
type Route struct {
	Path string
	View func(RouteContext) Component
}
type RouterWidget struct {
	*Widget[*RouterWidget]
	stop   dom.CancelFunc
	routes []Route
}

var activeEditRouter *RouterWidget

func CurrentLocation() Location {
	l := dom.UseLocation().Get()
	return Location{Href: l.Href, Path: l.Pathname, Search: l.Search, Hash: l.Hash, Query: l.Query()}
}

// Navigate pushes a same-origin location into browser history without reload.
func Navigate(path string) error { return dom.Navigate(path) }
func ReplaceLocation(path string) error {
	return dom.Navigate(path, dom.NavigateOptions{Replace: true})
}
func Back()    { js.Global().Get("history").Call("back") }
func Forward() { js.Global().Get("history").Call("forward") }

// Router creates the application's single routed content outlet. Routes are
// matched in declaration order; exact paths should precede named and wildcard routes.
// dom owns the history subscription and releases it when the outlet is removed.
func Router(routes ...Route) *RouterWidget {
	w := &RouterWidget{}
	w.Widget = widget(div("lu-route-outlet"), w)
	return w.SetRoutes(routes...)
}
func (w *RouterWidget) SetRoutes(routes ...Route) *RouterWidget {
	if activeEditRouter != nil {
		stopEditTree(activeEditRouter.node, false)
	}
	activeEditRouter = w
	w.routes = append([]Route(nil), routes...)
	native := make([]dom.Route, 0, len(routes)+1)
	for _, r := range w.routes {
		if r.View == nil {
			panic("ui: route view cannot be nil")
		}
		native = append(native, dom.Route{Path: r.Path, View: func() dom.Element {
			loc := CurrentLocation()
			params, _ := dom.MatchRoute(r.Path, loc.Path)
			child := r.View(RouteContext{Location: loc, Params: params})
			if child == nil {
				stopEditTree(w.node, false)
				return div()
			}
			view := child.element()
			stopEditTree(w.node, false, view)
			return view
		}})
	}
	native = append(native, dom.Route{Path: "/*linearNotFound", View: func() dom.Element {
		stopEditTree(w.node, false)
		return EmptyState("Page not found", "The requested page does not exist.").element()
	}})
	w.stop = dom.MountRoutes(w.node, native...)
	return w
}
func (w *RouterWidget) Navigate(path string) error { return Navigate(path) }
func (w *RouterWidget) Replace(path string) error  { return ReplaceLocation(path) }
func (w *RouterWidget) Location() Location         { return CurrentLocation() }
func (w *RouterWidget) Close() {
	if w.stop != nil {
		stopEditTree(w.node, false)
		if activeEditRouter == w {
			activeEditRouter = nil
		}
		w.stop()
		w.stop = nil
	}
}
