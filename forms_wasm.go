//go:build js && wasm

package ui

import (
	"fmt"
	"strconv"
	"syscall/js"

	"github.com/23jdd/dom"
)

// Fields own a labelled native control. All values are read from or written
// directly to the control; no state store or automatic binding is involved.
type FieldWidget struct {
	*Widget[*FieldWidget]
	control, label, hint dom.Element
	id                   string
}

func newField(label string, control dom.Element) *FieldWidget {
	id := uniqueID("field")
	control.Id(id)
	r := div("lu-field")
	l := dom.Label().Class("lu-label").Attr("for", id).Text(label)
	h := dom.Small().Class("lu-hint").Id(id + "-hint")
	setHidden(l, label == "")
	setHidden(h, true)
	r.Children(l, control, h)
	w := &FieldWidget{control: control, label: l, hint: h, id: id}
	w.Widget = widget(r, w)
	return w
}
func Input(label string) *FieldWidget {
	return newField(label, dom.Input().Type("text").Class("lu-input"))
}
func Textbox(label string) *FieldWidget { return Input(label) }
func Textarea(label string) *FieldWidget {
	return newField(label, dom.Textarea().Class("lu-input").Attr("rows", "4"))
}
func DatePicker(label string) *FieldWidget {
	return newField(label, dom.Input().Type("date").Class("lu-input"))
}
func NumberInput(label string) *FieldWidget {
	return newField(label, dom.Input().Type("number").Class("lu-input"))
}
func (w *FieldWidget) SetValue(s string) *FieldWidget { w.control.Value(s); return w }
func (w *FieldWidget) Value() string                  { return w.control.GetValue() }
func (w *FieldWidget) SetNumber(v float64) *FieldWidget {
	return w.SetValue(strconv.FormatFloat(v, 'g', -1, 64))
}
func (w *FieldWidget) Number() (float64, error) { return strconv.ParseFloat(w.Value(), 64) }
func (w *FieldWidget) SetLabel(s string) *FieldWidget {
	w.label.Text(s)
	setHidden(w.label, s == "")
	return w
}
func (w *FieldWidget) Name(s string) *FieldWidget { w.control.Attr("name", s); return w }
func (w *FieldWidget) ID(s string) *FieldWidget {
	w.id = s
	w.control.Id(s)
	w.label.Attr("for", s)
	w.hint.Id(s + "-hint")
	if !w.hint.GetProp("hidden").Bool() {
		w.control.Attr("aria-describedby", s+"-hint")
	}
	return w
}
func (w *FieldWidget) Type(t InputType) *FieldWidget     { w.control.Type(string(t)); return w }
func (w *FieldWidget) Placeholder(s string) *FieldWidget { w.control.Placeholder(s); return w }
func (w *FieldWidget) Required(v bool) *FieldWidget      { w.control.Prop("required", v); return w }
func (w *FieldWidget) ReadOnly(v bool) *FieldWidget      { w.control.Prop("readOnly", v); return w }
func (w *FieldWidget) SetEnabled(v bool) *FieldWidget    { w.control.Disabled(!v); return w }
func (w *FieldWidget) Rows(n int) *FieldWidget           { w.control.Attr("rows", str(max(n, 1))); return w }
func (w *FieldWidget) Range(minimum, maximum float64) *FieldWidget {
	w.control.Attr("min", fmt.Sprint(minimum)).Attr("max", fmt.Sprint(maximum))
	return w
}
func (w *FieldWidget) Step(v float64) *FieldWidget {
	if v > 0 {
		w.control.Attr("step", fmt.Sprint(v))
	}
	return w
}
func (w *FieldWidget) DateRange(minimum, maximum string) *FieldWidget {
	w.control.Attr("min", minimum).Attr("max", maximum)
	return w
}
func (w *FieldWidget) Hint(s string) *FieldWidget {
	w.hint.RemoveClass("lu-field-error").Class("lu-hint").Text(s)
	setHidden(w.hint, s == "")
	w.control.RemoveClass("lu-invalid").Attr("aria-invalid", "false")
	if s == "" {
		w.control.RemoveAttr("aria-describedby")
	} else {
		w.control.Attr("aria-describedby", w.id+"-hint")
	}
	return w
}
func (w *FieldWidget) SetError(s string) *FieldWidget {
	if s == "" {
		return w.Hint("")
	}
	w.hint.RemoveClass("lu-hint").Class("lu-field-error").Text(s)
	setHidden(w.hint, false)
	w.control.Class("lu-invalid").Attr("aria-invalid", "true").Attr("aria-describedby", w.id+"-hint")
	return w
}
func (w *FieldWidget) Focus() *FieldWidget { w.control.Focus(); return w }
func (w *FieldWidget) OnInput(fn func(string)) *FieldWidget {
	if fn == nil {
		w.on("input", w.control, "input", nil)
	} else {
		w.on("input", w.control, "input", func(dom.Event) { fn(w.Value()) })
	}
	return w
}
func (w *FieldWidget) OnChange(fn func(string)) *FieldWidget {
	if fn == nil {
		w.on("change", w.control, "change", nil)
	} else {
		w.on("change", w.control, "change", func(dom.Event) { fn(w.Value()) })
	}
	return w
}
func (w *FieldWidget) OnKeyDown(fn func(KeyEvent)) *FieldWidget {
	if fn == nil {
		w.on("keydown", w.control, "keydown", nil)
	} else {
		w.on("keydown", w.control, "keydown", func(e dom.Event) { fn(keyEvent(e)) })
	}
	return w
}

