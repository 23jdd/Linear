//go:build js && wasm

package ui

import (
	"embed"
	"fmt"
	"strconv"
	"strings"
	"syscall/js"

	"github.com/23jdd/dom"
)

// All DOM implementation details remain private to Linear. Applications compose
// their own controls with constructors returning Component.
type Component interface{ element() dom.Element }

// The value types retain the underlying dom library's compile-time checks.
// Applications only import Linear and use Px, Rem, Vh, Vw, Percent, Auto, RGB, RGBA.
type Dimension = dom.Dimension
type Length = dom.Length
type DefiniteLength = dom.DefiniteLength
type Color = dom.Color
type Percentage = dom.Percentage

func Px(v float64) Length  { return dom.Px(v) }
func Rem(v float64) Length { return dom.Rem(v) }

// Vh returns a length in hundredths of the viewport height.
func Vh(v float64) Length { return dom.Vh(v) }

// Vw returns a length in hundredths of the viewport width.
func Vw(v float64) Length          { return dom.Vw(v) }
func Percent(v float64) Percentage { return dom.Percent(v) }
func Auto() Dimension              { return dom.Auto() }
func RGB(v uint32) Color           { return dom.RGB(v) }
func RGBA(v uint32) Color          { return dom.RGBA(v) }

type KeyEvent struct {
	Key, Code              string
	Ctrl, Shift, Alt, Meta bool
	Repeat, Composing      bool
	event                  dom.Event
}
type MouseEvent struct {
	X, Y                   float64
	Button                 int
	LocalX, LocalY         float64
	Buttons                int
	Ctrl, Shift, Alt, Meta bool
	event                  dom.Event
}

func keyEvent(e dom.Event) KeyEvent {
	return KeyEvent{Key: e.Key(), Code: e.Code(), Ctrl: e.CtrlKey(), Shift: e.ShiftKey(), Alt: e.AltKey(), Meta: e.MetaKey(), Repeat: e.JSValue().Get("repeat").Truthy(), Composing: e.JSValue().Get("isComposing").Truthy(), event: e}
}

// Widget provides common methods while preserving each concrete receiver's type.
// There is deliberately no public DOM getter, raw HTML or unsafe CSS property.
type Widget[T any] struct {
	node     dom.Element
	self     T
	handlers map[string]dom.CancelFunc
}

func widget[T any](node dom.Element, self T) *Widget[T] {
	return &Widget[T]{node: node, self: self, handlers: make(map[string]dom.CancelFunc)}
}
func (w *Widget[T]) element() dom.Element             { return w.node }
func (w *Widget[T]) ID(value string) T                { w.node.Id(value); return w.self }
func (w *Widget[T]) SetVisible(value bool) T          { w.node.Prop("hidden", !value); return w.self }
func (w *Widget[T]) IsVisible() bool                  { return !w.node.GetProp("hidden").Bool() }
func (w *Widget[T]) Width(value Dimension) T          { w.node.W(value); return w.self }
func (w *Widget[T]) Height(value Dimension) T         { w.node.H(value); return w.self }
func (w *Widget[T]) WidthPx(value float64) T          { return w.Width(Px(value)) }
func (w *Widget[T]) HeightPx(value float64) T         { return w.Height(Px(value)) }
func (w *Widget[T]) MinWidth(value DefiniteLength) T  { w.node.MinW(value); return w.self }
func (w *Widget[T]) MaxWidth(value DefiniteLength) T  { w.node.MaxW(value); return w.self }
func (w *Widget[T]) MinHeight(value DefiniteLength) T { w.node.MinH(value); return w.self }
func (w *Widget[T]) MaxHeight(value DefiniteLength) T { w.node.MaxH(value); return w.self }
func (w *Widget[T]) FillWidth() T                     { return w.Width(Percent(100)) }
func (w *Widget[T]) FillHeight() T                    { return w.Height(Percent(100)) }
func (w *Widget[T]) Padding(px float64) T             { w.node.P(Px(px)); return w.self }
func (w *Widget[T]) Margin(px float64) T              { w.node.M(Px(px)); return w.self }
func (w *Widget[T]) Grow(value float64) T             { w.node.FlexGrow(value); return w.self }
func (w *Widget[T]) Shrink(value float64) T           { w.node.FlexShrink(value); return w.self }
func (w *Widget[T]) Basis(value Dimension) T          { w.node.Basis(value); return w.self }
func (w *Widget[T]) Background(value Color) T         { w.node.Bg(value); return w.self }
func (w *Widget[T]) Color(value Color) T              { w.node.TextColor(value); return w.self }
func (w *Widget[T]) FontSize(px float64) T            { w.node.TextSize(Px(px)); return w.self }
func (w *Widget[T]) Bold() T                          { w.node.FontBold(); return w.self }
func (w *Widget[T]) Radius(px float64) T              { w.node.Rounded(Px(px)); return w.self }
func (w *Widget[T]) PaddingLeft(px float64) T {
	w.node.Pl(Px(px))
	return w.self
}
func (w *Widget[T]) PaddingRight(px float64) T {
	w.node.Pr(Px(px))
	return w.self
}
func (w *Widget[T]) PaddingBottom(px float64) T {
	w.node.Pb(Px(px))
	return w.self
}
func (w *Widget[T]) PaddingTop(px float64) T {
	w.node.Pt(Px(px))
	return w.self
}
func (w *Widget[T]) MarginLeft(px float64) T {
	w.node.Ml(Px(px))
	return w.self
}
func (w *Widget[T]) MarginRight(px float64) T {
	w.node.Mr(Px(px))
	return w.self
}
func (w *Widget[T]) MarginBottom(px float64) T {
	w.node.Mb(Px(px))
	return w.self
}
func (w *Widget[T]) MarginTop(px float64) T {
	w.node.Mt(Px(px))
	return w.self
}

