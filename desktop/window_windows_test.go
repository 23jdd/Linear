//go:build windows

package desktop

import (
	"os"
	"testing"
	"time"
	"unsafe"
)

func TestWindowDPIScaling(t *testing.T) {
	for _, tt := range []struct {
		dpi                  uint32
		width, height        int
		physicalW, physicalH int
	}{
		{96, 900, 640, 900, 640},
		{120, 900, 640, 1125, 800},
		{144, 900, 640, 1350, 960},
		{192, 900, 640, 1800, 1280},
		{120, 801, 641, 1001, 801},
		{144, 101, 101, 152, 152},
	} {
		w := scaleWindowSize(tt.width, defaultDPI, tt.dpi)
		h := scaleWindowSize(tt.height, defaultDPI, tt.dpi)
		if w != tt.physicalW || h != tt.physicalH {
			t.Errorf("DPI %d: got %dx%d, want %dx%d", tt.dpi, w, h, tt.physicalW, tt.physicalH)
		}
		if w, h := scaleWindowSize(w, tt.dpi, defaultDPI), scaleWindowSize(h, tt.dpi, defaultDPI); w != tt.width || h != tt.height {
			t.Errorf("DPI %d round-trip: got %dx%d, want %dx%d", tt.dpi, w, h, tt.width, tt.height)
		}
	}
	if got := scaleWindowSize(1<<31-1, 96, 192); got != 1<<31-1 {
		t.Fatalf("Win32 size overflow: %d", got)
	}
	if got := scaleWindowSize(900, 0, 0); got != 900 {
		t.Fatalf("missing DPI fallback: %d", got)
	}
}

func checkWebViewSize(t *testing.T, w *Window, width, height int) {
	t.Helper()
	state, err := w.State()
	if err != nil || state.Bounds.Width != width || state.Bounds.Height != height {
		t.Fatalf("logical window size: %+v, %v; want %dx%d", state, err, width, height)
	}
	w.mu.Lock()
	h := w.handle.(*webviewHandle)
	w.mu.Unlock()
	type dimensions struct {
		width, height int
		dpi           uint32
		ok            bool
	}
	result := make(chan dimensions, 1)
	h.view.Dispatch(func() {
		var rect winRect
		ok, _, _ := getWindowRect.Call(h.hwnd, uintptr(unsafe.Pointer(&rect)))
		result <- dimensions{int(rect.Right - rect.Left), int(rect.Bottom - rect.Top), windowDPI(h.hwnd), ok != 0}
	})
	select {
	case d := <-result:
		if !d.ok || d.width != scaleWindowSize(width, defaultDPI, d.dpi) || d.height != scaleWindowSize(height, defaultDPI, d.dpi) {
			t.Fatalf("physical window size: %+v; expected %dx%d logical pixels", d, width, height)
		}
		t.Logf("%d DPI: %dx%d logical = %dx%d physical", d.dpi, width, height, d.width, d.height)
	case <-time.After(5 * time.Second):
		t.Fatal("timed out querying native bounds")
	}
}

// Opt-in smoke test: requires an interactive Windows desktop and WebView2.
// The window is hidden and closed immediately after native initialization.
func TestWebView2Smoke(t *testing.T) {
	if os.Getenv("LINEAR_TEST_WEBVIEW2") != "1" {
		t.Skip("set LINEAR_TEST_WEBVIEW2=1 to test installed runtime")
	}
	t.Setenv("LINEAR_DEV_ASSETS", "")
	app := New(&Options{Assets: os.DirFS("examples/native/assets"), DataPath: t.TempDir()})
	defer app.Close()
	w, err := app.NewWindow(WindowOptions{Title: "Linear Desktop smoke test", Hidden: true, Width: 320, Height: 240, Frameless: true, MinWidth: 300, MinHeight: 200, MaxWidth: 640, MaxHeight: 480})
	if err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() { done <- app.Run() }()
	ticker := time.NewTicker(50 * time.Millisecond)
	defer ticker.Stop()
	timeout := time.After(15 * time.Second)
	for {
		select {
		case err := <-done:
			t.Fatalf("native window exited before ready: %v", err)
		case <-timeout:
			t.Fatal("WebView2 initialization timed out")
		case <-ticker.C:
			w.mu.Lock()
			ready := w.handle != nil
			w.mu.Unlock()
			if ready {
				checkWebViewSize(t, w, 320, 240)
				if err := w.SetTitle("Linear smoke control"); err != nil {
					t.Fatal(err)
				}
				if err := w.SetAlwaysOnTop(true); err != nil {
					t.Fatal(err)
				}
				if err := w.SetResizable(false); err != nil {
					t.Fatal(err)
				}
				if err := w.SetResizable(true); err != nil {
					t.Fatal(err)
				}
				if err := w.SetFrameless(false); err != nil {
					t.Fatal(err)
				}
				if err := w.SetFrameless(true); err != nil {
					t.Fatal(err)
				}
				w.SetBounds(Bounds{10, 10, 100, 100})
				checkWebViewSize(t, w, 300, 200)
				w.SetBounds(Bounds{10, 10, 1000, 900})
				checkWebViewSize(t, w, 640, 480)
				if err := w.Maximize(); err != nil {
					t.Fatal(err)
				}
				if maximized, err := w.IsMaximized(); err != nil || !maximized {
					t.Fatalf("maximize: %t %v", maximized, err)
				}
				if err := w.Restore(); err != nil {
					t.Fatal(err)
				}
				if err := w.Minimize(); err != nil {
					t.Fatal(err)
				}
				if state, err := w.State(); err != nil || !state.Minimized {
					t.Fatalf("minimize: %+v %v", state, err)
				}
				w.Close()
				select {
				case err := <-done:
					if err != nil {
						t.Fatal(err)
					}
					return
				case <-time.After(5 * time.Second):
					t.Fatal("native window did not close")
				}
			}
		}
	}
}