type Option struct {
	Value, Label string
	Disabled     bool
}
type SelectWidget struct {
	*Widget[*SelectWidget]
	control, label, list dom.Element
	combo                bool
	id                   string
}

func Select(label string, options ...Option) *SelectWidget { return selectField(label, false, options) }
func Combobox(label string, options ...Option) *SelectWidget {
	return selectField(label, true, options)
}
func ComboBox(label string, options ...Option) *SelectWidget { return Combobox(label, options...) }
func selectField(label string, combo bool, options []Option) *SelectWidget {
	id := uniqueID("select")
	r := div("lu-field")
	l := dom.Label().Text(label).Class("lu-label").Attr("for", id)
	setHidden(l, label == "")
	c := dom.Select().Class("lu-input", "lu-select").Id(id)
	list := c
	if combo {
		c = dom.Input().Type("text").Class("lu-input").Id(id).Attr("list", id+"-options")
		list = dom.Create("datalist").Id(id + "-options")
		r.Children(l, c, list)
	} else {
		r.Children(l, c)
	}
	w := &SelectWidget{control: c, label: l, list: list, combo: combo, id: id}
	w.Widget = widget(r, w)
	return w.SetOptions(options...)
}
func (w *SelectWidget) SetOptions(options ...Option) *SelectWidget {
	previous := w.Value()
	clearComponentChildren(w.list)
	for _, o := range options {
		if w.combo && o.Disabled {
			continue
		}
		opt := dom.Option().Value(o.Value).Text(o.Label).Disabled(o.Disabled)
		w.list.Children(opt)
	}
	if previous != "" {
		w.SetValue(previous)
	}
	return w
}
func (w *SelectWidget) SetValue(v string) *SelectWidget    { w.control.Value(v); return w }
func (w *SelectWidget) Value() string                      { return w.control.GetValue() }
func (w *SelectWidget) Name(v string) *SelectWidget        { w.control.Attr("name", v); return w }
func (w *SelectWidget) Placeholder(v string) *SelectWidget { w.control.Placeholder(v); return w }
func (w *SelectWidget) SetEnabled(v bool) *SelectWidget    { w.control.Disabled(!v); return w }
func (w *SelectWidget) Required(v bool) *SelectWidget      { w.control.Prop("required", v); return w }
func (w *SelectWidget) OnChange(fn func(string)) *SelectWidget {
	if fn == nil {
		w.on("change", w.control, "change", nil)
	} else {
		w.on("change", w.control, "change", func(dom.Event) { fn(w.Value()) })
	}
	return w
}
func (w *SelectWidget) OnInput(fn func(string)) *SelectWidget {
	if fn == nil {
		w.on("input", w.control, "input", nil)
	} else {
		w.on("input", w.control, "input", func(dom.Event) { fn(w.Value()) })
	}
	return w
}

