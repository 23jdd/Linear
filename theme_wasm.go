//go:build js && wasm

package ui

import (
	"github.com/23jdd/dom"
	"strconv"
	"strings"
)

// ThemePalette contains optional color overrides for the active built-in theme
// mode. Zero Color values leave the built-in theme token unchanged. Explicit
// RGBA(0) can be used for transparent colors.
type ThemePalette struct {
	Background, Surface, SurfaceRaised, Subtle     Color
	Border, BorderStrong, Text, Muted              Color
	Accent, AccentHover, AccentSoft, AccentInk     Color
	Primary, PrimaryHover, PrimaryText             Color
	Success, SuccessSoft, Warning, WarningSoft     Color
	Error, ErrorSoft, Info, InfoSoft, Focus        Color
	ScrollbarThumb, ScrollbarTrack, ScrollbarHover Color
	FontFamilies                                   []string
	// Radius is optional: use RadiusSet to also allow square (0px) corners.
	Radius    float64
	RadiusSet bool
}

func paletteColors(p ThemePalette) map[string]Color {
	primary, hover := p.Primary, p.PrimaryHover
	if primary == (Color{}) {
		primary = p.Accent
	}
	if hover == (Color{}) {
		hover = p.AccentHover
	}
	return map[string]Color{
		"--lu-bg": p.Background, "--lu-surface": p.Surface, "--lu-surface-raised": p.SurfaceRaised, "--lu-subtle": p.Subtle,
		"--lu-border": p.Border, "--lu-border-strong": p.BorderStrong, "--lu-text": p.Text, "--lu-muted": p.Muted,
		"--lu-accent": p.Accent, "--lu-accent-hover": p.AccentHover, "--lu-accent-soft": p.AccentSoft, "--lu-accent-ink": p.AccentInk,
		"--lu-primary": primary, "--lu-primary-hover": hover, "--lu-primary-text": p.PrimaryText,
		"--lu-success": p.Success, "--lu-success-soft": p.SuccessSoft, "--lu-warning": p.Warning, "--lu-warning-soft": p.WarningSoft,
		"--lu-error": p.Error, "--lu-error-soft": p.ErrorSoft, "--lu-info": p.Info, "--lu-info-soft": p.InfoSoft, "--lu-focus": p.Focus,
		"--lu-scrollbar-thumb": p.ScrollbarThumb, "--lu-scrollbar-track": p.ScrollbarTrack, "--lu-scrollbar-hover": p.ScrollbarHover,
	}
}

// SetThemePalette replaces the application-wide overrides. SetTheme remains
// independent: switching the base mode preserves these explicit overrides.
func SetThemePalette(p ThemePalette) {
	root := dom.Query("html")
	for property, color := range paletteColors(p) {
		if color == (Color{}) {
			root.RemoveCSS(property)
		} else {
			root.UnsafeCSS(property, color.String())
		}
	}
	if p.RadiusSet || p.Radius != 0 {
		root.UnsafeCSS("--lu-radius", Px(max(0, p.Radius)).String())
	} else {
		root.RemoveCSS("--lu-radius")
	}
	if len(p.FontFamilies) > 0 {
		fonts := make([]string, 0, len(p.FontFamilies)+2)
		for _, f := range p.FontFamilies {
			if f != "" {
				fonts = append(fonts, strconv.Quote(f))
			}
		}
		fonts = append(fonts, "system-ui", "sans-serif")
		root.UnsafeCSS("--lu-font", strings.Join(fonts, ", "))
	} else {
		root.RemoveCSS("--lu-font")
	}
}
func ResetThemePalette() { SetThemePalette(ThemePalette{}) }

// ThemeSelect creates a native selection control with all built-in themes and
// System. Changing the selection updates the application-wide theme.
func ThemeSelect() *SelectWidget {
	options := make([]Option, 0, len(AvailableThemes()))
	for _, theme := range AvailableThemes() {
		options = append(options, Option{Value: string(theme), Label: theme.Name()})
	}
	w := Select("", options...).SetValue(string(CurrentTheme()))
	w.on("theme:change", w.control, "change", func(dom.Event) { SetTheme(Theme(w.Value())) })
	w.control.Attr("data-linear-theme-select", "").Attr("aria-label", "Theme")
	return w
}
