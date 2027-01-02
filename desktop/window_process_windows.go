//go:build windows

package desktop

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"sync"
	"time"
	"unsafe"

	"github.com/23jdd/Linear/desktop/protocol"
	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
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
		p, err := exec.LookPath(candidate)
		if err != nil {
			continue
		}
		p, err = filepath.Abs(p)
		if err == nil {
			return p, nil
		}
	}
	return "", errors.New("executable not found")
}

// FindChrome finds an installed Google Chrome executable or an explicit override.
func FindChrome() (string, error) {
	if p := os.Getenv("LINEAR_CHROME_EXECUTABLE"); p != "" {
		return findExecutable(p)
	}
	candidates := []string{"chrome.exe", "chromium.exe"}
	for _, root := range []registry.Key{registry.CURRENT_USER, registry.LOCAL_MACHINE} {
		if k, err := registry.OpenKey(root, `SOFTWARE\Microsoft\Windows\CurrentVersion\App Paths\chrome.exe`, registry.QUERY_VALUE); err == nil {
			p, _, _ := k.GetStringValue("")
			_ = k.Close()
			candidates = append(candidates, p)
		}
	}
	for _, env := range []string{"ProgramFiles", "ProgramFiles(x86)", "LOCALAPPDATA"} {
		if dir := os.Getenv(env); dir != "" {
			candidates = append(candidates, filepath.Join(dir, "Google", "Chrome", "Application", "chrome.exe"))
		}
	}
	return findExecutable(candidates...)
}

// FindCEF locates an explicitly installed cefclient distribution.
func FindCEF() (string, error) {
	if p := os.Getenv("LINEAR_CEF_EXECUTABLE"); p != "" {
		return findExecutable(p)
	}
	exe, _ := os.Executable()
	dir := filepath.Dir(exe)
	return findExecutable(filepath.Join(dir, "cef", "cefclient.exe"), filepath.Join(dir, "cefclient.exe"), "cefclient.exe")
}

func (b externalBackend) resolve() (string, error) {
	if b.executable != "" {
		return findExecutable(b.executable)
	}
	if b.kind == "cef" {
		return FindCEF()
	}
	return FindChrome()
}

func (b externalBackend) args(o WindowOptions, url, profile string) []string {
	if b.kind == "cef" {
		args := []string{"--url=" + url, "--cache-path=" + profile, "--use-views", "--hide-controls", "--hide-top-menu"}
		if o.Frameless {
			args = append(args, "--hide-frame")
		}
		return args
	}
	return []string{"--app=" + url, "--user-data-dir=" + profile, "--no-first-run", "--no-default-browser-check", "--disable-background-mode", "--window-size=" + strconv.Itoa(o.Width) + "," + strconv.Itoa(o.Height)}
}

var (
	enumWindows              = user32.NewProc("EnumWindows")
	getWindowThreadProcessID = user32.NewProc("GetWindowThreadProcessId")
	getWindow                = user32.NewProc("GetWindow")
	getClassName             = user32.NewProc("GetClassNameW")
)

// Only a visible, unowned top-level window belonging to the exact launched PID
// may be adopted. Never match by title or close unrelated browser windows.
type findWindowInfo struct {
	pid  uint32
	hwnd uintptr
}

var findWindowProc = windows.NewCallback(func(hwnd, lParam uintptr) uintptr {
	info := (*findWindowInfo)(unsafe.Pointer(lParam))
	var pid uint32
	_, _, _ = getWindowThreadProcessID.Call(hwnd, uintptr(unsafe.Pointer(&pid)))
	if pid != info.pid {
		return 1
	}
	if visible, _, _ := isWindowVisible.Call(hwnd); visible == 0 {
		return 1
	}
	if owner, _, _ := getWindow.Call(hwnd, 4); owner != 0 {
		return 1
	} // GW_OWNER
	var class [256]uint16
	_, _, _ = getClassName.Call(hwnd, uintptr(unsafe.Pointer(&class[0])), uintptr(len(class)))
	if windows.UTF16ToString(class[:]) == "#32770" {
		return 1
	}
	var rect winRect
	_, _, _ = getWindowRect.Call(hwnd, uintptr(unsafe.Pointer(&rect)))
	if rect.Right-rect.Left < 100 || rect.Bottom-rect.Top < 80 {
		return 1
	}
	info.hwnd = hwnd
	return 0
})

