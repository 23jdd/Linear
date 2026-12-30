//go:build js && wasm

package ui

import (
	"syscall/js"

	"github.com/23jdd/dom"
)

const appIconID = "linear-app-icon"
const appIconSelector = `link[rel~="icon" i]`

// CurrentTitle returns the current browser document title.
func CurrentTitle() string {
	return js.Global().Get("document").Get("title").String()
}

// SetIcon changes the browser tab icon (favicon) using a browser-accessible
// URL or data URL. An empty source removes the favicon declarations.
func SetIcon(source string) {
	setAppIcon(source, "")
}

// SetIconBytes embeds the favicon directly from Go bytes. ImagePNG, ImageSVG
// and ImageICO are particularly suitable for favicon resources.
func SetIconBytes(format ImageFormat, data []byte) {
	if len(data) == 0 {
		SetIcon("")
		return
	}
	setAppIcon(imageDataURL(format, data), imageMIME(format))
}

// CurrentIcon returns the favicon href, or an empty string if none is declared.
func CurrentIcon() string {
	icon := dom.Head().Query(appIconSelector)
	if !icon.Exists() {
		return ""
	}
	href, _ := icon.GetAttr("href")
	return href
}

func setAppIcon(source, mediaType string) {
	head := dom.Head()
	// Remove other favicon candidates so the browser cannot select a stale
	// size/type-specific icon. Apple touch icons and other links are untouched.
	for _, icon := range head.QueryAll(appIconSelector) {
		icon.Remove()
	}
	if source == "" {
		return
	}
	icon := dom.Create("link").Id(appIconID).Attr("rel", "icon").Attr("href", source)
	if mediaType != "" {
		icon.Attr("type", mediaType)
	}
	head.Children(icon)
}
