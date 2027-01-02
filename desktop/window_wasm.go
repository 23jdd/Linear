//go:build js && wasm

package desktop

import (
	"context"
	"errors"
	"fmt"
	"syscall/js"

	"github.com/23jdd/Linear/desktop/protocol"
	"github.com/23jdd/Linear/fetch"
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

// Window controls the native window hosting this Linear WASM instance.
// Methods send an authenticated HTTP request; call them in a goroutine from UI events.
type Window struct{ token string }

func CurrentWindow() *Window {
	token := js.Global().Get("__linearWindow")
	if token.Type() != js.TypeString {
		return &Window{}
	}
	return &Window{token: token.String()}
}

func (w *Window) Available() bool { return w != nil && len(w.token) == 64 }

func (w *Window) control(c protocol.WindowCommand) (WindowState, error) {
	if !w.Available() {
		return WindowState{}, errors.New("linear: no native desktop window")
	}
	body, err := protocol.Encode(c)
	if err != nil {
		return WindowState{}, err
	}
	resp, err := fetch.Post(protocol.WindowPath+w.token).Context(context.Background()).Header("Content-Type", protocol.ContentType).Bytes(body).Send()
	if err != nil {
		return WindowState{}, err
	}
	if !resp.OK() {
		return WindowState{}, fmt.Errorf("linear: window RPC HTTP %d", resp.Status)
	}
	data, err := resp.Bytes()
	if err != nil {
		return WindowState{}, err
	}
	var r protocol.WindowResult
	if err = protocol.Decode(data, &r); err != nil {
		return WindowState{}, err
	}
	if r.Error != "" {
		return WindowState{}, errors.New(r.Error)
	}
	return r.State, nil
}
func (w *Window) command(c protocol.WindowCommand) error { _, err := w.control(c); return err }
func (w *Window) Show() error                            { return w.command(protocol.WindowCommand{Action: "show"}) }
func (w *Window) Hide() error                            { return w.command(protocol.WindowCommand{Action: "hide"}) }
func (w *Window) Close() error                           { return w.command(protocol.WindowCommand{Action: "close"}) }
func (w *Window) Reload() error                          { return w.command(protocol.WindowCommand{Action: "reload"}) }
func (w *Window) SetBounds(b Bounds) error {
	return w.command(protocol.WindowCommand{Action: "bounds", Bounds: b})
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
	return w.control(protocol.WindowCommand{Action: "state"})
}
func (w *Window) IsMaximized() (bool, error) { state, err := w.State(); return state.Maximized, err }
