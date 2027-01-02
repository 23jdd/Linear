//go:build !js

package services

import (
	"errors"
	"runtime"
	"strings"
)

// StarterService runs in the native Go process, not inside the browser.
type StarterService struct{}

// Greeting is automatically mirrored into the generated WASM bindings.
type Greeting struct {
	Message      string
	Platform     string
	Architecture string
	GoVersion    string
}

func (*StarterService) Greet(name string) (Greeting, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return Greeting{}, errors.New("please enter your name")
	}
	return Greeting{
		Message:      "Hello, " + name + "!",
		Platform:     runtime.GOOS,
		Architecture: runtime.GOARCH,
		GoVersion:    runtime.Version(),
	}, nil
}