// At positions this widget in pixels relative to its nearest positioned ancestor.
// It is removed from normal layout flow.
func (w *Widget[T]) At(x, y float64) T {
	w.node.Absolute().Left(Px(x)).Top(Px(y))
	return w.self
}

// InFlow returns a positioned widget to normal layout.
func (w *Widget[T]) InFlow() T {
	w.node.Relative().Left(Auto()).Top(Auto())
	return w.self
}

func (w *Widget[T]) ZIndex(value int) T {
	w.node.ZIndex(value)
	return w.self
}

func (w *Widget[T]) Opacity(value float64) T {
	w.node.Opacity(min(max(value, 0), 1))
	return w.self
}

func (w *Widget[T]) PointerCursor(enabled bool) T {
	if enabled {
		w.node.CursorPointer()
	} else {
		w.node.CursorDefault()
	}
	return w.self
}
func (w *Widget[T]) AlignSelf(a Alignment) T {
	switch a {
	case AlignStart:
		w.node.SelfStart()
	case AlignCenter:
		w.node.SelfCenter()
	case AlignEnd:
		w.node.SelfEnd()
	default:
		w.node.SelfStretch()
	}
	return w.self
}
func (w *Widget[T]) Focus() T { w.node.Focus(); return w.self }
func (w *Widget[T]) Remove() {
	stopEditTree(w.node, true)
	stopSizeObservation(w.node.JSValue())
	w.node.Remove()
}
func (w *Widget[T]) Detach() T { w.node.Detach(); return w.self }
func (w *Widget[T]) Dispose() {
	stopEditTree(w.node, true)
	stopSizeObservation(w.node.JSValue())
	w.node.Dispose()
}
func (w *Widget[T]) on(key string, target dom.Element, event string, handler func(dom.Event)) {
	if cancel := w.handlers[key]; cancel != nil {
		cancel()
		delete(w.handlers, key)
	}
	if handler != nil {
		w.handlers[key] = target.Listen(event, handler)
	}
}
func (w *Widget[T]) OnClick(fn func()) T {
	if fn == nil {
		w.on("click", w.node, "click", nil)
	} else {
		w.on("click", w.node, "click", func(dom.Event) { fn() })
	}
	return w.self
}
func (w *Widget[T]) OnDoubleClick(fn func()) T {
	if fn == nil {
		w.on("dblclick", w.node, "dblclick", nil)
	} else {
		w.on("dblclick", w.node, "dblclick", func(dom.Event) { fn() })
	}
	return w.self
}
func (w *Widget[T]) OnKeyDown(fn func(KeyEvent)) T {
	if fn == nil {
		w.on("keydown", w.node, "keydown", nil)
	} else {
		w.on("keydown", w.node, "keydown", func(e dom.Event) { fn(keyEvent(e)) })
	}
	return w.self
}
func (w *Widget[T]) OnMouseDown(fn func(MouseEvent)) T {
	if fn == nil {
		w.on("mousedown", w.node, "mousedown", nil)
	} else {
		w.on("mousedown", w.node, "mousedown", func(e dom.Event) { fn(mouseEvent(e)) })
	}
	return w.self
}
func (w *Widget[T]) OnMouseUp(fn func(MouseEvent)) T {
	if fn == nil {
		w.on("mouseup", w.node, "mouseup", nil)
	} else {
		w.on("mouseup", w.node, "mouseup", func(e dom.Event) { fn(mouseEvent(e)) })
	}
	return w.self
}
func (w *Widget[T]) OnMouseEnter(fn func()) T {
	if fn == nil {
		w.on("mouseenter", w.node, "mouseenter", nil)
	} else {
		w.on("mouseenter", w.node, "mouseenter", func(dom.Event) { fn() })
	}
	return w.self
}
func (w *Widget[T]) OnMouseLeave(fn func()) T {
	if fn == nil {
		w.on("mouseleave", w.node, "mouseleave", nil)
	} else {
		w.on("mouseleave", w.node, "mouseleave", func(dom.Event) { fn() })
	}
	return w.self
}
func children(items []Component) []dom.Element {
	out := make([]dom.Element, 0, len(items))
	for _, item := range items {
		if item != nil {
			out = append(out, item.element())
		}
	}
	return out
}
func setText(el dom.Element, text string) { el.Text(text) }
func div(class ...string) dom.Element     { return dom.Div().Class(class...) }
func span(class ...string) dom.Element    { return dom.Span().Class(class...) }
func str(n int) string                    { return strconv.Itoa(n) }
func boolstr(v bool) string               { return strconv.FormatBool(v) }
func setFlag(e dom.Element, k string, v bool) {
	if v {
		e.Attr(k, "")
	} else {
		e.RemoveAttr(k)
	}
}
func setHidden(e dom.Element, v bool) { e.Prop("hidden", v) }
func replaceClass(e dom.Element, old, new string) {
	if old != "" {
		e.RemoveClass(old)
	}
	if new != "" {
		e.Class(new)
	}
}
func toneClass(t Tone) string       { return "lu-tone-" + string(fallback(t, Neutral)) }
func sizeClass(s Size) string       { return "lu-" + string(fallback(s, Medium)) }
func variantClass(v Variant) string { return "lu-" + string(fallback(v, Primary)) }

