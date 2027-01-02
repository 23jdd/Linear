//go:build js && wasm

package ui

import (
	"github.com/23jdd/dom"
	"syscall/js"
	"testing"
	"time"
)

func setTestProperty(t *testing.T, target js.Value, key string, value any) {
	t.Helper()
	obj := js.Global().Get("Object")
	old := obj.Call("getOwnPropertyDescriptor", target, key)
	obj.Call("defineProperty", target, key, map[string]any{"value": value, "writable": true, "configurable": true})
	t.Cleanup(func() {
		if old.IsUndefined() {
			js.Global().Get("Reflect").Call("deleteProperty", target, key)
		} else {
			obj.Call("defineProperty", target, key, old)
		}
	})
}

func TestClipboardService(t *testing.T) {
	g := js.Global()
	promise := g.Get("Promise")
	var clipboard string
	var reject bool
	read := js.FuncOf(func(js.Value, []js.Value) any {
		if reject {
			return promise.Call("reject", g.Get("Error").New("denied"))
		}
		return promise.Call("resolve", clipboard)
	})
	write := js.FuncOf(func(_ js.Value, args []js.Value) any { clipboard = args[0].String(); return promise.Call("resolve") })
	defer read.Release()
	defer write.Release()
	setTestProperty(t, g.Get("navigator"), "clipboard", map[string]any{"readText": read, "writeText": write})
	if !Clipboard.Supported() {
		t.Fatal("clipboard support")
	}
	done := make(chan error, 1)
	Clipboard.WriteText("中文🙂", func(err error) { done <- err })
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	text := make(chan string, 1)
	Clipboard.ReadText(func(s string) { text <- s }, func(err error) { done <- err })
	select {
	case v := <-text:
		if v != "中文🙂" {
			t.Fatal(v)
		}
	case err := <-done:
		t.Fatal(err)
	}
	reject = true
	Clipboard.ReadText(func(string) { done <- nil }, func(err error) { done <- err })
	if err := <-done; err == nil {
		t.Fatal("clipboard rejection must be reported")
	}
}

func TestNotificationService(t *testing.T) {
	g := js.Global()
	var title, body string
	closed := 0
	closeFn := js.FuncOf(func(js.Value, []js.Value) any { closed++; return nil })
	defer closeFn.Release()
	constructor := js.FuncOf(func(_ js.Value, args []js.Value) any {
		title = args[0].String()
		body = args[1].Get("body").String()
		return map[string]any{"close": closeFn}
	})
	defer constructor.Release()
	constructor.Set("permission", "default")
	permission := js.FuncOf(func(js.Value, []js.Value) any {
		constructor.Set("permission", "granted")
		return g.Get("Promise").Call("resolve", "granted")
	})
	defer permission.Release()
	constructor.Set("requestPermission", permission)
	setTestProperty(t, g, "Notification", constructor)
	if !Notification.Supported() || Notification.Permission() != NotificationDefault {
		t.Fatal("notification permission")
	}
	if _, err := Notification.Show("not granted"); err == nil {
		t.Fatal("notification must not bypass permission")
	}
	result := make(chan NotificationPermission, 1)
	Notification.RequestPermission(func(p NotificationPermission, err error) {
		if err != nil {
			t.Error(err)
		}
		result <- p
	})
	if <-result != NotificationGranted {
		t.Fatal("permission request")
	}
	h, err := Notification.Show("Done", NotificationOptions{Body: "Saved"})
	if err != nil || title != "Done" || body != "Saved" {
		t.Fatalf("notification: %q %q %v", title, body, err)
	}
	if h.Close() != nil || h.Close() != nil || closed != 1 {
		t.Fatal("close lifecycle")
	}
}

