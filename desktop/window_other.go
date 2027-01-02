//go:build !windows && !linux && !darwin && !js

package desktop

import (
	"context"
	"errors"
)

type unsupportedBackend struct{}

func defaultBackend() WindowBackend { return unsupportedBackend{} }
func PackagedBackend() string       { return "" }
func WebView2() WindowBackend       { return unsupportedBackend{} }
func (unsupportedBackend) Run(context.Context, WindowOptions, string, bool, func(WindowHandle)) error {
	return errors.New("linear: no default desktop window backend for this OS; use Windows WebView2 or supply Options.Backend")
}
