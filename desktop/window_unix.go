//go:build (linux || darwin) && !js

package desktop

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
)

func defaultBackend() WindowBackend {
	if PackagedBackend() == "cef" {
		return CEF()
	}
	return ChromeAppMode()
}

// PackagedBackend reads the release manifest beside the native executable.
// An explicit Options.Backend always overrides this metadata.
func PackagedBackend() string {
	exe, err := os.Executable()
	if err != nil {
		return ""
	}
	return readPackagedBackend(exe, runtime.GOOS, runtime.GOARCH)
}

func readPackagedBackend(exe, goos, arch string) string {
	path := filepath.Join(filepath.Dir(exe), "linear-package.json")
	info, err := os.Lstat(path)
	if err != nil || !info.Mode().IsRegular() || info.Size() > 64<<10 {
		return ""
	}
	data, err := os.ReadFile(path)
	if err != nil || len(data) > 64<<10 {
		return ""
	}
	var manifest struct {
		Backend, OS, Arch, Executable string
	}
	if json.Unmarshal(data, &manifest) != nil || manifest.OS != goos || manifest.Arch != arch || manifest.Executable != filepath.Base(exe) {
		return ""
	}
	if manifest.Backend == "chrome" || manifest.Backend == "cef" {
		return manifest.Backend
	}
	return ""
}

type unsupportedWebView2 struct{}

func WebView2() WindowBackend { return unsupportedWebView2{} }
func (unsupportedWebView2) Run(context.Context, WindowOptions, string, bool, func(WindowHandle)) error {
	return fmt.Errorf("%w: WebView2 requires Windows; use ChromeAppMode or CEF", ErrWindowUnsupported)
}
