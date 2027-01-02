//go:build windows

package desktop

import (
	"context"
	"errors"
	"os"
	"slices"
	"testing"
	"time"
)

func TestProcessBackendArguments(t *testing.T) {
	chrome := externalBackend{kind: "chrome"}
	args := chrome.args(WindowOptions{Width: 900, Height: 600}, "http://127.0.0.1:1234", "C:/isolated")
	if !slices.Contains(args, "--app=http://127.0.0.1:1234") || !slices.Contains(args, "--user-data-dir=C:/isolated") || !slices.Contains(args, "--window-size=900,600") {
		t.Fatal(args)
	}
	cef := externalBackend{kind: "cef"}
	args = cef.args(WindowOptions{Frameless: true}, "http://127.0.0.1:1234", "C:/isolated")
	if !slices.Contains(args, "--url=http://127.0.0.1:1234") || !slices.Contains(args, "--cache-path=C:/isolated") || !slices.Contains(args, "--hide-frame") {
		t.Fatal(args)
	}
	err := cef.Run(context.Background(), WindowOptions{Transparent: true}, "", false, func(WindowHandle) {})
	if !errors.Is(err, ErrWindowUnsupported) {
		t.Fatal(err)
	}
	err = chrome.Run(context.Background(), WindowOptions{MinWidth: 100}, "", false, func(WindowHandle) {})
	if !errors.Is(err, ErrWindowUnsupported) {
		t.Fatal(err)
	}
	err = (externalBackend{kind: "cef", executable: t.TempDir() + "/missing.exe"}).Run(context.Background(), WindowOptions{}, "", false, func(WindowHandle) {})
	if err == nil {
		t.Fatal("missing host silently accepted")
	}
}

func TestExternalWindowSmoke(t *testing.T) {
	for _, kind := range []string{"chrome", "cef"} {
		t.Run(kind, func(t *testing.T) {
			var backend WindowBackend
			switch kind {
			case "chrome":
				if os.Getenv("LINEAR_TEST_CHROME") != "1" {
					t.Skip("set LINEAR_TEST_CHROME=1")
				}
				backend = ChromeAppMode()
			case "cef":
				if os.Getenv("LINEAR_TEST_CEF") != "1" {
					t.Skip("set LINEAR_TEST_CEF=1")
				}
				backend = CEF()
			}
			t.Setenv("LINEAR_DEV_ASSETS", "")
			app := New(&Options{Assets: testAssets(), Backend: backend, DataPath: t.TempDir()})
			defer app.Close()
			w, err := app.NewWindow(WindowOptions{Title: "Linear process backend smoke", Width: 430, Height: 300, Frameless: true, Hidden: true})
			if err != nil {
				t.Fatal(err)
			}
			done := make(chan error, 1)
			go func() { done <- app.Run() }()
			ticker := time.NewTicker(50 * time.Millisecond)
			defer ticker.Stop()
			timer := time.NewTimer(25 * time.Second)
			defer timer.Stop()
			for {
				select {
				case err := <-done:
					t.Fatalf("window exited before ready: %v", err)
				case <-timer.C:
					t.Fatal("window startup timeout")
				case <-ticker.C:
					w.mu.Lock()
					ready := w.handle != nil
					w.mu.Unlock()
					if !ready {
						continue
					}
					if _, err := w.State(); err != nil {
						t.Fatal(err)
					}
					if err := w.SetAlwaysOnTop(true); err != nil {
						t.Fatal(err)
					}
					w.Close()
					select {
					case err := <-done:
						if err != nil {
							t.Fatal(err)
						}
						return
					case <-time.After(7 * time.Second):
						t.Fatal("window close timeout")
					}
				}
			}
		})
	}
}
