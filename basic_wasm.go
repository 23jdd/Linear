//go:build js && wasm

package ui

import (
	"github.com/23jdd/dom"
	"strconv"
	"strings"
)

type TextWidget struct{ *Widget[*TextWidget] }

func textWidget(node dom.Element, value string) *TextWidget {
	w := &TextWidget{}
	w.Widget = widget(node.Text(value), w)
	return w
}
func Text(value string) *TextWidget { return textWidget(span("lu-text"), value) }
func Label(value string) *TextWidget {
	return textWidget(dom.Label().Class("lu-label", "lu-label-widget"), value)
}
func Heading(value string) *TextWidget                 { return textWidget(dom.H2(), value) }
func (w *TextWidget) SetText(value string) *TextWidget { w.node.Text(value); return w }
func (w *TextWidget) Text() string                     { return w.node.GetText() }
func (w *TextWidget) Muted() *TextWidget               { w.node.Class("lu-muted"); return w }
func (w *TextWidget) For(id string) *TextWidget        { w.node.Attr("for", id); return w }

type ButtonWidget struct {
	*Widget[*ButtonWidget]
	label, icon, spinner dom.Element
	variant              Variant
	size                 Size
	enabled, loading     bool
	command              *ActionCommand
}

func Button(text string) *ButtonWidget {
	root := dom.Button().Type("button").Class("lu-button", "lu-primary", "lu-md")
	l := span().Text(text)
	i := span()
	s := span("lu-spinner").Attr("aria-hidden", "true")
	setHidden(s, true)
	setHidden(i, true)
	root.Children(s, i, l)
	w := &ButtonWidget{label: l, icon: i, spinner: s, variant: Primary, size: Medium, enabled: true}
	w.Widget = widget(root, w)
	return w
}
func IconButton(name IconValue, label string) *ButtonWidget {
	w := Button("").Variant(Ghost).Icon(name)
	w.node.Class("lu-icon-button").Attr("aria-label", label).Attr("title", label)
	setHidden(w.label, true)
	return w
}
func (w *ButtonWidget) SetText(text string) *ButtonWidget { w.label.Text(text); return w }
func (w *ButtonWidget) Text() string                      { return w.label.GetText() }
func (w *ButtonWidget) Variant(v Variant) *ButtonWidget {
	replaceClass(w.node, variantClass(w.variant), variantClass(v))
	w.variant = v
	return w
}
func (w *ButtonWidget) Size(v Size) *ButtonWidget {
	replaceClass(w.node, sizeClass(w.size), sizeClass(v))
	w.size = v
	return w
}
func (w *ButtonWidget) Icon(v IconValue) *ButtonWidget {
	clearComponentChildren(w.icon)
	if v != "" {
		w.icon.Children(makeIcon(v))
		setHidden(w.icon, false)
	} else {
		setHidden(w.icon, true)
	}
	return w
}

// IconSource sets the button icon from a browser-accessible image URL.
// An empty source removes the icon.
func (w *ButtonWidget) IconSource(source string) *ButtonWidget {
	return w.Icon(IconSource(source))
}

// IconBytes sets the button icon from image bytes. Empty data removes it.
func (w *ButtonWidget) IconBytes(format ImageFormat, data []byte) *ButtonWidget {
	return w.Icon(IconBytes(format, data))
}

func (w *ButtonWidget) SetEnabled(v bool) *ButtonWidget {
	w.enabled = v
	w.syncEnabled()
	return w
}
func (w *ButtonWidget) syncEnabled() {
	w.node.Disabled(!w.enabled || w.loading || (w.command != nil && !w.command.Enabled()))
}
func (w *ButtonWidget) SetLoading(v bool) *ButtonWidget {
	w.loading = v
	setHidden(w.spinner, !v)
	w.syncEnabled()
	w.node.Attr("aria-busy", boolstr(v))
	return w
}
func (w *ButtonWidget) Submit() *ButtonWidget { w.node.Type("submit"); return w }
func (w *ButtonWidget) Click() *ButtonWidget  { w.node.Click(); return w }

type IconWidget struct{ *Widget[*IconWidget] }

// Icon renders a built-in or custom image icon as a stand-alone widget.
func Icon(name IconValue) *IconWidget {
	w := &IconWidget{}
	w.Widget = widget(makeIcon(name), w)
	return w
}

// Custom icons use a private tag in the existing string-backed value, so the
// same immutable value can be copied into any item and rendered independently.
// No global registry or Component ownership is needed.
const iconSourcePrefix = "\x00linear-image:"

// IconSource creates a reusable icon value from a URL (including data URLs).
// An empty source returns an empty icon value.
func IconSource(source string) IconValue {
	if source == "" {
		return ""
	}
	return IconValue(iconSourcePrefix + source)
}

// IconBytes creates a reusable icon value from embedded SVG, PNG or other
// supported image bytes. The input is encoded immediately and can be reused.
func IconBytes(format ImageFormat, data []byte) IconValue {
	if len(data) == 0 {
		return ""
	}
	return IconSource(imageDataURL(format, data))
}

