//go:build (linux || darwin) && !js

package desktop

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/23jdd/Linear/desktop/protocol"
)

func TestUnixPackagedBackend(t *testing.T) {
	root := t.TempDir()
	exe := filepath.Join(root, "demo")
	manifest := filepath.Join(root, "linear-package.json")
	for _, sample := range []struct{ backend, goos, arch, name, want string }{
		{"cef", runtime.GOOS, runtime.GOARCH, "demo", "cef"},
		{"chrome", runtime.GOOS, runtime.GOARCH, "demo", "chrome"},
		{"webview2", runtime.GOOS, runtime.GOARCH, "demo", ""},
		{"cef", "windows", runtime.GOARCH, "demo", ""},
		{"cef", runtime.GOOS, runtime.GOARCH, "other", ""},
	} {
		data := fmt.Sprintf(`{"backend":%q,"os":%q,"arch":%q,"executable":%q}`, sample.backend, sample.goos, sample.arch, sample.name)
		if err := os.WriteFile(manifest, []byte(data), 0644); err != nil {
			t.Fatal(err)
		}
		if got := readPackagedBackend(exe, runtime.GOOS, runtime.GOARCH); got != sample.want {
			t.Fatalf("%+v: got %q", sample, got)
		}
	}
}

// Opt-in smoke test requires an installed host and a real graphical session.
func TestExternalWindowSmoke(t *testing.T) {
	for _, kind := range []string{"chrome", "cef"} {
		t.Run(kind, func(t *testing.T) {
			if os.Getenv("LINEAR_TEST_"+strings.ToUpper(kind)) != "1" {
				t.Skip("set LINEAR_TEST_" + strings.ToUpper(kind) + "=1 in a graphical session")
			}
			var backend WindowBackend = ChromeAppMode()
			if kind == "cef" {
				backend = CEF()
			}
			t.Setenv("LINEAR_DEV_ASSETS", "")
			app := New(&Options{Assets: testAssets(), Backend: backend, DataPath: t.TempDir()})
			defer app.Close()
			w, err := app.NewWindow(WindowOptions{Title: "Linear process smoke", Width: 430, Height: 300})
			if err != nil {
				t.Fatal(err)
			}
			done := make(chan error, 1)
			go func() { done <- app.Run() }()
			select {
			case <-w.pageLoaded:
			case err := <-done:
				t.Fatalf("window startup failed: %v", err)
			case <-time.After(25 * time.Second):
				t.Fatal("window HTTP handshake timed out")
			}
			w.Close()
			select {
			case err := <-done:
				if err != nil {
					t.Fatal(err)
				}
			case <-time.After(8 * time.Second):
				t.Fatal("window close timed out")
			}
		})
	}
}

func TestUnixProcessLifecycle(t *testing.T) {
	root := t.TempDir()
	exe := filepath.Join(root, "fake-browser")
	if err := os.WriteFile(exe, []byte("#!/bin/sh\nexec sleep 30\n"), 0755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("LINEAR_CHROME_EXECUTABLE", exe)
	if got, err := FindChrome(); err != nil || got != exe {
		t.Fatalf("%s %v", got, err)
	}
	t.Setenv("LINEAR_CEF_EXECUTABLE", exe)
	if got, err := FindCEF(); err != nil || got != exe {
		t.Fatalf("%s %v", got, err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	page := make(chan struct{})
	ctx = context.WithValue(ctx, windowReadyKey{}, (<-chan struct{})(page))
	ready := make(chan WindowHandle, 1)
	done := make(chan error, 1)
	go func() {
		done <- ChromeAppMode(ChromeOptions{StartupTimeout: time.Second * 5}).Run(ctx, WindowOptions{Width: 800, Height: 600, DataPath: root}, "http://localhost/", false, func(h WindowHandle) { ready <- h })
	}()
	select {
	case <-ready:
		t.Fatal("ready before HTTP connection")
	case <-time.After(50 * time.Millisecond):
	}
	close(page)
	select {
	case h := <-ready:
		if _, err := h.(WindowController).Control(ctx, protocol.WindowCommand{Action: "state"}); !errors.Is(err, ErrWindowUnsupported) {
			t.Fatal(err)
		}
		h.Close()
		h.Close()
	case err := <-done:
		t.Fatal(err)
	case <-time.After(5 * time.Second):
		t.Fatal("startup timed out")
	}
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("close timed out")
	}
	entries, err := os.ReadDir(root)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), "linear-chrome-") {
			t.Fatal("profile leaked")
		}
	}
}

func TestUnixProcessStartupFailure(t *testing.T) {
	root := t.TempDir()
	exe := filepath.Join(root, "fake-cef")
	if err := os.WriteFile(exe, []byte("#!/bin/sh\nexit 5\n"), 0755); err != nil {
		t.Fatal(err)
	}
	page := make(chan struct{})
	ctx := context.WithValue(context.Background(), windowReadyKey{}, (<-chan struct{})(page))
	backend := CEF(CEFOptions{Executable: exe, StartupTimeout: time.Second})
	if err := backend.Run(ctx, WindowOptions{}, "http://localhost/", false, func(WindowHandle) { t.Fatal("unexpected ready") }); err == nil || !strings.Contains(err.Error(), "exited before") {
		t.Fatal(err)
	}
	if err := backend.Run(ctx, WindowOptions{Transparent: true}, "http://localhost/", false, func(WindowHandle) {}); !errors.Is(err, ErrWindowUnsupported) {
		t.Fatal(err)
	}
}