type ChoiceWidget struct {
	*Widget[*ChoiceWidget]
	control, text, description dom.Element
}

func Checkbox(label string) *ChoiceWidget { return choice(label, "checkbox", "lu-checkbox") }
func CheckBox(label string) *ChoiceWidget { return Checkbox(label) }
func Radio(label string) *ChoiceWidget    { return choice(label, "radio", "lu-radio") }
func Switch(label string) *ChoiceWidget {
	w := choice(label, "checkbox", "lu-switch")
	w.node.Class("lu-switch-row")
	w.control.Attr("role", "switch")
	return w
}
func choice(label, kind, class string) *ChoiceWidget {
	root := dom.Label().Class("lu-choice")
	c := dom.Input().Type(kind).Class(class)
	t := span().Text(label)
	d := dom.Small()
	setHidden(d, true)
	root.Children(c, span().Children(t, d))
	w := &ChoiceWidget{control: c, text: t, description: d}
	w.Widget = widget(root, w)
	return w
}
func (w *ChoiceWidget) SetText(s string) *ChoiceWidget { w.text.Text(s); return w }
func (w *ChoiceWidget) Description(s string) *ChoiceWidget {
	w.description.Text(s)
	setHidden(w.description, s == "")
	return w
}
func (w *ChoiceWidget) Name(s string) *ChoiceWidget     { w.control.Attr("name", s); return w }
func (w *ChoiceWidget) SetValue(s string) *ChoiceWidget { w.control.Value(s); return w }
func (w *ChoiceWidget) Value() string                   { return w.control.GetValue() }
func (w *ChoiceWidget) SetChecked(v bool) *ChoiceWidget { w.control.Checked(v); return w }
func (w *ChoiceWidget) IsChecked() bool                 { return w.control.IsChecked() }
func (w *ChoiceWidget) SetEnabled(v bool) *ChoiceWidget { w.control.Disabled(!v); return w }
func (w *ChoiceWidget) Required(v bool) *ChoiceWidget   { w.control.Prop("required", v); return w }
func (w *ChoiceWidget) OnChange(fn func(bool)) *ChoiceWidget {
	if fn == nil {
		w.on("change", w.control, "change", nil)
	} else {
		w.on("change", w.control, "change", func(dom.Event) { fn(w.IsChecked()) })
	}
	return w
}

type RadioGroupWidget struct {
	*Widget[*RadioGroupWidget]
	legend, body dom.Element
	name         string
	choices      []*ChoiceWidget
	changed      func(string)
}

func RadioGroup(label string, options ...Option) *RadioGroupWidget {
	root := dom.Create("fieldset").Class("lu-radio-group")
	legend := dom.Create("legend").Class("lu-label").Text(label)
	body := div().FlexCol().Gap(Px(8))
	root.Children(legend, body)
	w := &RadioGroupWidget{legend: legend, body: body, name: uniqueID("radio")}
	w.Widget = widget(root, w)
	return w.SetOptions(options...)
}
func (w *RadioGroupWidget) SetOptions(options ...Option) *RadioGroupWidget {
	previous := w.Value()
	clearComponentChildren(w.body)
	w.choices = nil
	for _, o := range options {
		c := Radio(o.Label).Name(w.name).SetValue(o.Value).SetEnabled(!o.Disabled)
		c.OnChange(func(checked bool) {
			if checked && w.changed != nil {
				w.changed(c.Value())
			}
		})
		w.choices = append(w.choices, c)
		w.body.Children(c.element())
	}
	if previous != "" {
		w.SetValue(previous)
	}
	return w
}
func (w *RadioGroupWidget) Name(s string) *RadioGroupWidget {
	w.name = s
	for _, c := range w.choices {
		c.Name(s)
	}
	return w
}
func (w *RadioGroupWidget) SetValue(s string) *RadioGroupWidget {
	for _, c := range w.choices {
		c.SetChecked(c.Value() == s)
	}
	return w
}
func (w *RadioGroupWidget) Value() string {
	for _, c := range w.choices {
		if c.IsChecked() {
			return c.Value()
		}
	}
	return ""
}
func (w *RadioGroupWidget) OnChange(fn func(string)) *RadioGroupWidget { w.changed = fn; return w }