func dispatchDesktopKey(target dom.Element, key string, ctrl, composing, repeat bool) bool {
	e := js.Global().Get("KeyboardEvent").New("keydown", map[string]any{"key": key, "ctrlKey": ctrl, "isComposing": composing, "repeat": repeat, "bubbles": true, "cancelable": true})
	target.JSValue().Call("dispatchEvent", e)
	return e.Get("defaultPrevented").Bool()
}

func TestCommandAndShortcut(t *testing.T) {
	count := 0
	c := Command("Save").Icon(IconCheck).Shortcut(CtrlKey("s")).OnExecute(func() { count++ })
	defer c.Close()
	button := Button("").Command(c)
	menu := Dropdown("File", c.MenuItem())
	field := Input("Name")
	root := Column(button, menu, field)
	dom.Body().Children(root.element())
	defer root.Remove()
	button.Click()
	menu.Open()
	menu.menu.Query("button").Click()
	if count != 2 {
		t.Fatal("shared action", count)
	}
	if !dispatchDesktopKey(root.element(), "S", true, false, false) || count != 3 {
		t.Fatal("shortcut")
	}
	if dispatchDesktopKey(field.control, "s", true, false, false) || count != 3 {
		t.Fatal("shortcut intercepted editing")
	}
	c.AllowShortcutInText(true)
	dispatchDesktopKey(field.control, "s", true, false, false)
	if count != 4 {
		t.Fatal("allow in text")
	}
	dispatchDesktopKey(root.element(), "s", true, true, false)
	dispatchDesktopKey(root.element(), "s", true, false, true)
	if count != 4 {
		t.Fatal("composing/repeated shortcut")
	}
	c.SetText("Save As").SetEnabled(false)
	if button.Text() != "Save As" || !button.node.GetProp("disabled").Bool() || !menu.menu.Query("button").GetProp("disabled").Bool() || c.Execute() {
		t.Fatal("command enabled state not shared")
	}
	c.SetEnabled(true)
	button.SetEnabled(false)
	c.SetEnabled(false).SetEnabled(true)
	if !button.node.GetProp("disabled").Bool() {
		t.Fatal("command overwrote local disabled state")
	}
	other := Shortcut(CtrlKey("s"), func() { count += 10 })
	dispatchDesktopKey(root.element(), "s", true, false, false)
	other.Close()
	dispatchDesktopKey(root.element(), "s", true, false, false)
	if count != 15 {
		t.Fatal("shortcut priority/close", count)
	}
	root.Clear()
	for v := range commandViews {
		if v.command == c {
			t.Fatal("removed command view leaked")
		}
	}
}

func TestDesktopControls(t *testing.T) {
	var changed Color
	var live Color
	picker := ColorPicker("Color").SetValue(RGB(0x112233)).OnInput(func(v Color) { live = v }).OnChange(func(v Color) { changed = v })
	defer picker.Dispose()
	if picker.RGB() != 0x112233 || picker.hex.GetValue() != "#112233" {
		t.Fatal("color synchronization")
	}
	picker.control.Value("#ff0000")
	editTestDispatch(picker.control.JSValue(), "input", nil)
	editTestDispatch(picker.control.JSValue(), "change", nil)
	if changed != RGB(0xff0000) || live != changed {
		t.Fatal("color events")
	}
	picker.hex.Value("#0f0")
	editTestDispatch(picker.hex.JSValue(), "change", nil)
	if picker.RGB() != 0x00ff00 {
		t.Fatal("hex shorthand")
	}
	picker.hex.Value("bad color")
	editTestDispatch(picker.hex.JSValue(), "change", nil)
	if picker.hex.GetValue() != "#00ff00" {
		t.Fatal("invalid color not restored")
	}
	var number float64
	slider := NumberSlider("X").Range(-10, 10).Step(.5).SetValue(1).OnChange(func(x float64) { number = x })
	defer slider.Dispose()
	slider.control.Value("2.5")
	editTestDispatch(slider.control.JSValue(), "input", nil)
	if slider.Value() != 2.5 || number != 2.5 {
		t.Fatal("numeric input")
	}
	for _, ev := range []struct {
		kind string
		x    int
	}{{"pointerdown", 10}, {"pointermove", 30}, {"pointerup", 30}} {
		event := js.Global().Get("PointerEvent").New(ev.kind, map[string]any{"pointerId": 1, "button": 0, "clientX": ev.x, "bubbles": true, "cancelable": true})
		slider.handle.JSValue().Call("dispatchEvent", event)
	}
	if slider.Value() != 5 || number != 5 {
		t.Fatalf("drag value %v", slider.Value())
	}
	slider.SetValue(200)
	if slider.Value() != 10 || number != 5 {
		t.Fatal("clamp, silent setter")
	}
}