func makeIcon(name IconValue) dom.Element {
	if source, ok := strings.CutPrefix(string(name), iconSourcePrefix); ok {
		return dom.Image().Class("lu-icon").Attr("width", "16").Attr("height", "16").
			Attr("alt", "").Attr("aria-hidden", "true").ObjectContain().Src(source)
	}
	s := dom.Svg().Class("lu-icon").Attr("width", "16").Attr("height", "16").Attr("viewBox", "0 0 24 24").Attr("fill", "none").Attr("stroke", "currentColor").Attr("stroke-width", "1.7").Attr("stroke-linecap", "round").Attr("stroke-linejoin", "round").Attr("aria-hidden", "true")
	path := func(d string) { s.Children(dom.Path().Attr("d", d)) }
	circle := func(x, y, r int) {
		s.Children(dom.CreateNS("http://www.w3.org/2000/svg", "circle").Attr("cx", str(x)).Attr("cy", str(y)).Attr("r", str(r)))
	}
	switch name {
	case IconPlus:
		path("M12 5v14M5 12h14")
	case IconCheck:
		path("m5 12 4 4L19 6")
	case IconClose:
		path("m6 6 12 12M18 6 6 18")
	case IconChevronDown:
		path("m6 9 6 6 6-6")
	case IconChevronRight:
		path("m9 6 6 6-6 6")
	case IconChevronLeft:
		path("m15 6-6 6 6 6")
	case IconSearch:
		circle(11, 11, 6)
		path("m16 16 4 4")
	case IconSettings:
		circle(12, 12, 3)
		path("M12 2v3m0 14v3M2 12h3m14 0h3M5 5l2 2m10 10 2 2M19 5l-2 2M7 17l-2 2")
	case IconGrid:
		path("M4 4h7v7H4zM13 4h7v7h-7zM4 13h7v7H4zM13 13h7v7h-7z")
	case IconMoon:
		path("M20 15a8 8 0 0 1-11-11 8.5 8.5 0 1 0 11 11Z")
	case IconSun:
		circle(12, 12, 4)
		path("M12 2v2m0 16v2M2 12h2m16 0h2M5 5l1.5 1.5m11 11L19 19M19 5l-1.5 1.5m-11 11L5 19")
	case IconBox:
		path("m12 3 8 4.5v9L12 21l-8-4.5v-9L12 3Zm-8 4.5 8 4.5 8-4.5M12 12v9")
	case IconEdit:
		path("m4 16 11-11 4 4L8 20H4v-4Zm9-9 4 4")
	case IconTrash:
		path("M4 7h16M9 7V4h6v3M6 7l1 13h10l1-13M10 11v5m4-5v5")
	case IconArrowRight:
		path("M4 12h15m-6-6 6 6-6 6")
	case IconInfo:
		circle(12, 12, 9)
		path("M12 11v5m0-8h.01")
	case IconWarning:
		path("m12 3 10 18H2L12 3Zm0 6v5m0 3h.01")
	case IconMore:
		circle(5, 12, 1)
		circle(12, 12, 1)
		circle(19, 12, 1)
	default:
		circle(12, 12, 8)
	}
	return s
}

type BadgeWidget struct {
	*Widget[*BadgeWidget]
	text, dot dom.Element
	tone      Tone
}

func Badge(value string) *BadgeWidget {
	r := span("lu-badge", "lu-tone-neutral")
	d := span("lu-dot")
	setHidden(d, true)
	t := span().Text(value)
	r.Children(d, t)
	w := &BadgeWidget{text: t, dot: d, tone: Neutral}
	w.Widget = widget(r, w)
	return w
}
func (w *BadgeWidget) SetText(s string) *BadgeWidget { w.text.Text(s); return w }
func (w *BadgeWidget) Tone(t Tone) *BadgeWidget {
	replaceClass(w.node, toneClass(w.tone), toneClass(t))
	w.tone = t
	return w
}
func (w *BadgeWidget) Dot(v bool) *BadgeWidget { setHidden(w.dot, !v); return w }

type AvatarWidget struct {
	*Widget[*AvatarWidget]
	name string
	size Size
	tone Tone
}

func Avatar(name string) *AvatarWidget {
	w := &AvatarWidget{size: Medium, tone: Neutral}
	w.Widget = widget(span("lu-avatar", "lu-md", "lu-tone-neutral").Attr("role", "img"), w)
	return w.SetName(name)
}
func (w *AvatarWidget) SetName(s string) *AvatarWidget {
	w.name = s
	w.node.Attr("aria-label", s)
	var initials []rune
	for _, word := range strings.Fields(s) {
		for _, r := range word {
			initials = append(initials, r)
			break
		}
		if len(initials) == 2 {
			break
		}
	}
	if len(initials) == 0 {
		initials = []rune{'?'}
	}
	w.node.Text(strings.ToUpper(string(initials)))
	return w
}
func (w *AvatarWidget) SetImage(url string) *AvatarWidget {
	if url == "" {
		return w.SetName(w.name)
	}
	clearComponentChildren(w.node).Children(dom.Image().Src(url).Attr("alt", ""))
	return w
}
func (w *AvatarWidget) Size(v Size) *AvatarWidget {
	replaceClass(w.node, sizeClass(w.size), sizeClass(v))
	w.size = v
	return w
}
func (w *AvatarWidget) Tone(t Tone) *AvatarWidget {
	replaceClass(w.node, toneClass(w.tone), toneClass(t))
	w.tone = t
	return w
}

