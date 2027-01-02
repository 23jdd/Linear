//go:build windows

package desktop

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sync"

	"github.com/23jdd/Linear/desktop/protocol"
	webview2 "github.com/jchv/go-webview2"
	"golang.org/x/sys/windows"
)

type webviewBackend struct{}

func defaultBackend() WindowBackend {
	switch PackagedBackend() {
	case "chrome":
		return ChromeAppMode()
	case "cef":
		return CEF()
	default:
		return webviewBackend{}
	}
}

// WebView2 selects the Windows embedded WebView2 runtime.
func WebView2() WindowBackend { return webviewBackend{} }

var user32 = windows.NewLazySystemDLL("user32.dll")
var setWindowPos = user32.NewProc("SetWindowPos")
var showWindow = user32.NewProc("ShowWindow")
var ole32 = windows.NewLazySystemDLL("ole32.dll")
var coInitializeEx = ole32.NewProc("CoInitializeEx")
var coUninitialize = ole32.NewProc("CoUninitialize")

type webviewHandle struct {
	view   webview2.WebView
	hwnd   uintptr
	url    string
	close  sync.Once
	native nativeWindow
	done   chan struct{}
}

func (h *webviewHandle) SetBounds(b Bounds) {
	h.view.Dispatch(func() {
		_ = h.native.bounds(b)
	})
}
func (h *webviewHandle) Show()   { h.view.Dispatch(func() { _, _, _ = showWindow.Call(h.hwnd, 5) }) }
func (h *webviewHandle) Hide()   { h.view.Dispatch(func() { _, _, _ = showWindow.Call(h.hwnd, 0) }) }
func (h *webviewHandle) Close()  { h.close.Do(h.view.Destroy) }
func (h *webviewHandle) Reload() { h.view.Dispatch(func() { h.view.Navigate(h.url) }) }

func (h *webviewHandle) Control(ctx context.Context, c protocol.WindowCommand) (WindowState, error) {
	if err := ctx.Err(); err != nil {
		return WindowState{}, err
	}
	type result struct {
		state WindowState
		err   error
	}
	reply := make(chan result, 1)
	h.view.Dispatch(func() { state, err := h.native.control(c); reply <- result{state, err} })
	select {
	case r := <-reply:
		return r.state, r.err
	case <-ctx.Done():
		return WindowState{}, ctx.Err()
	case <-h.done:
		return WindowState{}, ErrWindowNotReady
	}
}

func (webviewBackend) Run(ctx context.Context, o WindowOptions, url string, debug bool, ready func(WindowHandle)) (err error) {
	if ctx.Err() != nil {
		return nil
	}
	if o.Transparent {
		return fmt.Errorf("%w: WebView2 per-pixel transparency", ErrWindowUnsupported)
	}
	// Keep go-webview2's defaults for direct WindowBackend callers too.
	if o.Width <= 0 {
		o.Width = 640
	}
	if o.Height <= 0 {
		o.Height = 480
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	// The window is created on this STA thread. Set its DPI context before
	// creating any HWND, without changing the host application's process policy.
	defer enterWindowDPIContext()()
	// COM is thread-local; each window owns a separate STA message loop.
	hr, _, _ := coInitializeEx.Call(0, 2) // COINIT_APARTMENTTHREADED
	if int32(hr) < 0 {
		return fmt.Errorf("linear: CoInitializeEx failed: HRESULT 0x%08x", uint32(hr))
	}
	defer coUninitialize.Call()
	// go-webview2's COM completion callback can panic if Chromium reports a
	// failed environment with a nil pointer. Return a native error instead.
	defer func() {
		if p := recover(); p != nil {
			err = fmt.Errorf("linear: WebView2 initialization/event loop failed: %v", p)
		}
	}()
	dataPath := o.DataPath
	if dataPath == "" {
		base, e := os.UserCacheDir()
		if e != nil {
			return e
		}
		exe, e := os.Executable()
		if e != nil {
			return e
		}
		dataPath = filepath.Join(base, "LinearDesktop", filepath.Base(exe))
	}
	dataPath, err = filepath.Abs(dataPath)
	if err != nil {
		return err
	}
	if err = os.MkdirAll(dataPath, 0700); err != nil {
		return fmt.Errorf("linear: WebView2 data directory: %w", err)
	}
	probe, e := os.CreateTemp(dataPath, ".linear-write-")
	if e != nil {
		return fmt.Errorf("linear: WebView2 data directory is not writable: %w", e)
	}
	_ = probe.Close()
	_ = os.Remove(probe.Name())
	// go-webview2 accepts physical outer-window pixels. Use the system DPI for
	// creation, then correct to the actual monitor DPI once the HWND exists.
	initial := systemDPI()
	size := (&nativeWindow{options: o}).clamp(Bounds{Width: o.Width, Height: o.Height})
	w := webview2.NewWithOptions(webview2.WebViewOptions{Debug: debug, AutoFocus: true, DataPath: dataPath, WindowOptions: webview2.WindowOptions{
		Title: o.Title, Width: uint(scaleWindowSize(size.Width, defaultDPI, initial)), Height: uint(scaleWindowSize(size.Height, defaultDPI, initial)),
	}})
	if w == nil {
		return errors.New("linear: cannot create WebView2 (install WebView2 Runtime)")
	}
	h := &webviewHandle{view: w, hwnd: uintptr(w.Window()), url: url, done: make(chan struct{})}
	h.native.hwnd = h.hwnd
	defer h.Close()
	defer close(h.done)
	if err = h.native.init(o); err != nil {
		return err
	}
	if err = h.native.initialBounds(o); err != nil {
		return err
	}
	w.Navigate(url)
	ready(h)
	finished := make(chan struct{})
	defer close(finished)
	go func() {
		select {
		case <-ctx.Done():
			h.Close()
		case <-finished:
		}
	}()
	w.Run()
	return nil
}
