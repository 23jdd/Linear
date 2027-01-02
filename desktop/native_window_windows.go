//go:build windows

package desktop

import (
	"errors"
	"fmt"
	"sync"
	"unsafe"

	"github.com/23jdd/Linear/desktop/protocol"
	"golang.org/x/sys/windows"
)

var (
	getWindowLong        = user32.NewProc("GetWindowLongW")
	setWindowLong        = user32.NewProc("SetWindowLongW")
	setWindowText        = user32.NewProc("SetWindowTextW")
	getWindowRect        = user32.NewProc("GetWindowRect")
	isWindow             = user32.NewProc("IsWindow")
	isWindowVisible      = user32.NewProc("IsWindowVisible")
	isZoomed             = user32.NewProc("IsZoomed")
	isIconic             = user32.NewProc("IsIconic")
	postMessage          = user32.NewProc("PostMessageW")
	showWindowAsync      = user32.NewProc("ShowWindowAsync")
	releaseCapture       = user32.NewProc("ReleaseCapture")
	getCursorPos         = user32.NewProc("GetCursorPos")
	getSystemMetrics     = user32.NewProc("GetSystemMetrics")
	comctl32             = windows.NewLazySystemDLL("comctl32.dll")
	setWindowSubclass    = comctl32.NewProc("SetWindowSubclass")
	removeWindowSubclass = comctl32.NewProc("RemoveWindowSubclass")
	defSubclassProc      = comctl32.NewProc("DefSubclassProc")
	constraintWindows    sync.Map
	constraintProc       uintptr
)

func init() { constraintProc = windows.NewCallback(windowConstraintProc) }

const (
	wsCaption       = 0x00C00000
	wsThickFrame    = 0x00040000
	wsMaximizeBox   = 0x00010000
	swpNoSize       = 0x0001
	swpNoMove       = 0x0002
	swpNoZOrder     = 0x0004
	swpNoActivate   = 0x0010
	swpFrameChanged = 0x0020
)

type winPoint struct{ X, Y int32 }
type winRect struct{ Left, Top, Right, Bottom int32 }
type minMaxInfo struct{ Reserved, MaxSize, MaxPosition, MinTrackSize, MaxTrackSize winPoint }

// nativeWindow is shared by the in-process WebView2 and out-of-process Windows hosts.
// The window owner thread performs WebView2 operations. For external hosts the
// Win32 operations are best-effort: Chromium may later change its own style.
type nativeWindow struct {
	hwnd                 uintptr
	pid                  uint32 // external owner PID; protects against HWND reuse
	external             bool
	frameless, resizable bool
	options              WindowOptions
	originalStyle        uintptr
}

func windowConstraintProc(hwnd, msg, wParam, lParam, id, ref uintptr) uintptr {
	if msg == 0x02e0 && lParam != 0 { // WM_DPICHANGED
		// Windows supplies a physical rectangle adjusted for the new monitor.
		// Use it directly (no DIP conversion) so dragging stays anchored to the
		// pointer. WM_SIZE then lets go-webview2 resize its controller.
		r := *(*winRect)(unsafe.Pointer(lParam))
		ok, _, _ := setWindowPos.Call(hwnd, 0, uintptr(r.Left), uintptr(r.Top), uintptr(r.Right-r.Left), uintptr(r.Bottom-r.Top), swpNoZOrder|swpNoActivate)
		if ok != 0 {
			return 0
		}
	}
	result, _, _ := defSubclassProc.Call(hwnd, msg, wParam, lParam)
	if msg == 0x0024 && lParam != 0 { // WM_GETMINMAXINFO
		if value, ok := constraintWindows.Load(hwnd); ok {
			o := value.(WindowOptions)
			info := (*minMaxInfo)(unsafe.Pointer(lParam))
			dpi := windowDPI(hwnd)
			if o.MinWidth > 0 {
				info.MinTrackSize.X = int32(scaleWindowSize(o.MinWidth, defaultDPI, dpi))
			}
			if o.MinHeight > 0 {
				info.MinTrackSize.Y = int32(scaleWindowSize(o.MinHeight, defaultDPI, dpi))
			}
			if o.MaxWidth > 0 {
				info.MaxTrackSize.X = int32(scaleWindowSize(o.MaxWidth, defaultDPI, dpi))
			}
			if o.MaxHeight > 0 {
				info.MaxTrackSize.Y = int32(scaleWindowSize(o.MaxHeight, defaultDPI, dpi))
			}
		}
	}
	if msg == 0x0082 { // WM_NCDESTROY
		constraintWindows.Delete(hwnd)
		_, _, _ = removeWindowSubclass.Call(hwnd, constraintProc, id)
	}
	return result
}

