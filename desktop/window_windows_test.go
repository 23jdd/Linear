//go:build windows

package desktop

import (
	"os"
	"testing"
	"time"
)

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
				state, err := w.State()
				if err != nil {
					t.Fatal(err)
				}
				if state.Bounds.Width != 300 || state.Bounds.Height != 200 {
					t.Fatalf("size constraints: %+v", state)
				}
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