type SliderWidget struct {
	*Widget[*SliderWidget]
	control, output, label dom.Element
	minimum, maximum       float64
}

func Slider(label string) *SliderWidget {
	root := div("lu-field")
	id := uniqueID("slider")
	l := dom.Label().Class("lu-label").Attr("for", id).Text(label)
	o := dom.Create("output").Class("lu-slider-value").Attr("for", id)
	c := dom.Input().Id(id).Type("range").Class("lu-slider").Attr("min", "0").Attr("max", "100").Attr("step", "1").Value("50")
	root.Children(div("lu-slider-heading").Children(l, o), c)
	w := &SliderWidget{control: c, output: o, label: l, maximum: 100}
	w.Widget = widget(root, w)
	c.Oninput(func(dom.Event) { w.sync() })
	return w.SetValue(50)
}
func (w *SliderWidget) sync() { w.output.Text(w.control.GetValue()) }

// Color sets the slider label and displayed value color, independently of the
// native range control's accent color.
func (w *SliderWidget) Color(value Color) *SliderWidget {
	w.Widget.Color(value)
	w.node.UnsafeCSS("--lu-slider-text", value.String())
	return w
}

// ClearColor restores the theme's label and value colors.
func (w *SliderWidget) ClearColor() *SliderWidget {
	w.node.RemoveCSS("color").RemoveCSS("--lu-slider-text")
	return w
}

// AccentColor sets the native slider's accent color without changing text.
// The browser determines the exact rendering of its track and thumb.
func (w *SliderWidget) AccentColor(value Color) *SliderWidget {
	w.control.UnsafeCSS("--lu-slider-accent", value.String())
	return w
}

// ClearAccentColor restores the current theme's accent color.
func (w *SliderWidget) ClearAccentColor() *SliderWidget {
	w.control.RemoveCSS("--lu-slider-accent")
	return w
}

func (w *SliderWidget) Range(lo, hi float64) *SliderWidget {
	if hi > lo {
		w.minimum = lo
		w.maximum = hi
		w.control.Attr("min", fmt.Sprint(lo)).Attr("max", fmt.Sprint(hi))
		w.SetValue(w.Value())
	}
	return w
}
func (w *SliderWidget) Step(v float64) *SliderWidget {
	if v > 0 {
		w.control.Attr("step", fmt.Sprint(v))
		w.SetValue(w.Value())
	}
	return w
}
func (w *SliderWidget) SetValue(v float64) *SliderWidget {
	w.control.Value(fmt.Sprint(min(max(v, w.minimum), w.maximum)))
	w.sync()
	return w
}
func (w *SliderWidget) Value() float64 {
	v, _ := strconv.ParseFloat(w.control.GetValue(), 64)
	return v
}
func (w *SliderWidget) Name(s string) *SliderWidget     { w.control.Attr("name", s); return w }
func (w *SliderWidget) SetEnabled(v bool) *SliderWidget { w.control.Disabled(!v); return w }
func (w *SliderWidget) OnChange(fn func(float64)) *SliderWidget {
	if fn == nil {
		w.on("value", w.control, "input", nil)
	} else {
		w.on("value", w.control, "input", func(dom.Event) { fn(w.Value()) })
	}
	return w
}

// File is a browser-selected file handle. Read calls back asynchronously, so
// application event callbacks never block the browser's event loop.
type File struct {
	Name, Type string
	Size       int64
	// RelativePath is relative to the selected directory; empty for individual files.
	RelativePath string
	value        js.Value
}

func browserFile(v js.Value) File {
	return File{Name: v.Get("name").String(), Type: v.Get("type").String(), Size: int64(v.Get("size").Float()), value: v}
}

// JSValue returns the original browser File for API interoperability.
// Applications normally use Read or fetch.Request.FormFile instead.
func (f File) JSValue() js.Value { return f.value }

