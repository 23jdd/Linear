//go:build js && wasm

package ui

import (
	"bytes"
	"encoding/json"
	"image/png"
	"math"
	"syscall/js"
	"testing"
	"time"

	"github.com/23jdd/dom"
)

func TestWindowAndViewportUnits(t *testing.T) {
	size := WindowSize()
	if size.Width <= 0 || size.Height <= 0 || WindowWidth() != size.Width || WindowHeight() != size.Height {
		t.Fatal("invalid viewport size", size)
	}
	if Vw(25).String() != "25vw" || Vh(20).String() != "20vh" {
		t.Fatal("viewport units")
	}
	box := Box().Width(Vw(25)).Height(Vh(20))
	Mount(box)
	defer box.Remove()
	if math.Abs(box.ActualWidth()-size.Width*.25) > 1 || math.Abs(box.ActualHeight()-size.Height*.20) > 1 {
		t.Fatalf("viewport layout: %v, viewport %v", box.ActualSize(), size)
	}
	count := 0
	cancel := OnWindowResize(func(s LayoutSize) {
		if s == WindowSize() {
			count++
		}
	})
	event := js.Global().Get("Event").New("resize")
	js.Global().Call("dispatchEvent", event)
	cancel()
	cancel()
	js.Global().Call("dispatchEvent", event)
	if count != 1 {
		t.Fatal("resize listener", count)
	}
}

func TestPrintComponentSnapshot(t *testing.T) {
	field := Input("").SetValue("live value")
	root := Column(field, Text("Print only this"))
	Mount(root)
	defer root.Remove()
	calls := 0
	mockPicker(t, "print", func(js.Value, []js.Value) any {
		calls++
		if calls == 1 {
			snapshot := dom.Body().Query(".lu-print-document")
			if !snapshot.Exists() || snapshot.Query("input").GetValue() != "live value" ||
				!root.element().Contains(field.element()) || !dom.Body().HasAttr("data-linear-print") {
				t.Error("print snapshot did not preserve live content")
			}
		} else if dom.Body().Query(".lu-print-document").Exists() {
			t.Error("page printing should not create a snapshot")
		}
		js.Global().Call("dispatchEvent", js.Global().Get("Event").New("afterprint"))
		return nil
	})
	if err := Print(root); err != nil {
		t.Fatal(err)
	}
	if dom.Body().HasAttr("data-linear-print") || dom.Body().Query(".lu-print-document").Exists() {
		t.Fatal("print cleanup")
	}
	if err := Print(); err != nil {
		t.Fatal(err)
	}
	if calls != 2 {
		t.Fatal("print calls", calls)
	}
}

func TestDockLayoutStateAndDrag(t *testing.T) {
	input := Input("").SetValue("retained")
	explorer := DockPanel("Explorer", input).Key("explorer")
	editor := DockPanel("Editor", Text("main.go")).Key("editor").Closable(false)
	inspector := DockPanel("Inspector", Text("Properties")).Key("inspector")
	logs := DockPanel("Logs", Text("Build finished")).Key("logs")
	dock := DockLayout().Left(explorer).Center(editor).Right(inspector).Bottom(logs).
		WidthPx(800).HeightPx(400).SetRegionSize(DockLeft, 200)
	Mount(dock)
	defer dock.Remove()
	if dock.Active(DockLeft) != "explorer" || dock.Active(DockCenter) != "editor" {
		t.Fatal("initial dock")
	}
	if width := dock.groups[DockLeft].root.GetProp("offsetWidth").Float(); math.Abs(width-200) > 2 {
		t.Fatalf("left region actual width: %v", width)
	}
	changes := 0
	dock.OnLayoutChange(func(DockLayoutState) { changes++ })
	handle := dock.handles[DockLeft]
	dispatchDesktopKey(handle, "ArrowRight", false, false, false)
	if dock.RegionSize(DockLeft) != 208 || changes != 1 {
		t.Fatalf("resize %v, changes %d", dock.RegionSize(DockLeft), changes)
	}
	original := dock.SaveLayout()
	// Pointer events use the real laid-out drop target coordinates.
	dispatch := func(target dom.Element, name string, x, y float64) {
		event := js.Global().Get("PointerEvent").New(name, map[string]any{"pointerId": 1, "button": 0, "clientX": x, "clientY": y, "bubbles": true, "cancelable": true})
		target.JSValue().Call("dispatchEvent", event)
	}
	tab := dock.groups[DockLeft].tabs.Query("[data-dock-id='explorer']")
	rect := tab.JSValue().Call("getBoundingClientRect")
	x, y := rect.Get("left").Float()+10, rect.Get("top").Float()+10
	dispatch(tab, "pointerdown", x, y)
	dispatch(tab, "pointermove", x+10, y)
	if dock.dragID != "explorer" || dock.overlay.GetProp("hidden").Bool() {
		t.Fatal("drag start")
	}
	target := dock.overlay.Query("[data-dock-target='right']")
	rect = target.JSValue().Call("getBoundingClientRect")
	x, y = rect.Get("left").Float()+rect.Get("width").Float()/2, rect.Get("top").Float()+rect.Get("height").Float()/2
	dispatch(tab, "pointermove", x, y)
	dispatch(tab, "pointerup", x, y)
	if region, open := dock.PanelRegion("explorer"); region != DockRight || !open || dock.Active(DockRight) != "explorer" || changes != 2 {
		t.Fatal("dock drop", region, open, changes)
	}
	if !dock.groups[DockLeft].root.GetProp("hidden").Bool() || !dock.overlay.GetProp("hidden").Bool() {
		t.Fatal("empty area or overlay")
	}
	input.SetValue("preserved")
	dock.Select("inspector")
	if !explorer.node.GetProp("hidden").Bool() || input.Value() != "preserved" {
		t.Fatal("tab state")
	}
	dock.ClosePanel("explorer")
	if _, open := dock.PanelRegion("explorer"); open || !dock.pool.Contains(explorer.element()) {
		t.Fatal("close must retain")
	}
	dock.OpenPanel("explorer")
	if !dock.groups[DockRight].body.Contains(explorer.element()) || input.Value() != "preserved" {
		t.Fatal("reopen")
	}
	dock.ClosePanel("editor")
	if _, open := dock.PanelRegion("editor"); !open {
		t.Fatal("nonclosable editor")
	}
	data, err := json.Marshal(original)
	if err != nil {
		t.Fatal(err)
	}
	var restored DockLayoutState
	if err = json.Unmarshal(data, &restored); err != nil {
		t.Fatal(err)
	}
	dock.RestoreLayout(restored)
	if region, open := dock.PanelRegion("explorer"); region != DockLeft || !open || dock.RegionSize(DockLeft) != 208 || input.Value() != "preserved" || changes != 2 {
		t.Fatal("restore", region, open)
	}
}

