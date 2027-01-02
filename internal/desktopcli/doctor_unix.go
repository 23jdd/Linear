//go:build (linux || darwin) && !js

package desktopcli

import (
	"fmt"

	"github.com/23jdd/Linear/desktop"
)

func checkWindowRuntime() error {
	chrome, chromeErr := desktop.FindChrome()
	if chromeErr == nil {
		printSuccess("Chrome App Mode: %s", chrome)
	} else {
		printWarning("Chrome App Mode: not found (default backend)")
	}
	cef, cefErr := desktop.FindCEF()
	if cefErr == nil {
		printSuccess("CEF: %s", cef)
	} else {
		printWarning("CEF: not found (optional runtime)")
	}
	if chromeErr != nil && cefErr != nil {
		return fmt.Errorf("install Chrome/Chromium or configure a CEF host")
	}
	return nil
}
