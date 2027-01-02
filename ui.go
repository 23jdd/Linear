// Package ui implements an imperative desktop-style Go WebAssembly toolkit.
// Widgets are created on the browser's native DOM by github.com/23jdd/dom,
// but applications use only Linear components, properties and Go callbacks.
package ui

type Variant string

const (
	Primary   Variant = "primary"
	Secondary Variant = "secondary"
	Ghost     Variant = "ghost"
	Danger    Variant = "danger"
	Outline   Variant = "outline"
)

type Size string

const (
	Small  Size = "sm"
	Medium Size = "md"
	Large  Size = "lg"
)

type Tone string

const (
	Neutral Tone = "neutral"
	Accent  Tone = "accent"
	Success Tone = "success"
	Warning Tone = "warning"
	Error   Tone = "error"
	Info    Tone = "info"
)

type Direction uint8

const (
	Horizontal Direction = iota
	Vertical
	HorizontalReverse
	VerticalReverse
)

type Alignment uint8

const (
	AlignStretch Alignment = iota
	AlignStart
	AlignCenter
	AlignEnd
	AlignBaseline
)

type Justification uint8

const (
	JustifyStart Justification = iota
	JustifyCenter
	JustifyEnd
	JustifyBetween
	JustifyAround
	JustifyEvenly
)

type Theme string

const (
	System       Theme = ""
	Light        Theme = "light"
	Dark         Theme = "dark"
	Graphite     Theme = "graphite"
	Midnight     Theme = "midnight"
	Ocean        Theme = "ocean"
	Forest       Theme = "forest"
	Plum         Theme = "plum"
	Sand         Theme = "sand"
	Rose         Theme = "rose"
	HighContrast Theme = "high-contrast"
)

// AvailableThemes returns the selectable modes, including System, in display order.
func AvailableThemes() []Theme {
	return []Theme{System, Light, Dark, Graphite, Midnight, Ocean, Forest, Plum, Sand, Rose, HighContrast}
}

// Name returns the human-readable label of a built-in theme.
func (t Theme) Name() string {
	switch t {
	case System:
		return "System"
	case Light:
		return "Light"
	case Dark:
		return "Dark"
	case Graphite:
		return "Graphite"
	case Midnight:
		return "Midnight"
	case Ocean:
		return "Ocean"
	case Forest:
		return "Forest"
	case Plum:
		return "Plum"
	case Sand:
		return "Sand"
	case Rose:
		return "Rose"
	case HighContrast:
		return "High Contrast"
	default:
		return string(t)
	}
}

func darkTheme(t Theme) bool {
	switch t {
	case Dark, Graphite, Midnight, Ocean, Forest, Plum, HighContrast:
		return true
	default:
		return false
	}
}

type InputType string

const (
	TextInput InputType = "text"
	Password  InputType = "password"
	Email     InputType = "email"
	Search    InputType = "search"
	Tel       InputType = "tel"
	URL       InputType = "url"
)

// IconName is the original named icon type. It also carries reusable custom icons.
type IconName string

// IconValue represents a built-in icon or a custom image created by IconSource
// or IconBytes. It is an alias for IconName to preserve existing Go APIs.
type IconValue = IconName

const (
	IconPlus         IconName = "plus"
	IconCheck        IconName = "check"
	IconClose        IconName = "close"
	IconChevronDown  IconName = "chevron-down"
	IconChevronRight IconName = "chevron-right"
	IconChevronLeft  IconName = "chevron-left"
	IconSearch       IconName = "search"
	IconSettings     IconName = "settings"
	IconGrid         IconName = "grid"
	IconMoon         IconName = "moon"
	IconSun          IconName = "sun"
	IconBox          IconName = "box"
	IconEdit         IconName = "edit"
	IconTrash        IconName = "trash"
	IconArrowRight   IconName = "arrow-right"
	IconInfo         IconName = "info"
	IconWarning      IconName = "warning"
	IconMore         IconName = "more"
)

func fallback[T ~string](v, def T) T {
	if v == "" {
		return def
	}
	return v
}
func clamp(v, low, high int) int { return min(max(v, low), high) }