func findProcessWindow(pid int) uintptr {
	info := findWindowInfo{pid: uint32(pid)}
	_, _, _ = enumWindows.Call(findWindowProc, uintptr(unsafe.Pointer(&info)))
	return info.hwnd
}

type processHandle struct {
	mu     sync.Mutex
	native nativeWindow
	close  sync.Once
}

func (h *processHandle) SetBounds(b Bounds) { h.mu.Lock(); defer h.mu.Unlock(); _ = h.native.bounds(b) }
func (h *processHandle) Show()              { h.mu.Lock(); defer h.mu.Unlock(); h.native.show(5) }
func (h *processHandle) Hide()              { h.mu.Lock(); defer h.mu.Unlock(); h.native.show(0) }
func (h *processHandle) Close() {
	h.close.Do(func() {
		if h.native.exists() {
			_, _, _ = postMessage.Call(h.native.hwnd, 0x0010, 0, 0)
		}
	})
}
func (h *processHandle) Reload() {
	if !h.native.exists() {
		return
	}
	// F5 is a fallback for direct WindowHandle users; App.Window.Reload uses
	// the per-window HTTP event, which works even if the page is not focused.
	_, _, _ = postMessage.Call(h.native.hwnd, 0x0100, 0x74, 0)
	_, _, _ = postMessage.Call(h.native.hwnd, 0x0101, 0x74, 0)
}
func (*processHandle) reloadViaHTTP() {}
func (h *processHandle) Control(ctx context.Context, c protocol.WindowCommand) (WindowState, error) {
	if err := ctx.Err(); err != nil {
		return WindowState{}, err
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.native.control(c)
}

// The job object is scoped to the process we started. Closing it also stops
// Chromium helper processes assigned to the job, never a normal browser profile.
func processJob(pid int) (windows.Handle, error) {
	job, err := windows.CreateJobObject(nil, nil)
	if err != nil {
		return 0, err
	}
	info := windows.JOBOBJECT_EXTENDED_LIMIT_INFORMATION{}
	info.BasicLimitInformation.LimitFlags = windows.JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE
	if _, err = windows.SetInformationJobObject(job, windows.JobObjectExtendedLimitInformation, uintptr(unsafe.Pointer(&info)), uint32(unsafe.Sizeof(info))); err != nil {
		_ = windows.CloseHandle(job)
		return 0, err
	}
	process, err := windows.OpenProcess(windows.PROCESS_SET_QUOTA|windows.PROCESS_TERMINATE, false, uint32(pid))
	if err != nil {
		_ = windows.CloseHandle(job)
		return 0, err
	}
	defer windows.CloseHandle(process)
	if err = windows.AssignProcessToJobObject(job, process); err != nil {
		_ = windows.CloseHandle(job)
		return 0, err
	}
	return job, nil
}

func cleanupProcessProfile(path string, debug bool) {
	// Chromium profiles can contain thousands of files. Do not hold the
	// application's window/server lifecycle hostage to slow disk cleanup.
	done := make(chan error, 1)
	go func() { done <- os.RemoveAll(path) }()
	select {
	case err := <-done:
		if err != nil && debug {
			fmt.Fprintln(os.Stderr, "linear: browser profile cleanup:", err)
		}
	case <-time.After(time.Second):
		if debug {
			fmt.Fprintln(os.Stderr, "linear: browser profile cleanup continuing in background:", path)
		}
	}
}

func (b externalBackend) Run(ctx context.Context, o WindowOptions, url string, debug bool, ready func(WindowHandle)) (runErr error) {
	if ctx.Err() != nil {
		return nil
	}
	if o.Transparent {
		return fmt.Errorf("%w: %s per-pixel transparency", ErrWindowUnsupported, b.kind)
	}
	if o.MinWidth > 0 || o.MinHeight > 0 || o.MaxWidth > 0 || o.MaxHeight > 0 {
		return fmt.Errorf("%w: interactive size limits require an in-process window", ErrWindowUnsupported)
	}
	exe, err := b.resolve()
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
	// A separate profile per process prevents Chrome from forwarding the URL
	// to an already running browser and prevents sharing personal cookies.
	profile, err := os.MkdirTemp(root, "linear-"+b.kind+"-")
	if err != nil {
		return err
	}
	profileSafeToRemove := true
	defer func() {
		if profileSafeToRemove {
			cleanupProcessProfile(profile, debug)
		}
	}()
	cmd := exec.Command(exe, b.args(o, url, profile)...)
	// CEF runtime resources reside next to its host executable.
	cmd.Dir = filepath.Dir(exe)
	if debug {
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
	}
	if err = cmd.Start(); err != nil {
		return fmt.Errorf("linear: launch %s: %w", b.kind, err)
	}
	job, jobErr := processJob(cmd.Process.Pid)
	if jobErr != nil && debug {
		fmt.Fprintln(os.Stderr, "linear: browser job object unavailable:", jobErr)
	}
	exited := make(chan struct{})
	var waitErr error
	go func() { waitErr = cmd.Wait(); close(exited) }()
	var h *processHandle
	defer func() {
		if h != nil {
			h.Close()
		}
		select {
		case <-exited:
		case <-time.After(2 * time.Second):
			if job != 0 {
				_ = windows.CloseHandle(job)
				job = 0
			}
			killErr := cmd.Process.Kill() // only our own isolated process
			select {
			case <-exited:
			case <-time.After(2 * time.Second):
				profileSafeToRemove = false
				if runErr == nil {
					runErr = fmt.Errorf("linear: %s process did not exit after close: %v", b.kind, killErr)
				}
			}
		}
		if job != 0 {
			_ = windows.CloseHandle(job)
		}
	}()
	timeout := b.timeout
	if timeout <= 0 {
		timeout = 20 * time.Second
	}
	timer := time.NewTimer(timeout)
	defer timer.Stop()
	ticker := time.NewTicker(50 * time.Millisecond)
	defer ticker.Stop()
	for h == nil {
		select {
		case <-ctx.Done():
			return nil
		case <-exited:
			return fmt.Errorf("linear: %s exited before creating a window: %v", b.kind, waitErr)
		case <-timer.C:
			return fmt.Errorf("linear: %s startup window timeout", b.kind)
		case <-ticker.C:
			if hwnd := findProcessWindow(cmd.Process.Pid); hwnd != 0 {
				h = &processHandle{native: nativeWindow{hwnd: hwnd, external: true, pid: uint32(cmd.Process.Pid)}}
			}
		}
	}
	if err = h.native.init(o); err != nil {
		return err
	}
	state, err := h.native.state()
	if err != nil {
		return err
	}
	bounds := state.Bounds
	bounds.Width = o.Width
	bounds.Height = o.Height
	if o.Center {
		width, _, _ := getSystemMetrics.Call(0)
		height, _, _ := getSystemMetrics.Call(1)
		bounds.X = (int(width) - o.Width) / 2
		bounds.Y = (int(height) - o.Height) / 2
	}
	if err = h.native.bounds(bounds); err != nil {
		return err
	}
	if o.Title != "" {
		_, _ = h.native.control(protocol.WindowCommand{Action: "title", Title: o.Title})
	}
	ready(h)
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-exited:
			return waitErr
		case <-ticker.C:
			if !h.native.exists() {
				return nil
			}
		}
	}
}
