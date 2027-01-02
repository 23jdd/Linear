//go:build !js

package desktop

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/23jdd/Linear/desktop/protocol"
)

type Bounds = protocol.Bounds
type ResizeEdge = protocol.ResizeEdge
type WindowState = protocol.WindowState

const (
	ResizeLeft        = protocol.ResizeLeft
	ResizeRight       = protocol.ResizeRight
	ResizeTop         = protocol.ResizeTop
	ResizeBottom      = protocol.ResizeBottom
	ResizeTopLeft     = protocol.ResizeTopLeft
	ResizeTopRight    = protocol.ResizeTopRight
	ResizeBottomLeft  = protocol.ResizeBottomLeft
	ResizeBottomRight = protocol.ResizeBottomRight
)

// Bool makes optional boolean window properties easy to specify.
func Bool(value bool) *bool { return &value }

type WindowOptions struct {
	Title string
	// WebView2 uses DPI-independent outer-window sizes (96-DPI logical pixels).
	Width, Height                       int
	Center                              bool
	Hidden                              bool
	DataPath                            string
	Frameless, Transparent, AlwaysOnTop bool
	// nil keeps the traditional resizable window default.
	Resizable *bool
	// Size constraints use the same units as Width and Height.
	MinWidth, MinHeight, MaxWidth, MaxHeight int
	// Backend overrides the app default for this window.
	Backend WindowBackend
}

func (o WindowOptions) resizable() bool { return o.Resizable == nil || *o.Resizable }

func (o WindowOptions) validate() error {
	if o.MinWidth < 0 || o.MinHeight < 0 || o.MaxWidth < 0 || o.MaxHeight < 0 ||
		(o.MaxWidth > 0 && o.MinWidth > o.MaxWidth) ||
		(o.MaxHeight > 0 && o.MinHeight > o.MaxHeight) {
		return errors.New("linear: invalid window size constraints")
	}
	return nil
}

// WindowBackend owns the native event loop. It calls ready on creation and
// returns when the window closes. Implementations must observe cancellation.
type WindowBackend interface {
	Run(ctx context.Context, options WindowOptions, url string, debug bool, ready func(WindowHandle)) error
}
type WindowHandle interface {
	SetBounds(Bounds)
	Show()
	Hide()
	Close()
	Reload()
}

// WindowController is an optional extension for native window controls.
// Backends that cannot perform a command return ErrWindowUnsupported.
type WindowController interface {
	Control(context.Context, protocol.WindowCommand) (WindowState, error)
}

var ErrWindowUnsupported = errors.New("linear: window operation unsupported by backend")
var ErrWindowNotReady = errors.New("linear: window is not ready")

type Window struct {
	app            *App
	options        WindowOptions
	ctx            context.Context
	cancel         context.CancelFunc
	mu             sync.Mutex
	handle         WindowHandle
	bounds         *Bounds
	hidden, closed bool
	started        bool
	doneOnce       sync.Once
	done           chan struct{}
	token          string
	reload         chan struct{}
	pageLoaded     chan struct{}
	pageLoadedOnce sync.Once
	pageGone       chan struct{}
	pageGoneOnce   sync.Once
	pageStreams    int
	pageGeneration uint64
	pageTimer      *time.Timer
}

type windowReadyKey struct{}
type windowGoneKey struct{}

func newWindow(a *App, o WindowOptions) *Window {
	ctx, cancel := context.WithCancel(context.Background())
	return &Window{app: a, options: o, ctx: ctx, cancel: cancel, hidden: o.Hidden, done: make(chan struct{}), reload: make(chan struct{}), pageLoaded: make(chan struct{}), pageGone: make(chan struct{})}
}

// A browser may keep running after its last app window is closed (particularly
// on macOS). Allow reconnects and hot reloads before treating the authenticated
// page's disappearance as closure. Only external Unix process backends use it.
func (w *Window) pageConnected() {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.pageStreams++
	w.pageGeneration++
	if w.pageTimer != nil {
		w.pageTimer.Stop()
		w.pageTimer = nil
	}
	w.pageLoadedOnce.Do(func() { close(w.pageLoaded) })
}

