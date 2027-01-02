//go:build windows

package desktopcli

import (
	"fmt"

	"github.com/23jdd/Linear/desktop"
	"github.com/jchv/go-webview2/webviewloader"
)

func checkWindowRuntime() error {
	available := false
	version, err := webviewloader.GetInstalledVersion()
	if err != nil {
		fmt.Println("WebView2 Runtime:", err)
	} else if version == "" {
		fmt.Println("WebView2 Runtime: not installed")
	} else {
		fmt.Println("WebView2 Runtime:", version)
		available = true
	}
	if p, e := desktop.FindChrome(); e == nil {
		fmt.Println("Chrome App Mode:", p)
		available = true
	} else {
		fmt.Println("Chrome App Mode: optional, not found")
	}
	if p, e := desktop.FindCEF(); e == nil {
		fmt.Println("CEF Host:", p)
		available = true
	} else {
		fmt.Println("CEF Host: optional, not found")
	}
	if !available {
		return fmt.Errorf("no supported desktop window runtime found")
	}
	return nil
}
