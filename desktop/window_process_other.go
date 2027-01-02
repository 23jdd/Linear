//go:build !windows && !linux && !darwin && !js

package desktop

import (
	"context"
	"fmt"
	"time"
)

type unsupportedProcessBackend string

func processBackend(kind, exe string, timeout time.Duration) WindowBackend {
	return unsupportedProcessBackend(kind)
}
func (b unsupportedProcessBackend) Run(context.Context, WindowOptions, string, bool, func(WindowHandle)) error {
	return fmt.Errorf("%w: %s native process backend currently requires Windows", ErrWindowUnsupported, b)
}

func FindChrome() (string, error) { return "", ErrWindowUnsupported }
func FindCEF() (string, error)    { return "", ErrWindowUnsupported }