func (n *nativeWindow) exists() bool {
	r, _, _ := isWindow.Call(n.hwnd)
	if r == 0 {
		return false
	}
	if n.external {
		var pid uint32
		_, _, _ = getWindowThreadProcessID.Call(n.hwnd, uintptr(unsafe.Pointer(&pid)))
		return pid == n.pid
	}
	return true
}

func (n *nativeWindow) init(o WindowOptions) error {
	if o.Transparent {
		return fmt.Errorf("%w: per-pixel transparent windows", ErrWindowUnsupported)
	}
	n.options = o
	n.frameless = o.Frameless
	n.resizable = o.resizable()
	n.originalStyle, _, _ = getWindowLong.Call(n.hwnd, ^uintptr(15)) // GWL_STYLE=-16
	if !n.external {
		constraintWindows.Store(n.hwnd, o)
		r, _, err := setWindowSubclass.Call(n.hwnd, constraintProc, 1, 0)
		if r == 0 {
			constraintWindows.Delete(n.hwnd)
			return fmt.Errorf("linear: install window DPI and size handler: %w", err)
		}
	}
	if err := n.applyStyle(); err != nil {
		return err
	}
	if o.AlwaysOnTop {
		if err := n.topmost(true); err != nil {
			return err
		}
	}
	return nil
}

func (n *nativeWindow) applyStyle() error {
	style, _, _ := getWindowLong.Call(n.hwnd, ^uintptr(15))
	if n.frameless {
		style &^= wsCaption
	} else {
		style = (style &^ wsCaption) | (n.originalStyle & wsCaption)
	}
	if n.resizable {
		style |= wsThickFrame | wsMaximizeBox
	} else {
		style &^= wsThickFrame | wsMaximizeBox
	}
	// SetWindowLong returns the previous style. An existing top-level window
	// has a nonzero style, so zero with last-error indicates failure.
	r, _, err := setWindowLong.Call(n.hwnd, ^uintptr(15), style)
	if r == 0 && err != windows.ERROR_SUCCESS {
		return fmt.Errorf("linear: set window style: %w", err)
	}
	r, _, err = setWindowPos.Call(n.hwnd, 0, 0, 0, 0, 0, swpNoSize|swpNoMove|swpNoZOrder|swpNoActivate|swpFrameChanged)
	if r == 0 {
		return fmt.Errorf("linear: refresh window frame: %w", err)
	}
	return nil
}

func (n *nativeWindow) clamp(b Bounds) Bounds {
	o := n.options
	if o.MinWidth > 0 && b.Width < o.MinWidth {
		b.Width = o.MinWidth
	}
	if o.MinHeight > 0 && b.Height < o.MinHeight {
		b.Height = o.MinHeight
	}
	if o.MaxWidth > 0 && b.Width > o.MaxWidth {
		b.Width = o.MaxWidth
	}
	if o.MaxHeight > 0 && b.Height > o.MaxHeight {
		b.Height = o.MaxHeight
	}
	return b
}

func (n *nativeWindow) bounds(b Bounds) error {
	if !n.exists() {
		return ErrWindowNotReady
	}
	b = n.clamp(b)
	dpi := n.dpi()
	for attempt := 0; attempt < 2; attempt++ {
		width := scaleWindowSize(b.Width, defaultDPI, dpi)
		height := scaleWindowSize(b.Height, defaultDPI, dpi)
		r, _, err := setWindowPos.Call(n.hwnd, 0, uintptr(b.X), uintptr(b.Y), uintptr(width), uintptr(height), swpNoZOrder|swpNoActivate)
		if r == 0 {
			return fmt.Errorf("linear: set window bounds: %w", err)
		}
		// An explicit SetBounds may also move the window to a monitor with a
		// different DPI. Reapply the requested size and position at that DPI.
		if next := n.dpi(); next != dpi {
			dpi = next
		} else {
			break
		}
	}
	return nil
}

