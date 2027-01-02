//go:build !windows && !linux && !darwin && !js

package desktopcli

import "fmt"

func checkWindowRuntime() error {
	return fmt.Errorf("default Desktop backend is currently Windows WebView2; supply a platform backend for other operating systems")
}
