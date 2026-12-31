//go:build js && wasm

package ui

import (
	"reflect"
	"syscall/js"
	"testing"
	"time"
)

func waitPicker[T any](t *testing.T, received <-chan T) T {
	t.Helper()
	select {
	case value := <-received:
		return value
	case <-time.After(3 * time.Second):
		t.Fatal("picker callback timed out")
		var zero T
		return zero
	}
}

func testBrowserFile(name string) js.Value {
	return js.Global().Get("File").New([]any{"hello"}, name, map[string]any{"type": "text/plain"})
}

func testPromise(value any) js.Value {
	return js.Global().Get("Promise").Call("resolve", value)
}

func mockPicker(t *testing.T, name string, fn func(js.Value, []js.Value) any) {
	t.Helper()
	window := js.Global()
	original := window.Get(name)
	callback := js.FuncOf(fn)
	window.Set(name, callback)
	t.Cleanup(func() { window.Set(name, original); callback.Release() })
}

func testFileHandle(t *testing.T, name string) js.Value {
	t.Helper()
	handle := js.Global().Get("Object").New()
	handle.Set("kind", "file")
	handle.Set("name", name)
	getFile := js.FuncOf(func(js.Value, []js.Value) any { return testPromise(testBrowserFile(name)) })
	t.Cleanup(getFile.Release)
	handle.Set("getFile", getFile)
	return handle
}

func testDirectoryHandle(t *testing.T, name string, children ...js.Value) js.Value {
	t.Helper()
	handle := js.Global().Get("Object").New()
	handle.Set("kind", "directory")
	handle.Set("name", name)
	values := js.FuncOf(func(js.Value, []js.Value) any {
		index := 0
		next := js.FuncOf(func(js.Value, []js.Value) any {
			if index >= len(children) {
				return testPromise(map[string]any{"done": true})
			}
			value := children[index]
			index++
			return testPromise(map[string]any{"done": false, "value": value})
		})
		t.Cleanup(next.Release)
		return map[string]any{"next": next}
	})
	t.Cleanup(values.Release)
	handle.Set("values", values)
	return handle
}

func TestOpenFileDialogNative(t *testing.T) {
	handle := testFileHandle(t, "sample.txt")
	var options js.Value
	mockPicker(t, "showOpenFilePicker", func(_ js.Value, args []js.Value) any {
		options = args[0]
		return testPromise([]any{handle})
	})
	received := make(chan []File, 1)
	OpenFileDialog(FileDialogOptions{Multiple: true, Accept: []string{".txt", "image/*"}}, func(files []File) { received <- files })
	files := waitPicker(t, received)
	if len(files) != 1 || files[0].Name != "sample.txt" || files[0].Size != 5 || !options.Get("multiple").Bool() {
		t.Fatalf("unexpected native file picker result: %+v", files)
	}
	accept := options.Get("types").Index(0).Get("accept")
	if accept.Get("text/plain").Index(0).String() != ".txt" || accept.Get("image/*").IsUndefined() {
		t.Fatal("native accept filter did not match options")
	}
	contents := make(chan string, 1)
	files[0].Read(func(data []byte, err error) {
		if err != nil {
			contents <- err.Error()
			return
		}
		contents <- string(data)
	})
	if value := waitPicker(t, contents); value != "hello" {
		t.Fatalf("Read returned %q", value)
	}
}

func TestOpenDirectoryDialogNative(t *testing.T) {
	root := testDirectoryHandle(t, "project", testFileHandle(t, "main.go"), testDirectoryHandle(t, "docs", testFileHandle(t, "readme.txt")))
	mockPicker(t, "showDirectoryPicker", func(_ js.Value, args []js.Value) any {
		if args[0].Get("mode").String() != "read" {
			t.Error("directory picker must be read-only")
		}
		return testPromise(root)
	})
	received := make(chan Directory, 1)
	OpenDirectoryDialog(DirectoryDialogOptions{}, func(dir Directory) { received <- dir })
	dir := waitPicker(t, received)
	if dir.Name != "project" || len(dir.Files) != 2 || dir.Files[0].RelativePath != "main.go" || dir.Files[1].RelativePath != "docs/readme.txt" {
		t.Fatalf("unexpected directory result: %+v", dir)
	}
}

func TestFilePickerCancelAndError(t *testing.T) {
	for _, tc := range []struct {
		name     string
		canceled bool
	}{{"AbortError", true}, {"NotAllowedError", false}} {
		t.Run(tc.name, func(t *testing.T) {
			mockPicker(t, "showOpenFilePicker", func(js.Value, []js.Value) any {
				return js.Global().Get("Promise").Call("reject", js.Global().Get("DOMException").New("picker rejected", tc.name))
			})
			received := make(chan string, 1)
			OpenFileDialog(FileDialogOptions{OnCancel: func() { received <- "cancel" }, OnError: func(error) { received <- "error" }}, func([]File) { received <- "selected" })
			want := "error"
			if tc.canceled {
				want = "cancel"
			}
			if got := waitPicker(t, received); got != want {
				t.Fatalf("callback = %s, want %s", got, want)
			}
		})
	}
}

