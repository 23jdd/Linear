//go:build js && wasm

package ui

import (
	"fmt"
	"syscall/js"
)

// Notification exposes browser system notifications, not in-app Toasts. It
// never requests permission automatically; request it from an explicit gesture.
var Notification NotificationService

type NotificationService struct{}

type NotificationPermission string

const (
	NotificationDefault NotificationPermission = "default"
	NotificationGranted NotificationPermission = "granted"
	NotificationDenied  NotificationPermission = "denied"
)

// NotificationOptions configures a system notification.
type NotificationOptions struct {
	Body, Icon, Tag string
	Silent          bool
}

// NotificationHandle can close a notification created by Show.
type NotificationHandle struct{ value js.Value }

func (NotificationService) Supported() bool {
	return js.Global().Get("Notification").Type() == js.TypeFunction
}

func (n NotificationService) Permission() NotificationPermission {
	if !n.Supported() {
		return NotificationDenied
	}
	return NotificationPermission(js.Global().Get("Notification").Get("permission").String())
}

// RequestPermission starts the browser permission prompt synchronously; the
// callback receives the resulting permission or an API error asynchronously.
func (n NotificationService) RequestPermission(fn func(NotificationPermission, error)) {
	if fn == nil {
		return
	}
	if !n.Supported() {
		fn(NotificationDenied, fmt.Errorf("notifications are not available"))
		return
	}
	p, err := jsOperation(func() js.Value { return js.Global().Get("Notification").Call("requestPermission") })
	if err != nil {
		fn(NotificationDenied, err)
		return
	}
	pending := pickerPromise(p)
	go func() {
		r := <-pending
		if r.err != nil {
			fn(n.Permission(), r.err)
		} else {
			fn(NotificationPermission(r.value.String()), nil)
		}
	}()
}

// Show displays a notification if permission has already been granted.
// Browsers that require a service worker may reject this page-level API.
func (n NotificationService) Show(title string, options ...NotificationOptions) (*NotificationHandle, error) {
	if n.Permission() != NotificationGranted {
		return nil, fmt.Errorf("notification permission is not granted")
	}
	o := NotificationOptions{}
	if len(options) != 0 {
		o = options[0]
	}
	v, err := jsOperation(func() js.Value {
		return js.Global().Get("Notification").New(title, map[string]any{"body": o.Body, "icon": o.Icon, "tag": o.Tag, "silent": o.Silent})
	})
	if err != nil {
		return nil, err
	}
	return &NotificationHandle{value: v}, nil
}

// Close dismisses the notification. Repeated calls are harmless.
func (h *NotificationHandle) Close() error {
	if h == nil || h.value.IsUndefined() || h.value.IsNull() {
		return nil
	}
	_, err := jsOperation(func() js.Value { return h.value.Call("close") })
	if err == nil {
		h.value = js.Undefined()
	}
	return err
}
