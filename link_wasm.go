//go:build js && wasm

package ui

import (
	"strings"
	"syscall/js"

	"github.com/23jdd/dom"
)

// LinkWidget is a native, keyboard-accessible anchor, not a simulated button.
type LinkWidget struct{ *Widget[*LinkWidget] }

// Link creates a normal browser link. For SPA navigation use RouteLink.
func Link(text, href string) *LinkWidget {
	w := &LinkWidget{}
	w.Widget = widget(dom.A().Class("lu-link"), w)
	return w.SetHref(href).SetText(text)
}

// RouteLink performs same-origin navigation without reloading the WASM app.
// Modified clicks, external URLs and new-tab links keep native behavior.
func RouteLink(text, href string) *LinkWidget {
	return Link(text, href).Route(true)
}

func linkURL(href string) (target js.Value, valid bool) {
	defer func() {
		if recover() != nil {
			valid = false
		}
	}()
	target = js.Global().Get("URL").New(href, js.Global().Get("document").Get("baseURI"))
	switch target.Get("protocol").String() {
	case "http:", "https:", "mailto:", "tel:", "blob:":
		return target, true
	default:
		return target, false
	}
}

// Open opens a browser URL in a new tab or window, without exposing the
// application through window.opener. Call directly from a user event to
// avoid popup blockers. Executable and unsupported URL schemes are rejected.
func Open(href string) {
	target, valid := linkURL(href)
	if !valid || strings.TrimSpace(href) == "" {
		panic("ui: invalid or unsupported open URL")
	}
	js.Global().Call("open", target.Get("href").String(), "_blank", "noopener,noreferrer")
}

// DownLoad asks the browser to download a URL without loading its contents
// into Go WASM memory. Supports HTTP(S), relative and blob URLs. Cross-origin
// downloads require the server to send a Content-Disposition: attachment
// response; otherwise the resource may open in a new tab.
func DownLoad(href string) {
	target, valid := linkURL(href)
	if !valid || strings.TrimSpace(href) == "" {
		panic("ui: invalid or unsupported download URL")
	}
	protocol := target.Get("protocol").String()
	if protocol != "http:" && protocol != "https:" && protocol != "blob:" {
		panic("ui: unsupported download URL scheme")
	}
	anchor := dom.A().Href(target.Get("href").String()).Attr("download", "").Attr("hidden", "")
	// A cross-origin server may ignore the download hint. Keep the application
	// running by opening that fallback navigation in a separate tab.
	if target.Get("origin").String() != js.Global().Get("location").Get("origin").String() {
		anchor.Attr("target", "_blank").Attr("rel", "noopener noreferrer")
	}
	dom.Body().Children(anchor)
	defer anchor.Remove()
	anchor.Click()
}

// SetHref accepts relative paths, fragments and http(s), mailto, tel or blob
// URLs. Executable and unsupported URL schemes are rejected.
func (w *LinkWidget) SetHref(href string) *LinkWidget {
	if _, valid := linkURL(href); !valid {
		panic("ui: invalid or unsupported link URL")
	}
	w.node.Href(href)
	return w
}

func (w *LinkWidget) Href() string {
	value, _ := w.node.GetAttr("href")
	return value
}
func (w *LinkWidget) SetText(text string) *LinkWidget {
	clearComponentChildren(w.node).Text(text)
	return w
}
func (w *LinkWidget) Text() string { return w.node.GetText() }

// SetChildren replaces the link's label with arbitrary non-interactive content.
// Do not nest another link, button or input within an anchor.
func (w *LinkWidget) SetChildren(items ...Component) *LinkWidget {
	replaceComponentChildren(w.node, children(items)...)
	return w
}
func (w *LinkWidget) NewTab(enabled bool) *LinkWidget {
	if enabled {
		w.node.Attr("target", "_blank").Attr("rel", "noopener noreferrer")
	} else {
		w.node.RemoveAttr("target").RemoveAttr("rel")
	}
	return w
}
func (w *LinkWidget) Route(enabled bool) *LinkWidget {
	setFlag(w.node, "data-linear-route-link", enabled)
	return w
}

// Handle route links at the application root, AFTER user handlers on the
// anchor. This preserves preventDefault, keyboard activation, and modifier keys.
func handleRouteLink(e dom.Event) {
	event := e.JSValue()
	button := event.Get("button")
	if event.Get("defaultPrevented").Truthy() || (button.Type() == js.TypeNumber && button.Int() != MouseLeft) ||
		event.Get("ctrlKey").Truthy() || event.Get("metaKey").Truthy() ||
		event.Get("shiftKey").Truthy() || event.Get("altKey").Truthy() {
		return
	}
	target := e.Target().JSValue()
	if target.Get("closest").Type() != js.TypeFunction {
		return
	}
	anchor := target.Call("closest", "a[data-linear-route-link][href]")
	if anchor.IsNull() || anchor.Call("hasAttribute", "download").Bool() {
		return
	}
	if window := anchor.Get("target").String(); window != "" && !strings.EqualFold(window, "_self") {
		return
	}
	url, valid := linkURL(anchor.Get("href").String())
	if !valid || (url.Get("protocol").String() != "http:" && url.Get("protocol").String() != "https:") ||
		url.Get("origin").String() != js.Global().Get("location").Get("origin").String() {
		return
	}
	if err := Navigate(url.Get("href").String()); err == nil {
		e.PreventDefault()
	}
}