func TestFileDialogFallback(t *testing.T) {
	window := js.Global()
	original := window.Get("showOpenFilePicker")
	window.Set("showOpenFilePicker", js.Undefined())
	t.Cleanup(func() { window.Set("showOpenFilePicker", original) })
	prototype := window.Get("HTMLInputElement").Get("prototype")
	originalClick := prototype.Get("click")
	var input js.Value
	click := js.FuncOf(func(this js.Value, _ []js.Value) any { input = this; return nil })
	prototype.Set("click", click)
	t.Cleanup(func() { prototype.Set("click", originalClick); click.Release() })
	received := make(chan []File, 1)
	canceled := make(chan bool, 1)
	options := FileDialogOptions{Multiple: true, Accept: []string{".txt", "image/*"}, OnCancel: func() { canceled <- true }}
	OpenFileDialog(options, func(files []File) { received <- files })
	if !input.Get("hidden").Bool() || !input.Get("isConnected").Bool() || !input.Get("multiple").Bool() || input.Get("accept").String() != ".txt,image/*" {
		t.Fatal("fallback input not configured correctly")
	}
	transfer := window.Get("DataTransfer").New()
	transfer.Get("items").Call("add", testBrowserFile("fallback.txt"))
	input.Set("files", transfer.Get("files"))
	input.Call("dispatchEvent", window.Get("Event").New("change"))
	if files := waitPicker(t, received); len(files) != 1 || files[0].Name != "fallback.txt" || input.Get("isConnected").Bool() {
		t.Fatal("fallback must deliver files and remove the input")
	}
	OpenFileDialog(options, func(files []File) { received <- files })
	input.Call("dispatchEvent", window.Get("Event").New("cancel"))
	if !waitPicker(t, canceled) || input.Get("isConnected").Bool() {
		t.Fatal("cancel must clean up input")
	}
}

func TestDirectoryDialogFallback(t *testing.T) {
	window := js.Global()
	original := window.Get("showDirectoryPicker")
	window.Set("showDirectoryPicker", js.Undefined())
	t.Cleanup(func() { window.Set("showDirectoryPicker", original) })
	prototype := window.Get("HTMLInputElement").Get("prototype")
	originalClick := prototype.Get("click")
	var input js.Value
	click := js.FuncOf(func(this js.Value, _ []js.Value) any { input = this; return nil })
	prototype.Set("click", click)
	t.Cleanup(func() { prototype.Set("click", originalClick); click.Release() })
	received := make(chan Directory, 1)
	OpenDirectoryDialog(DirectoryDialogOptions{}, func(dir Directory) { received <- dir })
	if !input.Get("webkitdirectory").Bool() || !input.Get("hidden").Bool() {
		t.Fatal("directory fallback not configured")
	}
	file := testBrowserFile("notes.txt")
	window.Get("Object").Call("defineProperty", file, "webkitRelativePath", map[string]any{"value": "project/docs/notes.txt"})
	transfer := window.Get("DataTransfer").New()
	transfer.Get("items").Call("add", file)
	input.Set("files", transfer.Get("files"))
	input.Call("dispatchEvent", window.Get("Event").New("change"))
	dir := waitPicker(t, received)
	if dir.Name != "project" || len(dir.Files) != 1 || dir.Files[0].RelativePath != "docs/notes.txt" {
		t.Fatalf("fallback directory: %+v", dir)
	}
}

func TestDropFiles(t *testing.T) {
	window := js.Global()
	transfer := window.Get("DataTransfer").New()
	transfer.Get("items").Call("add", testBrowserFile("drop.txt"))
	var files []File
	box := Box().OnDropFiles(func(v []File) { files = v })
	defer box.Dispose()
	dispatch := func(kind string) bool {
		event := window.Get("DragEvent").New(kind, map[string]any{"dataTransfer": transfer, "cancelable": true, "bubbles": true})
		box.node.JSValue().Call("dispatchEvent", event)
		return event.Get("defaultPrevented").Bool()
	}
	if !dispatch("dragover") || !dispatch("drop") || len(files) != 1 || files[0].Name != "drop.txt" {
		t.Fatal("drop handler must accept files and prevent browser navigation")
	}
	box.OnDropFiles(nil)
	files = nil
	if dispatch("drop") || len(files) != 0 {
		t.Fatal("nil handler must remove drop listener")
	}
}

func TestLocalStorage(t *testing.T) {
	// Preserve any keys existing in the test origin, even if the test fails.
	previous := map[string]string{}
	for _, key := range LocalStorage.Keys() {
		previous[key], _ = LocalStorage.Get(key)
	}
	t.Cleanup(func() {
		_ = LocalStorage.Clear()
		for key, value := range previous {
			_ = LocalStorage.Set(key, value)
		}
	})
	if err := LocalStorage.Clear(); err != nil {
		t.Fatal(err)
	}
	if err := LocalStorage.Set("theme", "dark"); err != nil {
		t.Fatal(err)
	}
	if err := LocalStorage.Set("empty", ""); err != nil {
		t.Fatal(err)
	}
	if value, ok := LocalStorage.Get("theme"); !ok || value != "dark" {
		t.Fatalf("Get(theme) = %q, %v", value, ok)
	}
	if value, ok := LocalStorage.Get("empty"); !ok || value != "" {
		t.Fatal("empty stored string must exist")
	}
	if keys := LocalStorage.Keys(); !reflect.DeepEqual(keys, []string{"empty", "theme"}) {
		t.Fatalf("Keys = %v", keys)
	}
	if err := LocalStorage.Remove("theme"); err != nil {
		t.Fatal(err)
	}
	if _, ok := LocalStorage.Get("theme"); ok {
		t.Fatal("Remove did not delete key")
	}
	if err := LocalStorage.Clear(); err != nil || len(LocalStorage.Keys()) != 0 {
		t.Fatalf("Clear failed: %v", err)
	}
}