func (w *Window) pageDisconnected(grace time.Duration) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.pageStreams--
	if w.closed || w.pageStreams != 0 {
		return
	}
	w.pageGeneration++
	generation := w.pageGeneration
	w.pageTimer = time.AfterFunc(grace, func() {
		w.mu.Lock()
		defer w.mu.Unlock()
		if !w.closed && w.pageStreams == 0 && w.pageGeneration == generation {
			w.pageGoneOnce.Do(func() { close(w.pageGone) })
		}
	})
}

// Process backends without native window discovery report unsupported commands
// through RPC rather than implying that a no-op WindowHandle changed a window.
func (w *Window) checkWindowAction(action string) error {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.closed || w.handle == nil {
		return ErrWindowNotReady
	}
	if h, ok := w.handle.(interface{ supportsWindowAction(string) bool }); ok && !h.supportsWindowAction(action) {
		return ErrWindowUnsupported
	}
	return nil
}
func (w *Window) ready(h WindowHandle) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.closed {
		h.Close()
		return
	}
	w.handle = h
	if w.bounds != nil {
		h.SetBounds(*w.bounds)
	}
	if w.hidden {
		h.Hide()
	} else {
		h.Show()
	}
}
func (w *Window) finish() {
	w.mu.Lock()
	w.closed = true
	if w.pageTimer != nil {
		w.pageTimer.Stop()
		w.pageTimer = nil
	}
	w.handle = nil
	w.cancel()
	w.doneOnce.Do(func() { close(w.done) })
	w.mu.Unlock()
}
func (w *Window) SetBounds(b Bounds) {
	if b.Width <= 0 || b.Height <= 0 {
		return
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	w.bounds = &b
	if w.handle != nil {
		w.handle.SetBounds(b)
	}
}
func (w *Window) Show() {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.hidden = false
	if w.handle != nil {
		w.handle.Show()
	}
}
func (w *Window) Hide() {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.hidden = true
	if w.handle != nil {
		w.handle.Hide()
	}
}
func (w *Window) Close() {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.closed {
		return
	}
	w.closed = true
	if w.pageTimer != nil {
		w.pageTimer.Stop()
		w.pageTimer = nil
	}
	w.cancel()
	if !w.started {
		w.doneOnce.Do(func() { close(w.done) })
	}
	if w.handle != nil {
		w.handle.Close()
	}
}
func (w *Window) Reload() {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.handle != nil {
		if _, ok := w.handle.(interface{ reloadViaHTTP() }); ok {
			close(w.reload)
			w.reload = make(chan struct{})
		} else {
			w.handle.Reload()
		}
	}
}
func (w *Window) Done() <-chan struct{} { return w.done }

func (w *Window) control(ctx context.Context, command protocol.WindowCommand) (WindowState, error) {
	w.mu.Lock()
	h, closed := w.handle, w.closed
	w.mu.Unlock()
	if closed || h == nil {
		return WindowState{}, ErrWindowNotReady
	}
	controller, ok := h.(WindowController)
	if !ok {
		return WindowState{}, ErrWindowUnsupported
	}
	return controller.Control(ctx, command)
}

func (w *Window) command(c protocol.WindowCommand) error {
	_, err := w.control(w.ctx, c)
	return err
}
func (w *Window) Minimize() error { return w.command(protocol.WindowCommand{Action: "minimize"}) }
func (w *Window) Maximize() error { return w.command(protocol.WindowCommand{Action: "maximize"}) }
func (w *Window) Restore() error  { return w.command(protocol.WindowCommand{Action: "restore"}) }
func (w *Window) SetTitle(title string) error {
	return w.command(protocol.WindowCommand{Action: "title", Title: title})
}
func (w *Window) SetFrameless(enabled bool) error {
	return w.command(protocol.WindowCommand{Action: "frameless", Enabled: enabled})
}
func (w *Window) SetResizable(enabled bool) error {
	return w.command(protocol.WindowCommand{Action: "resizable", Enabled: enabled})
}
func (w *Window) SetAlwaysOnTop(enabled bool) error {
	return w.command(protocol.WindowCommand{Action: "topmost", Enabled: enabled})
}
func (w *Window) StartDrag() error { return w.command(protocol.WindowCommand{Action: "drag"}) }
func (w *Window) StartResize(edge ResizeEdge) error {
	return w.command(protocol.WindowCommand{Action: "resize", Edge: edge})
}
func (w *Window) State() (WindowState, error) {
	return w.control(w.ctx, protocol.WindowCommand{Action: "state"})
}
func (w *Window) IsMaximized() (bool, error) { state, err := w.State(); return state.Maximized, err }
