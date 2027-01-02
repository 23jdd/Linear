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
		printError("WebView2 Runtime: %v", err)
	} else if version == "" {
		printNotice("WebView2 Runtime: not installed")
	} else {
		printSuccess("WebView2 Runtime: %s", version)
		available = true
	}
	if p, e := desktop.FindChrome(); e == nil {
		printSuccess("Chrome App Mode: %s", p)
		available = true
	} else {
		printNotice("Chrome App Mode: optional, not found")
	}
	if p, e := desktop.FindCEF(); e == nil {
		printSuccess("CEF Host: %s", p)
		available = true
	} else {
		printNotice("CEF Host: optional, not found")
	}
	if !available {
		return fmt.Errorf("no supported desktop window runtime found")
	}
	return nil
}