func (n *nativeWindow) topmost(enabled bool) error {
	order := ^uintptr(1) // HWND_NOTOPMOST = -2
	if enabled {
		order = ^uintptr(0)
	}
	r, _, err := setWindowPos.Call(n.hwnd, order, 0, 0, 0, 0, swpNoSize|swpNoMove|swpNoActivate)
	if r == 0 {
		return fmt.Errorf("linear: set window topmost: %w", err)
	}
	return nil
}

func (n *nativeWindow) show(command uintptr) {
	if !n.exists() {
		return
	}
	if n.external {
		_, _, _ = showWindowAsync.Call(n.hwnd, command)
	} else {
		_, _, _ = showWindow.Call(n.hwnd, command)
	}
}
func (n *nativeWindow) state() (WindowState, error) {
	var r winRect
	ok, _, err := getWindowRect.Call(n.hwnd, uintptr(unsafe.Pointer(&r)))
	if ok == 0 {
		return WindowState{}, fmt.Errorf("linear: get window bounds: %w", err)
	}
	visible, _, _ := isWindowVisible.Call(n.hwnd)
	minimized, _, _ := isIconic.Call(n.hwnd)
	maximized, _, _ := isZoomed.Call(n.hwnd)
	dpi := n.dpi()
	return WindowState{Bounds: Bounds{int(r.Left), int(r.Top), scaleWindowSize(int(r.Right-r.Left), dpi, defaultDPI), scaleWindowSize(int(r.Bottom-r.Top), dpi, defaultDPI)}, Visible: visible != 0, Minimized: minimized != 0, Maximized: maximized != 0}, nil
}

func (n *nativeWindow) startDrag(edge ResizeEdge) error {
	hit := uintptr(2) // HTCAPTION
	if edge != "" {
		if !n.resizable {
			return errors.New("linear: window is not resizable")
		}
		switch edge {
		case ResizeLeft:
			hit = 10
		case ResizeRight:
			hit = 11
		case ResizeTop:
			hit = 12
		case ResizeTopLeft:
			hit = 13
		case ResizeTopRight:
			hit = 14
		case ResizeBottom:
			hit = 15
		case ResizeBottomLeft:
			hit = 16
		case ResizeBottomRight:
			hit = 17
		default:
			return errors.New("linear: invalid resize edge")
		}
	}
	var p winPoint
	_, _, _ = getCursorPos.Call(uintptr(unsafe.Pointer(&p)))
	if n.external {
		_, _, _ = postMessage.Call(n.hwnd, 0x001f, 0, 0)
	} else {
		_, _, _ = releaseCapture.Call()
	}
	pos := uintptr(uint32(uint16(p.X)) | uint32(uint16(p.Y))<<16)
	r, _, err := postMessage.Call(n.hwnd, 0x00a1, hit, pos) // WM_NCLBUTTONDOWN
	if r == 0 {
		return fmt.Errorf("linear: start window drag: %w", err)
	}
	return nil
}

func (n *nativeWindow) control(c protocol.WindowCommand) (WindowState, error) {
	if !n.exists() {
		return WindowState{}, ErrWindowNotReady
	}
	var err error
	switch c.Action {
	case "state":
		return n.state()
	case "minimize":
		n.show(6)
	case "maximize":
		if !n.resizable {
			return WindowState{}, errors.New("linear: window is not resizable")
		}
		n.show(3)
	case "restore":
		n.show(9)
	case "title":
		p, e := windows.UTF16PtrFromString(c.Title)
		if e != nil {
			return WindowState{}, e
		}
		r, _, e := setWindowText.Call(n.hwnd, uintptr(unsafe.Pointer(p)))
		if r == 0 {
			err = fmt.Errorf("linear: set title: %w", e)
		}
	case "frameless":
		n.frameless = c.Enabled
		err = n.applyStyle()
	case "resizable":
		n.resizable = c.Enabled
		err = n.applyStyle()
	case "topmost":
		err = n.topmost(c.Enabled)
	case "drag":
		err = n.startDrag("")
	case "resize":
		if c.Edge == "" {
			return WindowState{}, errors.New("linear: resize edge is required")
		}
		err = n.startDrag(c.Edge)
	default:
		err = ErrWindowUnsupported
	}
	return WindowState{}, err
}
