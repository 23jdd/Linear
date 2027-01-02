//go:build windows

package desktop

import "unsafe"

const defaultDPI uint32 = 96

var (
	setThreadDPIAwareness = user32.NewProc("SetThreadDpiAwarenessContext")
	getDPIForWindow       = user32.NewProc("GetDpiForWindow")
	getDPIForSystem       = user32.NewProc("GetDpiForSystem")
	monitorFromWindow     = user32.NewProc("MonitorFromWindow")
	getMonitorInfo        = user32.NewProc("GetMonitorInfoW")
)

// enterWindowDPIContext must be called on a locked OS thread. Restore its old
// context when the window/message loop exits so Go can reuse the thread safely.
func enterWindowDPIContext() func() {
	if setThreadDPIAwareness.Find() == nil {
		// PER_MONITOR_AWARE_V2 (-4), then PER_MONITOR_AWARE (-3) for older Windows.
		for _, context := range []uintptr{^uintptr(3), ^uintptr(2)} {
			if old, _, _ := setThreadDPIAwareness.Call(context); old != 0 {
				return func() { _, _, _ = setThreadDPIAwareness.Call(old) }
			}
		}
	}
	return func() {}
}

func systemDPI() uint32 {
	if getDPIForSystem.Find() == nil {
		if dpi, _, _ := getDPIForSystem.Call(); dpi != 0 {
			return uint32(dpi)
		}
	}
	return defaultDPI
}

func windowDPI(hwnd uintptr) uint32 {
	if getDPIForWindow.Find() == nil {
		if dpi, _, _ := getDPIForWindow.Call(hwnd); dpi != 0 {
			return uint32(dpi)
		}
	}
	return defaultDPI
}

// scaleWindowSize converts nonnegative sizes, rounded to the nearest integer.
// Win32 dimensions are signed 32-bit, even on 64-bit Windows.
func scaleWindowSize(size int, from, to uint32) int {
	if size <= 0 {
		return 0
	}
	if from == 0 {
		from = defaultDPI
	}
	if to == 0 {
		to = defaultDPI
	}
	const max = 1<<31 - 1
	if size > max {
		size = max
	}
	scaled := (uint64(size)*uint64(to) + uint64(from)/2) / uint64(from)
	if scaled > max {
		return max
	}
	return int(scaled)
}

func (n *nativeWindow) dpi() uint32 {
	// Chrome and CEF are separate processes; their existing native-pixel
	// contract remains unchanged. Only in-process WebView2 uses logical sizes.
	if n.external {
		return defaultDPI
	}
	return windowDPI(n.hwnd)
}

type monitorInfo struct {
	Size          uint32
	Monitor, Work winRect
	Flags         uint32
}

func windowWorkArea(hwnd uintptr) (winRect, bool) {
	monitor, _, _ := monitorFromWindow.Call(hwnd, 2) // MONITOR_DEFAULTTONEAREST
	if monitor == 0 {
		return winRect{}, false
	}
	info := monitorInfo{Size: uint32(unsafe.Sizeof(monitorInfo{}))}
	ok, _, _ := getMonitorInfo.Call(monitor, uintptr(unsafe.Pointer(&info)))
	return info.Work, ok != 0
}

func (n *nativeWindow) initialBounds(o WindowOptions) error {
	state, err := n.state()
	if err != nil {
		return err
	}
	b := n.clamp(Bounds{X: state.Bounds.X, Y: state.Bounds.Y, Width: o.Width, Height: o.Height})
	if o.Center {
		if work, ok := windowWorkArea(n.hwnd); ok {
			dpi := n.dpi()
			width := scaleWindowSize(b.Width, defaultDPI, dpi)
			height := scaleWindowSize(b.Height, defaultDPI, dpi)
			// Use signed arithmetic: a window larger than the work area should
			// start at its top-left, not underflow into another screen.
			b.X = int(work.Left) + max(0, (int(work.Right-work.Left)-width)/2)
			b.Y = int(work.Top) + max(0, (int(work.Bottom-work.Top)-height)/2)
		}
	}
	return n.bounds(b)
}