func (f File) Read(fn func([]byte, error)) {
	if fn == nil {
		return
	}
	if f.value.IsUndefined() || f.value.IsNull() {
		fn(nil, fmt.Errorf("invalid file"))
		return
	}
	var success, failure js.Func
	release := func() { success.Release(); failure.Release() }
	success = js.FuncOf(func(_ js.Value, args []js.Value) any {
		defer release()
		u := js.Global().Get("Uint8Array").New(args[0])
		b := make([]byte, u.Length())
		js.CopyBytesToGo(b, u)
		fn(b, nil)
		return nil
	})
	failure = js.FuncOf(func(_ js.Value, args []js.Value) any {
		defer release()
		fn(nil, fmt.Errorf("file read failed"))
		return nil
	})
	f.value.Call("arrayBuffer").Call("then", success, failure)
}

type FileWidget struct {
	*Widget[*FileWidget]
	control, label dom.Element
}

func FileUpload(label string) *FileWidget {
	root := div("lu-field")
	id := uniqueID("file")
	l := dom.Label().Class("lu-label").Attr("for", id).Text(label)
	c := dom.Input().Class("lu-file").Type("file").Id(id)
	root.Children(l, c)
	w := &FileWidget{control: c, label: l}
	w.Widget = widget(root, w)
	return w
}
func (w *FileWidget) Accept(types ...string) *FileWidget {
	var s string
	for i, t := range types {
		if i > 0 {
			s += ","
		}
		s += t
	}
	w.control.Attr("accept", s)
	return w
}
func (w *FileWidget) Multiple(v bool) *FileWidget   { w.control.Prop("multiple", v); return w }
func (w *FileWidget) Name(s string) *FileWidget     { w.control.Attr("name", s); return w }
func (w *FileWidget) Required(v bool) *FileWidget   { w.control.Prop("required", v); return w }
func (w *FileWidget) SetEnabled(v bool) *FileWidget { w.control.Disabled(!v); return w }
func (w *FileWidget) Clear() *FileWidget            { w.control.Value(""); return w }
func (w *FileWidget) Files() []File {
	return browserFiles(w.control.GetProp("files"))
}
func (w *FileWidget) OnChange(fn func([]File)) *FileWidget {
	if fn == nil {
		w.on("change", w.control, "change", nil)
	} else {
		w.on("change", w.control, "change", func(dom.Event) { fn(w.Files()) })
	}
	return w
}

type FormValues struct {
	Values map[string][]string
	Files  map[string][]File
}

func (v FormValues) Get(name string) string {
	if values := v.Values[name]; len(values) > 0 {
		return values[0]
	}
	return ""
}

type FormWidget struct{ *Widget[*FormWidget] }

func Form(items ...Component) *FormWidget {
	w := &FormWidget{}
	w.Widget = widget(dom.Form().Class("lu-form").Children(children(items)...), w)
	w.node.Onsubmit(func(e dom.Event) { e.PreventDefault() })
	return w
}
func (w *FormWidget) Add(items ...Component) *FormWidget {
	w.node.Children(children(items)...)
	return w
}
func (w *FormWidget) SetChildren(items ...Component) *FormWidget {
	replaceComponentChildren(w.node, children(items)...)
	return w
}
func (w *FormWidget) Values() FormValues {
	out := FormValues{Values: map[string][]string{}, Files: map[string][]File{}}
	data := js.Global().Get("FormData").New(w.node.JSValue())
	cb := js.FuncOf(func(_ js.Value, args []js.Value) any {
		v, k := args[0], args[1].String()
		if v.Type() == js.TypeString {
			out.Values[k] = append(out.Values[k], v.String())
		} else {
			out.Files[k] = append(out.Files[k], browserFile(v))
		}
		return nil
	})
	defer cb.Release()
	data.Call("forEach", cb)
	return out
}
func (w *FormWidget) OnSubmit(fn func(FormValues)) *FormWidget {
	if fn == nil {
		w.on("submit", w.node, "submit", nil)
	} else {
		w.on("submit", w.node, "submit", func(e dom.Event) { e.PreventDefault(); fn(w.Values()) })
	}
	return w
}
func (w *FormWidget) Reset() *FormWidget { w.node.JSValue().Call("reset"); return w }
