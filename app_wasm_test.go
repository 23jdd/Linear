//go:build js && wasm

package ui

import (
	"strings"
	"testing"

	"github.com/23jdd/dom"
)

func TestAppTitleAndIcon(t *testing.T) {
	oldTitle, oldIcon := CurrentTitle(), CurrentIcon()
	defer func() {
		SetTitle(oldTitle)
		SetIcon(oldIcon)
	}()
	SetTitle("Linear demo")
	if CurrentTitle() != "Linear demo" {
		t.Fatal("document title was not updated")
	}
	SetIcon("data:image/svg+xml,%3Csvg%20xmlns='http://www.w3.org/2000/svg'/%3E")
	if !strings.HasPrefix(CurrentIcon(), "data:image/svg+xml,") {
		t.Fatal("favicon href not set")
	}
	SetIconBytes(ImageSVG, []byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 32 32"><rect width="32" height="32" fill="blue"/></svg>`))
	if !strings.HasPrefix(CurrentIcon(), "data:image/svg+xml;base64,") {
		t.Fatal("embedded icon not set")
	}
	if n := len(dom.Head().QueryAll(appIconSelector)); n != 1 {
		t.Fatalf("expected one favicon declaration, got %d", n)
	}
	SetIcon("")
	if CurrentIcon() != "" {
		t.Fatal("favicon was not cleared")
	}
}
