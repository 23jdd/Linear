//go:build js && wasm

package ui

import (
	"strings"
	"syscall/js"
	"testing"
)

func TestBuiltInThemes(t *testing.T) {
	old := CurrentTheme()
	defer SetTheme(old)
	defer ResetThemePalette()
	ResetThemePalette()
	button := Button("Theme preview")
	selector := ThemeSelect()
	Mount(Column(button, selector))
	backgrounds := map[Theme]string{
		Light: "#f7f8fb", Dark: "#171a22", Graphite: "#181818", Midnight: "#0e1220",
		Ocean: "#0e1c24", Forest: "#111e17", Plum: "#201725", Sand: "#f6f1e9",
		Rose: "#fcf2f4", HighContrast: "#000",
	}
	if len(AvailableThemes()) != len(backgrounds)+1 || selector.control.JSValue().Get("options").Length() != len(AvailableThemes()) {
		t.Fatal("theme list and theme selector must cover every preset")
	}
	for _, theme := range AvailableThemes() {
		t.Run(theme.Name(), func(t *testing.T) {
			SetTheme(theme)
			if CurrentTheme() != theme || selector.Value() != string(theme) {
				t.Fatalf("theme or selector mismatch: %q / %q", CurrentTheme(), selector.Value())
			}
			expected := backgrounds[theme]
			scheme := "light"
			if darkTheme(theme) {
				scheme = "dark"
			}
			if theme == System {
				if js.Global().Call("matchMedia", "(prefers-color-scheme: dark)").Get("matches").Bool() {
					scheme, expected = "dark", backgrounds[Dark]
				} else {
					expected = backgrounds[Light]
				}
			}
			if value := strings.TrimSpace(computedStyle(button, "--lu-bg")); value != expected {
				t.Fatalf("theme background = %q, want %q", value, expected)
			}
			if value := computedStyle(selector, "color-scheme"); value != scheme {
				t.Fatalf("native control scheme = %q, want %q", value, scheme)
			}
			for _, token := range []string{"--lu-primary", "--lu-primary-text", "--lu-success", "--lu-focus", "--lu-chart-1"} {
				if strings.TrimSpace(computedStyle(button, token)) == "" {
					t.Fatalf("missing theme token %s", token)
				}
			}
		})
	}
	// App callbacks (including persistence) don't disable theme switching.
	changed := ""
	selector.OnChange(func(value string) { changed = value }).SetValue(string(Sand))
	selector.control.Dispatch("change")
	if CurrentTheme() != Sand || changed != string(Sand) {
		t.Fatal("theme selection", CurrentTheme(), changed)
	}
	selector.SetValue(string(System)).control.Dispatch("change")
	if CurrentTheme() != System {
		t.Fatal("system selection")
	}
	SetTheme(Forest)
	ToggleTheme()
	if CurrentTheme() != Light {
		t.Fatal("toggle dark preset to light")
	}
	SetTheme(Rose)
	ToggleTheme()
	if CurrentTheme() != Dark {
		t.Fatal("toggle light preset to dark")
	}
	SetTheme(Theme("invalid"))
	if CurrentTheme() != System {
		t.Fatal("unknown theme must fall back to system")
	}
}

func TestThemePaletteAcrossPresets(t *testing.T) {
	old := CurrentTheme()
	defer SetTheme(old)
	defer ResetThemePalette()
	box := Box()
	Mount(box)
	SetTheme(Ocean)
	SetThemePalette(ThemePalette{Accent: RGB(0x123456)})
	for _, theme := range []Theme{Ocean, Sand, Dark, HighContrast} {
		SetTheme(theme)
		if value := strings.TrimSpace(computedStyle(box, "--lu-primary")); value != "#123456" {
			t.Fatalf("preset %s lost custom override: %q", theme, value)
		}
	}
	SetTheme(Sand)
	ResetThemePalette()
	if value := strings.TrimSpace(computedStyle(box, "--lu-primary")); value != "#93552b" {
		t.Fatalf("reset should restore active preset, got %q", value)
	}
}