type PlainWidget struct{ *Widget[*PlainWidget] }

func plain(el dom.Element) *PlainWidget { w := &PlainWidget{}; w.Widget = widget(el, w); return w }
func Separator() *PlainWidget           { return plain(dom.Hr().Class("lu-separator")) }
func Skeleton() *PlainWidget            { return plain(span("lu-skeleton").Attr("aria-hidden", "true")) }
func Kbd(value string) *PlainWidget     { return plain(dom.Create("kbd").Class("lu-kbd").Text(value)) }
func Tooltip(text string, content Component) *PlainWidget {
	return plain(span("lu-tooltip").Attr("data-tooltip", text).Children(content.element()))
}
func ThemeToggle() *ButtonWidget {
	return Button("Theme").Variant(Secondary).Icon(IconSun).OnClick(ToggleTheme)
}

type ProgressWidget struct {
	*Widget[*ProgressWidget]
	label, value, bar dom.Element
	tone              Tone
}

func Progress(value int) *ProgressWidget {
	r := div("lu-progress-group", "lu-tone-accent")
	l := span()
	v := span()
	bar := dom.Create("progress").Class("lu-progress").Attr("max", "100")
	r.Children(div("lu-progress-label").Children(l, v), bar)
	w := &ProgressWidget{label: l, value: v, bar: bar, tone: Accent}
	w.Widget = widget(r, w)
	return w.SetValue(value)
}
func (w *ProgressWidget) SetValue(v int) *ProgressWidget {
	v = clamp(v, 0, 100)
	w.bar.Attr("value", str(v))
	w.value.Text(str(v) + "%")
	return w
}
func (w *ProgressWidget) Value() int {
	s, _ := w.bar.GetAttr("value")
	v, _ := strconv.Atoi(s)
	return v
}
func (w *ProgressWidget) Label(s string) *ProgressWidget {
	w.label.Text(s)
	w.bar.Attr("aria-label", s)
	return w
}
func (w *ProgressWidget) Tone(t Tone) *ProgressWidget {
	replaceClass(w.node, toneClass(w.tone), toneClass(t))
	w.tone = t
	return w
}

type AlertWidget struct {
	*Widget[*AlertWidget]
	title, message, icon dom.Element
	tone                 Tone
}

func Alert(title, message string) *AlertWidget {
	r := div("lu-alert", "lu-tone-neutral").Attr("role", "status")
	i := span().Children(makeIcon(IconInfo))
	t := dom.Strong().Text(title)
	m := div().Text(message)
	r.Children(i, div().Children(t, m))
	w := &AlertWidget{title: t, message: m, icon: i, tone: Neutral}
	w.Widget = widget(r, w)
	return w
}
func (w *AlertWidget) SetTitle(t string) *AlertWidget { w.title.Text(t); return w }
func (w *AlertWidget) SetText(t string) *AlertWidget  { w.message.Text(t); return w }
func (w *AlertWidget) Tone(t Tone) *AlertWidget {
	replaceClass(w.node, toneClass(w.tone), toneClass(t))
	w.tone = t
	name := IconInfo
	if t == Success {
		name = IconCheck
	} else if t == Warning || t == Error {
		name = IconWarning
	}
	replaceComponentChildren(w.icon, makeIcon(name))
	return w
}

type EmptyWidget struct {
	*Widget[*EmptyWidget]
	title, description, actions, icon dom.Element
}

func EmptyState(title, description string) *EmptyWidget {
	r := div("lu-empty")
	i := span("lu-empty-icon").Children(makeIcon(IconBox))
	t := dom.Strong().Text(title)
	d := dom.P().Text(description)
	a := div()
	r.Children(i, t, d, a)
	w := &EmptyWidget{title: t, description: d, actions: a, icon: i}
	w.Widget = widget(r, w)
	return w
}
func (w *EmptyWidget) SetTitle(v string) *EmptyWidget       { w.title.Text(v); return w }
func (w *EmptyWidget) SetDescription(v string) *EmptyWidget { w.description.Text(v); return w }
func (w *EmptyWidget) Icon(v IconValue) *EmptyWidget {
	replaceComponentChildren(w.icon, makeIcon(v))
	return w
}
func (w *EmptyWidget) Actions(c ...Component) *EmptyWidget {
	replaceComponentChildren(w.actions, children(c)...)
	return w
}