var nextID uint64

func uniqueID(prefix string) string { nextID++; return fmt.Sprintf("linear-%s-%d", prefix, nextID) }

//go:embed assets/ui.css assets/advanced.css assets/chart.css assets/scroll.css assets/desktop.css assets/dock.css assets/themes.css
var themeFiles embed.FS

const runtimeCSS = `
.lu-root [hidden]{display:none!important}
#linear-app{min-height:100vh;box-sizing:border-box}
.lu-text{white-space:pre-wrap;display:inline-block;min-width:0}
.lu-rich-text{white-space:pre-wrap;display:inline-block;min-width:0}
.lu-rich-span{display:inline}
.lu-image:not(.lu-inline-image),.lu-canvas{display:block}
.lu-media{display:block;box-sizing:border-box;min-width:0;max-width:100%}
.lu-video{background:#08090c;object-fit:contain}
.lu-inline-image,.lu-rich-text .lu-image{display:inline-block;vertical-align:middle}
:where(.lu-inline-image){height:1em;width:auto}
.lu-virtual-list{min-width:0;min-height:0;overscroll-behavior:contain}
.lu-box{box-sizing:border-box;min-width:0;min-height:0}
:where(.lu-root button:is(.lu-nav-item,.lu-tree-row,.lu-list-main)){border:0;background:transparent;text-align:left;width:100%;cursor:pointer}
.lu-root button:is(.lu-nav-item,.lu-tree-row,.lu-list-main):hover{background:var(--lu-subtle);color:var(--lu-text)}
.lu-label-widget{display:inline-block}
.lu-wasm-scroll{overflow:auto}
.lu-wasm-menu{position:fixed;z-index:1000}
`

