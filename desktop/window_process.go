//go:build !js

package desktop

import "time"

// ChromeOptions configures a dedicated Chromium app-mode process.
// Executable can also point to a compatible Microsoft Edge/Chromium binary.
type ChromeOptions struct {
	Executable     string
	StartupTimeout time.Duration
}

// CEFOptions selects a CEF distribution's cefclient executable (or a compatible
// custom CEF host accepting --url, --cache-path and the cefclient window flags).
// The runtime and executable must be deployed separately.
type CEFOptions struct {
	Executable     string
	StartupTimeout time.Duration
}

// ChromeAppMode opens the app URL using Chrome's --app option. Its browser
// profile is isolated from the user's normal browser.
func ChromeAppMode(options ...ChromeOptions) WindowBackend {
	var o ChromeOptions
	if len(options) > 0 {
		o = options[0]
	}
	return processBackend("chrome", o.Executable, o.StartupTimeout)
}

// CEF opens the app using a separate CEF host process.
func CEF(options ...CEFOptions) WindowBackend {
	var o CEFOptions
	if len(options) > 0 {
		o = options[0]
	}
	return processBackend("cef", o.Executable, o.StartupTimeout)
}
