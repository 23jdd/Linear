package protocol

// WindowPath is reserved for authenticated, per-window desktop controls.
const WindowPath = "/__linear/window/"

// Bounds uses native screen pixels, not CSS pixels.
type Bounds struct{ X, Y, Width, Height int }

type ResizeEdge string

const (
	ResizeLeft        ResizeEdge = "left"
	ResizeRight       ResizeEdge = "right"
	ResizeTop         ResizeEdge = "top"
	ResizeBottom      ResizeEdge = "bottom"
	ResizeTopLeft     ResizeEdge = "top-left"
	ResizeTopRight    ResizeEdge = "top-right"
	ResizeBottomLeft  ResizeEdge = "bottom-left"
	ResizeBottomRight ResizeEdge = "bottom-right"
)

type WindowCommand struct {
	Action  string
	Title   string
	Enabled bool
	Bounds  Bounds
	Edge    ResizeEdge
}

type WindowState struct {
	Bounds                        Bounds
	Visible, Minimized, Maximized bool
}

type WindowResult struct {
	State WindowState
	Error string
}
