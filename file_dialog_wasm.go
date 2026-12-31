//go:build js && wasm

package ui

import (
	"fmt"
	"mime"
	"strings"
	"syscall/js"

	"github.com/23jdd/dom"
)

// FileDialogOptions configures a read-only file picker. Accept contains MIME
// types and/or file extensions (e.g. "image/*", ".pdf"). Filters are hints,
// not validation. A zero value selects one file of any type.
type FileDialogOptions struct {
	Multiple bool
	Accept   []string
	OnCancel func()
	OnError  func(error)
}

// DirectoryDialogOptions configures a read-only directory picker.
type DirectoryDialogOptions struct {
	OnCancel func()
	OnError  func(error)
}

// Directory contains files recursively selected from one directory. Each file's
// RelativePath uses forward slashes and excludes the selected root name.
// Empty subdirectories are not represented.
type Directory struct {
	Name  string
	Files []File
}

// jsOperation converts a browser exception into a Go error, leaving ordinary
// Go panics untouched.
func jsOperation(fn func() js.Value) (value js.Value, err error) {
	defer func() {
		if r := recover(); r != nil {
			if exception, ok := r.(js.Error); ok {
				err = exception
			} else {
				panic(r)
			}
		}
	}()
	return fn(), nil
}

func browserFiles(list js.Value) []File {
	if list.IsUndefined() || list.IsNull() {
		return nil
	}
	files := make([]File, 0, list.Length())
	for i := 0; i < list.Length(); i++ {
		files = append(files, browserFile(list.Index(i)))
	}
	return files
}

type pickerFailure struct {
	name, message string
}

func (e pickerFailure) Error() string { return e.message }

func pickerError(v js.Value) error {
	if v.Type() == js.TypeObject && !v.IsNull() {
		name, message := v.Get("name"), v.Get("message")
		if name.Type() == js.TypeString && message.Type() == js.TypeString {
			return pickerFailure{name.String(), message.String()}
		}
	}
	return pickerFailure{"", "file picker failed: " + v.String()}
}

func reportPickerFailure(err error, cancel func(), fail func(error)) {
	if exception, ok := err.(js.Error); ok {
		err = pickerError(exception.Value)
	}
	if failure, ok := err.(pickerFailure); ok && failure.name == "AbortError" {
		if cancel != nil {
			cancel()
		}
		return
	}
	if fail != nil {
		fail(err)
	}
}

type pickerResult struct {
	value js.Value
	err   error
}

// Attach handlers before returning to the browser event loop. Only a Go
// goroutine may wait for the result; the initiating click must never block.
func pickerPromise(promise js.Value) <-chan pickerResult {
	result := make(chan pickerResult, 1)
	var resolve, reject js.Func
	finish := func(r pickerResult) {
		resolve.Release()
		reject.Release()
		result <- r
	}
	resolve = js.FuncOf(func(_ js.Value, args []js.Value) any {
		finish(pickerResult{value: args[0]})
		return nil
	})
	reject = js.FuncOf(func(_ js.Value, args []js.Value) any {
		finish(pickerResult{err: pickerError(args[0])})
		return nil
	})
	if _, err := jsOperation(func() js.Value { return promise.Call("then", resolve, reject) }); err != nil {
		finish(pickerResult{err: err})
	}
	return result
}

func pickerAwaitCall(receiver js.Value, method string) (js.Value, error) {
	promise, err := jsOperation(func() js.Value { return receiver.Call(method) })
	if err != nil {
		return js.Undefined(), err
	}
	r := <-pickerPromise(promise)
	return r.value, r.err
}

func acceptTokens(accept []string) []string {
	var out []string
	for _, value := range accept {
		for _, token := range strings.Split(value, ",") {
			if token = strings.TrimSpace(token); token != "" {
				out = append(out, token)
			}
		}
	}
	return out
}

func nativeFileOptions(options FileDialogOptions) js.Value {
	settings := js.Global().Get("Object").New()
	settings.Set("multiple", options.Multiple)
	// The native picker expects MIME -> extensions rather than a comma list.
	groups := make(map[string][]any)
	for _, token := range acceptTokens(options.Accept) {
		if strings.HasPrefix(token, ".") {
			kind := strings.SplitN(mime.TypeByExtension(token), ";", 2)[0]
			if kind == "" {
				kind = "application/octet-stream"
			}
			groups[kind] = append(groups[kind], token)
		} else if strings.Contains(token, "/") {
			if _, exists := groups[token]; !exists {
				groups[token] = []any{}
			}
		}
	}
	if len(groups) != 0 {
		accept := js.Global().Get("Object").New()
		for kind, exts := range groups {
			accept.Set(kind, js.ValueOf(exts))
		}
		settings.Set("types", js.ValueOf([]any{map[string]any{"accept": accept}}))
	}
	return settings
}

// OpenFileDialog prompts the user to choose local files. Call directly from a
// user gesture such as Button.OnClick. It prefers showOpenFilePicker and uses
// a temporary hidden file input only when the native API is unavailable.
// selected is called only on successful selection; cancellation and errors
// are reported through the optional callbacks. No files are uploaded.
func OpenFileDialog(options FileDialogOptions, selected func([]File)) {
	if selected == nil {
		return
	}
	window := js.Global()
	if window.Get("showOpenFilePicker").Type() != js.TypeFunction {
		openFileInput(options.Multiple, false, options.Accept, selected, options.OnCancel, options.OnError)
		return
	}
	// Invoke synchronously, before transient user activation is lost.
	promise, err := jsOperation(func() js.Value { return window.Call("showOpenFilePicker", nativeFileOptions(options)) })
	if err != nil {
		reportPickerFailure(err, options.OnCancel, options.OnError)
		return
	}
	pending := pickerPromise(promise)
	go func() {
		r := <-pending
		if r.err != nil {
			reportPickerFailure(r.err, options.OnCancel, options.OnError)
			return
		}
		files := make([]File, 0, r.value.Length())
		for i := 0; i < r.value.Length(); i++ {
			value, err := pickerAwaitCall(r.value.Index(i), "getFile")
			if err != nil {
				reportPickerFailure(err, options.OnCancel, options.OnError)
				return
			}
			files = append(files, browserFile(value))
		}
		selected(files)
	}()
}