func TestCalendarAndCarousel(t *testing.T) {
	date := time.Date(2027, time.January, 15, 0, 0, 0, 0, time.Local)
	var selected time.Time
	cal := Calendar().SetValue(date).DateRange(date, date.AddDate(0, 0, 9)).OnChange(func(t time.Time) { selected = t })
	defer cal.Dispose()
	if len(cal.days.QueryAll("button")) != 42 || cal.Value() != date || !cal.days.Query("[data-date='2027-01-14']").GetProp("disabled").Bool() {
		t.Fatal("calendar bounds")
	}
	cal.days.Query("[data-date='2027-01-20']").Click()
	if selected.Day() != 20 || cal.Value().Day() != 20 {
		t.Fatal("calendar selection")
	}
	cal.NextMonth()
	if cal.Month().Month() != time.February {
		t.Fatal("month navigation")
	}
	a := Input("").SetValue("retained")
	b := Text("second")
	var index = -1
	car := Carousel(a, b).OnChange(func(i int) { index = i })
	defer car.Dispose()
	if car.Index() != 0 || !car.panels[1].GetProp("hidden").Bool() {
		t.Fatal("carousel initial")
	}
	car.Next()
	if index != 1 || car.Index() != 1 || !car.panels[0].GetProp("hidden").Bool() {
		t.Fatal("carousel next")
	}
	car.Loop(true).Next()
	if car.Index() != 0 || a.Value() != "retained" {
		t.Fatal("carousel retention")
	}
	car.Clear()
	if car.Index() != -1 || car.Count() != 0 {
		t.Fatal("empty carousel")
	}
}

func TestDesktopComposition(t *testing.T) {
	main, alt := 0, 0
	split := SplitButton("Run", MenuItem{Label: "Other", OnClick: func() { alt++ }}).OnClick(func() { main++ })
	defer split.Dispose()
	split.main.Click()
	split.Open()
	split.menu.menu.Query("button").Click()
	if main != 1 || alt != 1 {
		t.Fatal("split action")
	}
	split.SetEnabled(false).Open()
	if split.menu.node.GetProp("open").Bool() {
		t.Fatal("disabled split opened")
	}
	field := Input("").SetValue("a")
	grid := PropertyGrid(PropertyItem{Name: "Name", Editor: field})
	defer grid.Dispose()
	grid.Add(PropertyItem{Name: "Visible", Editor: Checkbox("")})
	if len(grid.node.QueryAll(".lu-property-row")) != 2 || field.Value() != "a" {
		t.Fatal("property grid")
	}
	line := Timeline(TimelineItem{Title: "Created", Time: "09:00"}).Add(TimelineItem{Title: "Saved", Time: "10:00", Tone: Success})
	defer line.Dispose()
	if len(line.node.QueryAll(".lu-timeline-item")) != 2 {
		t.Fatal("timeline")
	}
	bar := MenuBar(MenuGroup{Label: "File", Items: []MenuItem{{Label: "Open"}}})
	toolbar := ToolBar(Button("Edit"))
	status := StatusBar(Text("Ready"))
	root := Column(bar, toolbar, status)
	defer root.Dispose()
	if !bar.node.Query("summary").Exists() {
		t.Fatal("menu bar")
	}
}