var mountedCancel []dom.CancelFunc

func installTheme() {
	if dom.Id("linear-theme").Exists() {
		return
	}
	var all strings.Builder
	for _, name := range []string{"assets/ui.css", "assets/advanced.css", "assets/chart.css", "assets/scroll.css", "assets/desktop.css", "assets/dock.css", "assets/themes.css"} {
		b, err := themeFiles.ReadFile(name)
		if err != nil {
			panic(err)
		}
		all.Write(b)
		all.WriteByte('\n')
	}
	all.WriteString(runtimeCSS)
	all.WriteString(stateAppearanceCSS())
	dom.Head().Children(dom.StyleTag().Id("linear-theme").Text(all.String()))
}
func SetTheme(value Theme) {
	root := dom.Query("html")
	// An unrecognized persisted preference falls back to System.
	valid := false
	for _, theme := range AvailableThemes() {
		if value == theme {
			valid = true
			break
		}
	}
	if !valid {
		value = System
	}
	if value == System {
		root.RemoveAttr("data-theme")
	} else {
		root.Attr("data-theme", string(value))
	}
	// ThemeSelect uses plain native select controls, not a reactive runtime.
	// Keep mounted selectors consistent when the application calls SetTheme.
	syncThemeSelectors(root, value)
}

func syncThemeSelectors(root dom.Element, value Theme) {
	for _, selectNode := range root.QueryAll("select[data-linear-theme-select]") {
		selectNode.Value(string(value))
	}
}
func CurrentTheme() Theme {
	v, ok := dom.Query("html").GetAttr("data-theme")
	if !ok {
		return System
	}
	return Theme(v)
}
func ToggleTheme() {
	current := CurrentTheme()
	if current == System {
		if js.Global().Call("matchMedia", "(prefers-color-scheme: dark)").Get("matches").Bool() {
			current = Dark
		} else {
			current = Light
		}
	}
	if darkTheme(current) {
		SetTheme(Light)
	} else {
		SetTheme(Dark)
	}
}
func SetTitle(title string) { js.Global().Get("document").Set("title", title) }
func Mount(root Component) {
	installTheme()
	body := dom.Body().Class("lu-root")
	app := dom.Id("linear-app")
	if !app.Exists() {
		app = dom.Main().Id("linear-app")
		body.Children(app)
	}
	replaceComponentChildren(app, children([]Component{root})...)
	syncThemeSelectors(app, CurrentTheme())
	for _, cancel := range mountedCancel {
		cancel()
	}
	mountedCancel = nil
	// Only shared toolkit-level dismissal/hotkey handlers. Widget callbacks are
	// registered directly on their nodes by dom and released with those nodes.
	mountedCancel = append(mountedCancel, body.Listen("click", func(e dom.Event) {
		handleRouteLink(e)
		target := e.Target()
		for _, d := range dom.QueryAll("[data-linear-details][open]") {
			if !d.Contains(target) {
				d.Prop("open", false)
			}
		}
		for _, m := range dom.QueryAll("[data-linear-context-menu]:not([hidden])") {
			if !m.Parent().Contains(target) {
				setHidden(m, true)
			}
		}
	}), body.Listen("keydown", func(e dom.Event) {
		if (e.CtrlKey() || e.MetaKey()) && strings.EqualFold(e.Key(), "k") {
			p := dom.Query("[data-linear-command-shortcut]")
			if p.Exists() {
				e.PreventDefault()
				if !p.GetProp("open").Bool() {
					p.JSValue().Call("showModal")
				}
				q := p.Query("input")
				if q.Exists() {
					q.Focus()
				}
			}
		}
		if e.Key() == "Escape" {
			for _, d := range dom.QueryAll("[data-linear-details][open]") {
				d.Prop("open", false)
			}
			for _, m := range dom.QueryAll("[data-linear-context-menu]:not([hidden])") {
				setHidden(m, true)
			}
		}
	}))
}

// Run mounts the widget and keeps the Go WASM event loop alive.
func Run(root Component) { Mount(root); select {} }