// OpenDirectoryDialog prompts for read-only access to one local directory and
// recursively lists its files without reading file contents. On browsers without
// showDirectoryPicker it uses webkitdirectory where supported. Call directly
// from a user gesture. An empty directory is only representable by the native API.
func OpenDirectoryDialog(options DirectoryDialogOptions, selected func(Directory)) {
	if selected == nil {
		return
	}
	window := js.Global()
	if window.Get("showDirectoryPicker").Type() != js.TypeFunction {
		openFileInput(true, true, nil, func(files []File) {
			dir := Directory{Files: files}
			for i := range files {
				path := files[i].value.Get("webkitRelativePath").String()
				root, relative, ok := strings.Cut(path, "/")
				if ok {
					dir.Name = root
					files[i].RelativePath = relative
				}
			}
			selected(dir)
		}, options.OnCancel, options.OnError)
		return
	}
	promise, err := jsOperation(func() js.Value { return window.Call("showDirectoryPicker", map[string]any{"mode": "read"}) })
	if err != nil {
		reportPickerFailure(err, options.OnCancel, options.OnError)
		return
	}
	pending := pickerPromise(promise)
	go func() {
		r := <-pending
		if r.err != nil {
			reportPickerFailure(r.err, options.OnCancel, options.OnError)
			return
		}
		dir := Directory{Name: r.value.Get("name").String()}
		if err := walkDirectory(r.value, "", &dir.Files); err != nil {
			reportPickerFailure(err, options.OnCancel, options.OnError)
			return
		}
		selected(dir)
	}()
}

func walkDirectory(handle js.Value, prefix string, files *[]File) error {
	iterator, err := jsOperation(func() js.Value { return handle.Call("values") })
	if err != nil {
		return err
	}
	for {
		entry, err := pickerAwaitCall(iterator, "next")
		if err != nil {
			return err
		}
		if entry.Get("done").Truthy() {
			return nil
		}
		child := entry.Get("value")
		name := child.Get("name").String()
		switch child.Get("kind").String() {
		case "directory":
			if err := walkDirectory(child, prefix+name+"/", files); err != nil {
				return err
			}
		case "file":
			value, err := pickerAwaitCall(child, "getFile")
			if err != nil {
				return err
			}
			file := browserFile(value)
			file.RelativePath = prefix + name
			*files = append(*files, file)
		}
	}
}

func openFileInput(multiple, directory bool, accept []string, selected func([]File), canceled func(), failed func(error)) {
	document := js.Global().Get("document")
	input := document.Call("createElement", "input")
	input.Set("type", "file")
	input.Set("hidden", true)
	input.Set("multiple", multiple)
	if directory {
		if input.Get("webkitdirectory").IsUndefined() {
			reportPickerFailure(fmt.Errorf("directory selection is not supported by this browser"), canceled, failed)
			return
		}
		input.Set("webkitdirectory", true)
	} else {
		input.Set("accept", strings.Join(acceptTokens(accept), ","))
	}
	var change, cancel js.Func
	finished := false
	cleanup := func() bool {
		if finished {
			return false
		}
		finished = true
		input.Call("removeEventListener", "change", change)
		input.Call("removeEventListener", "cancel", cancel)
		input.Call("remove")
		change.Release()
		cancel.Release()
		return true
	}
	change = js.FuncOf(func(_ js.Value, _ []js.Value) any {
		files := browserFiles(input.Get("files"))
		if cleanup() {
			if len(files) > 0 {
				selected(files)
			} else if canceled != nil {
				canceled()
			}
		}
		return nil
	})
	cancel = js.FuncOf(func(_ js.Value, _ []js.Value) any {
		if cleanup() && canceled != nil {
			canceled()
		}
		return nil
	})
	input.Call("addEventListener", "change", change)
	input.Call("addEventListener", "cancel", cancel)
	document.Get("body").Call("appendChild", input)
	if _, err := jsOperation(func() js.Value { return input.Call("click") }); err != nil && cleanup() {
		reportPickerFailure(err, canceled, failed)
	}
}

// OnDropFiles accepts local file drops on this widget. Passing nil removes the
// handlers. Non-file drags are ignored; dropped directory trees are not expanded.
func (w *Widget[T]) OnDropFiles(fn func([]File)) T {
	if fn == nil {
		w.on("file-dragover", w.node, "dragover", nil)
		w.on("file-drop", w.node, "drop", nil)
		return w.self
	}
	w.on("file-dragover", w.node, "dragover", func(e dom.Event) {
		transfer := e.JSValue().Get("dataTransfer")
		if transfer.IsNull() || transfer.IsUndefined() {
			return
		}
		types := transfer.Get("types")
		for i := 0; i < types.Length(); i++ {
			if types.Index(i).String() == "Files" {
				e.PreventDefault()
				e.StopPropagation()
				transfer.Set("dropEffect", "copy")
				return
			}
		}
	})
	w.on("file-drop", w.node, "drop", func(e dom.Event) {
		transfer := e.JSValue().Get("dataTransfer")
		if transfer.IsNull() || transfer.IsUndefined() {
			return
		}
		files := browserFiles(transfer.Get("files"))
		if len(files) > 0 {
			e.PreventDefault()
			e.StopPropagation()
			fn(files)
		}
	})
	return w.self
}
