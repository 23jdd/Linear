//go:build (linux || darwin) && !js

package desktop

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/23jdd/Linear/desktop/protocol"
)

type externalBackend struct {
	kind, executable string
	timeout          time.Duration
}

func processBackend(kind, exe string, timeout time.Duration) WindowBackend {
	return externalBackend{kind, exe, timeout}
}

func findExecutable(candidates ...string) (string, error) {
	for _, candidate := range candidates {
		if candidate == "" {
			continue
		}
		if runtime.GOOS == "darwin" && strings.HasSuffix(candidate, ".app") {
			candidate = filepath.Join(candidate, "Contents", "MacOS", strings.TrimSuffix(filepath.Base(candidate), ".app"))
		}
		if p, err := exec.LookPath(candidate); err == nil {
			if p, err = filepath.Abs(p); err == nil {
				return p, nil
			}
		}
	}
	return "", errors.New("executable not found")
}

// FindChrome locates Chrome, Chromium or Edge, or an explicit override.
func FindChrome() (string, error) {
	if p := os.Getenv("LINEAR_CHROME_EXECUTABLE"); p != "" {
		return findExecutable(p)
	}
	candidates := []string{"google-chrome", "google-chrome-stable", "chromium", "chromium-browser", "microsoft-edge", "microsoft-edge-stable"}
	if runtime.GOOS == "darwin" {
		home, _ := os.UserHomeDir()
		for _, dir := range []string{"/Applications", filepath.Join(home, "Applications")} {
			for _, name := range []string{"Google Chrome", "Chromium", "Microsoft Edge"} {
				candidates = append(candidates, filepath.Join(dir, name+".app"))
			}
		}
	}
	return findExecutable(candidates...)
}

// FindCEF locates a bundled or separately installed CEF host.
func FindCEF() (string, error) {
	if p := os.Getenv("LINEAR_CEF_EXECUTABLE"); p != "" {
		return findExecutable(p)
	}
	exe, _ := os.Executable()
	dir := filepath.Dir(exe)
	if runtime.GOOS == "darwin" {
		home, _ := os.UserHomeDir()
		return findExecutable(filepath.Join(dir, "cef", "cefclient.app"), filepath.Join(dir, "cefclient.app"), filepath.Join(dir, "..", "Frameworks", "cefclient.app"), "/Applications/cefclient.app", filepath.Join(home, "Applications", "cefclient.app"), "cefclient")
	}
	return findExecutable(filepath.Join(dir, "cef", "cefclient"), filepath.Join(dir, "cefclient"), "cefclient")
}

func (b externalBackend) args(o WindowOptions, url, profile string) []string {
	if b.kind == "cef" {
		args := []string{"--url=" + url, "--cache-path=" + profile, "--use-views", "--hide-controls", "--hide-top-menu"}
		if o.Frameless {
			args = append(args, "--hide-frame")
		}
		return args
	}
	return []string{"--app=" + url, "--user-data-dir=" + profile, "--no-first-run", "--no-default-browser-check", "--disable-background-mode", fmt.Sprintf("--window-size=%d,%d", o.Width, o.Height)}
}

type processHandle struct {
	closed chan struct{}
	once   sync.Once
}

// Standalone browser hosts cannot portably manipulate native window geometry
// or decorations (notably on Wayland and macOS). Never adopt by window title.
func (*processHandle) SetBounds(Bounds) {}
func (*processHandle) Show()            {}
func (*processHandle) Hide()            {}
func (h *processHandle) Close()         { h.once.Do(func() { close(h.closed) }) }
func (*processHandle) Reload()          {}
func (*processHandle) reloadViaHTTP()   {}
func (*processHandle) supportsWindowAction(action string) bool {
	return action != "bounds" && action != "show" && action != "hide"
}
func (*processHandle) Control(ctx context.Context, _ protocol.WindowCommand) (WindowState, error) {
	if err := ctx.Err(); err != nil {
		return WindowState{}, err
	}
	return WindowState{}, ErrWindowUnsupported
}

func (b externalBackend) Run(ctx context.Context, o WindowOptions, url string, debug bool, ready func(WindowHandle)) error {
	if ctx.Err() != nil {
		return nil
	}
	if o.Transparent || o.Hidden || o.AlwaysOnTop || !o.resizable() || o.MinWidth > 0 || o.MinHeight > 0 || o.MaxWidth > 0 || o.MaxHeight > 0 || (o.Frameless && b.kind == "chrome") {
		return fmt.Errorf("%w: requested native window options for %s on %s", ErrWindowUnsupported, b.kind, runtime.GOOS)
	}
	var exe string
	var err error
	if b.executable != "" {
		exe, err = findExecutable(b.executable)
	} else if b.kind == "cef" {
		exe, err = FindCEF()
	} else {
		exe, err = FindChrome()
	}
	if err != nil {
		return fmt.Errorf("linear: %s runtime not found: %w", b.kind, err)
	}
	root := o.DataPath
	if root != "" {
		root, err = filepath.Abs(root)
		if err != nil {
			return err
		}
		if err = os.MkdirAll(root, 0700); err != nil {
			return err
		}
	}
	profile, err := os.MkdirTemp(root, "linear-"+b.kind+"-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(profile)
	cmd := exec.Command(exe, b.args(o, url, profile)...)
	cmd.Dir = filepath.Dir(exe)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	if debug {
		cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	}
	if err = cmd.Start(); err != nil {
		return fmt.Errorf("linear: launch %s: %w", b.kind, err)
	}
	exited := make(chan error, 1)
	go func() { exited <- cmd.Wait() }()
	stop := func() {
		// Signal only the new process group, not the user's normal browser.
		select {
		case <-exited:
			return
		default:
		}
		_ = syscall.Kill(-cmd.Process.Pid, syscall.SIGTERM)
		select {
		case <-exited:
			return
		case <-time.After(2 * time.Second):
		}
		_ = syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
		<-exited
	}
	h := &processHandle{closed: make(chan struct{})}
	timeout := b.timeout
	if timeout <= 0 {
		timeout = 15 * time.Second
	}
	timer := time.NewTimer(timeout)
	defer timer.Stop()
	page, _ := ctx.Value(windowReadyKey{}).(<-chan struct{})
	gone, _ := ctx.Value(windowGoneKey{}).(<-chan struct{})
	// Direct WindowBackend callers have no Linear HTTP handshake; wait briefly
	// for startup failure rather than claiming native window discovery.
	var fallback <-chan time.Time
	if page == nil {
		fallback = time.After(300 * time.Millisecond)
	}
	select {
	case <-ctx.Done():
		stop()
		return nil
	case err = <-exited:
		return fmt.Errorf("linear: %s exited before loading the application: %v", b.kind, err)
	case <-timer.C:
		stop()
		return fmt.Errorf("linear: %s application startup timed out after %s", b.kind, timeout)
	case <-page:
	case <-fallback:
	}
	ready(h)
	select {
	case <-ctx.Done():
		stop()
		return nil
	case <-h.closed:
		stop()
		return nil
	case <-gone:
		stop()
		return nil
	case err = <-exited:
		if ctx.Err() != nil {
			return nil
		}
		return err
	}
}