func TestScreenCapturePNG(t *testing.T) {
	// No actual screen or permission prompt: a synthetic canvas MediaStream
	// stands in for the browser's user-approved capture result.
	canvas := js.Global().Get("document").Call("createElement", "canvas")
	canvas.Set("width", 48)
	canvas.Set("height", 32)
	ctx := canvas.Call("getContext", "2d")
	ctx.Set("fillStyle", "#123456")
	ctx.Call("fillRect", 0, 0, 48, 32)
	stream := canvas.Call("captureStream", 30)
	defer stopScreenTracks(stream)
	get := js.FuncOf(func(_ js.Value, args []js.Value) any {
		if !args[0].Get("video").Bool() || args[0].Get("audio").Bool() {
			t.Error("unexpected capture options")
		}
		return testPromise(stream)
	})
	defer get.Release()
	setTestProperty(t, js.Global().Get("navigator"), "mediaDevices", map[string]any{"getDisplayMedia": get})
	if !ScreenCaptureSupported() {
		t.Fatal("capture feature check")
	}
	type result struct {
		data []byte
		err  error
	}
	received := make(chan result, 1)
	ScreenCapturePNG(func(data []byte, err error) { received <- result{data, err} })
	ticker := time.NewTicker(30 * time.Millisecond)
	defer ticker.Stop()
	deadline := time.After(12 * time.Second)
	for {
		select {
		case <-ticker.C:
			ctx.Call("fillRect", 0, 0, 48, 32)
		case <-deadline:
			t.Fatal("screen snapshot timeout")
		case r := <-received:
			if r.err != nil {
				t.Fatal(r.err)
			}
			image, err := png.Decode(bytes.NewReader(r.data))
			if err != nil {
				t.Fatal(err)
			}
			if image.Bounds().Dx() != 48 || image.Bounds().Dy() != 32 {
				t.Fatal("PNG dimensions")
			}
			if stream.Call("getVideoTracks").Index(0).Get("readyState").String() != "ended" {
				t.Fatal("one-shot capture did not stop")
			}
			return
		}
	}
}

func TestScreenCaptureRejection(t *testing.T) {
	get := js.FuncOf(func(js.Value, []js.Value) any {
		err := js.Global().Get("DOMException").New("User declined", "NotAllowedError")
		return js.Global().Get("Promise").Call("reject", err)
	})
	defer get.Release()
	setTestProperty(t, js.Global().Get("navigator"), "mediaDevices", map[string]any{"getDisplayMedia": get})
	done := make(chan error, 1)
	ScreenCapture(func(session *ScreenStream, err error) {
		if session != nil || err == nil {
			t.Error("denial must be returned")
		}
		done <- err
	})
	if err := waitPicker(t, done); err == nil {
		t.Fatal("expected rejection")
	}
}
