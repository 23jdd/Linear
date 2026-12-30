//go:build js && wasm

package ui

import (
	"encoding/base64"
	"github.com/23jdd/dom"
)

type ImageFit = dom.ObjectFitMode

const (
	FitCover     = dom.ObjectCover
	FitContain   = dom.ObjectContain
	FitFill      = dom.ObjectFill
	FitNone      = dom.ObjectNone
	FitScaleDown = dom.ObjectScaleDown
)

type ImageFormat uint8

const (
	ImagePNG ImageFormat = iota
	ImageJPEG
	ImageGIF
	ImageWebP
	ImageSVG
	ImageICO
)

type ImageInfo struct{ Width, Height int }
type ImageWidget struct{ *Widget[*ImageWidget] }

func Image(source string) *ImageWidget {
	w := &ImageWidget{}
	w.Widget = widget(dom.Image().Class("lu-image").Attr("alt", "").ObjectContain(), w)
	if source != "" {
		w.SetSource(source)
	}
	return w
}
func ImageBytes(format ImageFormat, data []byte) *ImageWidget {
	return Image("").SetBytes(format, data)
}
func (w *ImageWidget) SetSource(source string) *ImageWidget {
	if source == "" {
		w.node.RemoveAttr("src")
	} else {
		w.node.Src(source)
	}
	return w
}
func (w *ImageWidget) Source() string { v, _ := w.node.GetAttr("src"); return v }
func (w *ImageWidget) SetBytes(format ImageFormat, data []byte) *ImageWidget {
	if len(data) == 0 {
		return w.SetSource("")
	}
	return w.SetSource(imageDataURL(format, data))
}

func imageMIME(format ImageFormat) string {
	types := [...]string{"image/png", "image/jpeg", "image/gif", "image/webp", "image/svg+xml", "image/x-icon"}
	if int(format) >= len(types) {
		panic("ui: invalid image format")
	}
	return types[format]
}

func imageDataURL(format ImageFormat, data []byte) string {
	return "data:" + imageMIME(format) + ";base64," + base64.StdEncoding.EncodeToString(data)
}
func (w *ImageWidget) Alt(text string) *ImageWidget  { w.node.Attr("alt", text); return w }
func (w *ImageWidget) Fit(fit ImageFit) *ImageWidget { w.node.ObjectFit(fit); return w }
func (w *ImageWidget) ObjectPosition(x, y DefiniteLength) *ImageWidget {
	w.node.ObjectPosition(x, y)
	return w
}
func (w *ImageWidget) Lazy(value bool) *ImageWidget {
	if value {
		w.node.Attr("loading", "lazy")
	} else {
		w.node.Attr("loading", "eager")
	}
	return w
}
func (w *ImageWidget) NaturalSize() ImageInfo {
	return ImageInfo{w.node.GetProp("naturalWidth").Int(), w.node.GetProp("naturalHeight").Int()}
}
func (w *ImageWidget) IsLoaded() bool {
	return w.node.GetProp("complete").Bool() && w.NaturalSize().Width > 0
}
func (w *ImageWidget) OnLoad(fn func(ImageInfo)) *ImageWidget {
	if fn == nil {
		w.on("load", w.node, "load", nil)
	} else {
		w.on("load", w.node, "load", func(dom.Event) { fn(w.NaturalSize()) })
	}
	return w
}
func (w *ImageWidget) OnError(fn func()) *ImageWidget {
	if fn == nil {
		w.on("error", w.node, "error", nil)
	} else {
		w.on("error", w.node, "error", func(dom.Event) { fn() })
	}
	return w
}
