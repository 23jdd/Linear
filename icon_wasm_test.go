//go:build js && wasm

package ui

import (
	"strings"
	"testing"
)

var testIconSVG = []byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24"><path fill="#6366f1" d="M3 3h18v18H3z"/></svg>`)

func TestCustomIconsAcrossComponents(t *testing.T) {
	source := imageDataURL(ImageSVG, testIconSVG)
	icon := IconBytes(ImageSVG, testIconSVG)
	if icon != IconSource(source) || IconSource("") != "" || IconBytes(ImageSVG, nil) != "" {
		t.Fatal("inconsistent icon value constructors")
	}
	// Keep the original IconName type source-compatible, including assignment.
	var legacy IconName = icon
	list := List(ListItem{Title: "First", Icon: legacy}, ListItem{Title: "Second", Icon: icon})
	components := []struct {
		name string
		view Component
	}{
		{"Button", Button("Custom").Icon(icon)},
		{"IconButton", IconButton(icon, "Custom")},
		{"Icon", Icon(icon)},
		{"EmptyState", EmptyState("Empty", "").Icon(icon)},
		{"List", list},
		{"Tree", Tree(TreeNode{Label: "Folder", Icon: icon, Children: []TreeNode{{Label: "File", Icon: icon}}})},
		{"Sidebar", Sidebar("Navigation", NavItem{Label: "Home", Icon: icon})},
		{"Dropdown", Dropdown("Actions", MenuItem{Label: "Open", Icon: icon})},
		{"ContextMenu", ContextMenu(Text("File"), MenuItem{Label: "Open", Icon: icon})},
		{"CommandPalette", CommandPalette(CommandItem{Label: "Open", Icon: icon})},
	}
	var all []Component
	for _, tc := range components {
		all = append(all, tc.view)
	}
	Mount(Box(all...))
	for _, tc := range components {
		t.Run(tc.name, func(t *testing.T) {
			node := tc.view.element()
			if !node.Matches("img.lu-icon") {
				node = node.Query("img.lu-icon")
			}
			if !node.Exists() {
				t.Fatal("custom icon not rendered")
			}
			if got, _ := node.GetAttr("src"); got != source {
				t.Fatal("incorrect custom icon source")
			}
			if got, _ := node.GetAttr("aria-hidden"); got != "true" {
				t.Fatal("decorative icon must not duplicate accessible labels")
			}
		})
	}
	images := list.node.QueryAll("img.lu-icon")
	if len(images) != 2 || images[0].JSValue().Equal(images[1].JSValue()) {
		t.Fatal("reusing an icon value must render separate image nodes")
	}
	list.SetItems(ListItem{Title: "No icon"}, ListItem{Title: "Builtin", Icon: IconPlus})
	if len(list.node.QueryAll("img.lu-icon")) != 0 || len(list.node.QueryAll("svg.lu-icon")) != 1 {
		t.Fatal("replacing list items must remove previous custom icons")
	}
}

func TestButtonCustomIconReplacement(t *testing.T) {
	button := Button("Settings").Icon(IconSettings)
	Mount(button)
	button.IconSource(imageDataURL(ImageSVG, testIconSVG))
	if button.icon.Query("svg").Exists() || !button.icon.Query("img").Exists() || button.icon.GetProp("hidden").Bool() {
		t.Fatal("custom icon did not replace the built-in icon")
	}
	button.IconBytes(ImageSVG, testIconSVG)
	img := button.icon.Query("img")
	if !img.Exists() {
		t.Fatal("embedded image missing")
	}
	if got, _ := img.GetAttr("src"); !strings.HasPrefix(got, "data:image/svg+xml;base64,") {
		t.Fatal("expected embedded SVG data URL")
	}
	button.Icon(IconPlus)
	if button.icon.Query("img").Exists() || !button.icon.Query("svg").Exists() {
		t.Fatal("built-in icon did not replace the custom icon")
	}
	button.IconBytes(ImagePNG, nil)
	if len(button.icon.ChildNodes()) != 0 || !button.icon.GetProp("hidden").Bool() {
		t.Fatal("empty custom icon must remove button icon")
	}
}
