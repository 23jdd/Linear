//go:build js && wasm

package ui

import (
	"fmt"
	"syscall/js"

	"github.com/23jdd/dom"
)

// MediaPreload is a browser loading hint, not a guarantee.
type MediaPreload string

const (
	PreloadNone     MediaPreload = "none"
	PreloadMetadata MediaPreload = "metadata"
	PreloadAuto     MediaPreload = "auto"
)

type VideoFormat string

const (
	VideoMP4  VideoFormat = "video/mp4"
	VideoWebM VideoFormat = "video/webm"
	VideoOGG  VideoFormat = "video/ogg"
)

type AudioFormat string

const (
	AudioMP3  AudioFormat = "audio/mpeg"
	AudioWAV  AudioFormat = "audio/wav"
	AudioOGG  AudioFormat = "audio/ogg"
	AudioAAC  AudioFormat = "audio/aac"
	AudioM4A  AudioFormat = "audio/mp4"
	AudioWebM AudioFormat = "audio/webm"
	AudioFLAC AudioFormat = "audio/flac"
)

// MediaInfo describes the loaded track. Audio has zero Width and Height.
// Duration is in seconds, NaN before metadata, or +Inf for live media.
type MediaInfo struct {
	Duration      float64
	Width, Height int
}

// MediaError describes a native HTMLMediaElement playback or loading error.
type MediaError struct {
	Code    int
	Message string
}

func (e MediaError) Error() string { return fmt.Sprintf("media error %d: %s", e.Code, e.Message) }

// MediaWidget provides shared, chainable controls for AudioWidget and
// VideoWidget; methods return the originating concrete widget type.
type MediaWidget[T any] struct {
	*Widget[T]
	failed func(error)
}
type VideoWidget struct{ *MediaWidget[*VideoWidget] }
type AudioWidget struct{ *MediaWidget[*AudioWidget] }

const mediaOwnedURL = "data-linear-media-url"

func newMedia[T any](tag string, self T) *MediaWidget[T] {
	node := dom.Create(tag).Class("lu-media", "lu-"+tag).Prop("controls", true).Attr("preload", string(PreloadMetadata))
	return &MediaWidget[T]{Widget: widget(node, self)}
}

// Video creates a native video element with visible playback controls.
// A source may be a browser-accessible URL or an empty string.
func Video(source string) *VideoWidget {
	w := &VideoWidget{}
	w.MediaWidget = newMedia("video", w)
	w.node.Prop("playsInline", true).ObjectContain()
	return w.SetSource(source)
}

// Audio creates a native audio player with visible playback controls.
func Audio(source string) *AudioWidget {
	w := &AudioWidget{}
	w.MediaWidget = newMedia("audio", w)
	return w.SetSource(source)
}

func VideoBytes(format VideoFormat, data []byte) *VideoWidget {
	return Video("").SetBytes(format, data)
}
func AudioBytes(format AudioFormat, data []byte) *AudioWidget {
	return Audio("").SetBytes(format, data)
}

func (w *VideoWidget) SetBytes(format VideoFormat, data []byte) *VideoWidget {
	switch format {
	case VideoMP4, VideoWebM, VideoOGG:
	default:
		panic("ui: invalid video format")
	}
	w.MediaWidget.setBytes(string(format), data)
	return w
}
func (w *AudioWidget) SetBytes(format AudioFormat, data []byte) *AudioWidget {
	switch format {
	case AudioMP3, AudioWAV, AudioOGG, AudioAAC, AudioM4A, AudioWebM, AudioFLAC:
	default:
		panic("ui: invalid audio format")
	}
	w.MediaWidget.setBytes(string(format), data)
	return w
}

func (w *MediaWidget[T]) setBytes(mime string, data []byte) {
	if len(data) == 0 {
		w.SetSource("")
		return
	}
	// Blob URLs avoid converting large binary media into Base64 strings.
	blob, err := jsOperation(func() js.Value {
		arr := js.Global().Get("Uint8Array").New(len(data))
		js.CopyBytesToJS(arr, data)
		return js.Global().Get("Blob").New([]any{arr}, map[string]any{"type": mime})
	})
	if err == nil {
		err = w.setBlob(blob)
	}
	if err != nil {
		w.report(err)
	}
}

func (w *MediaWidget[T]) setBlob(blob js.Value) error {
	value, err := jsOperation(func() js.Value { return js.Global().Get("URL").Call("createObjectURL", blob) })
	if err != nil {
		return err
	}
	w.SetSource(value.String())
	w.node.Attr(mediaOwnedURL, value.String())
	return nil
}

// SetFile loads a browser-selected local file directly, without uploading it
// or copying it into Go memory. The library owns and revokes its Blob URL.
func (w *MediaWidget[T]) SetFile(file File) error {
	if file.value.IsUndefined() || file.value.IsNull() {
		return fmt.Errorf("invalid media file")
	}
	return w.setBlob(file.value)
}

func (w *MediaWidget[T]) Source() string { v, _ := w.node.GetAttr("src"); return v }

// SetSource replaces the current source and stops the old playback. Passing
// an empty string clears the source. Caller-created URLs remain caller-owned.
func (w *MediaWidget[T]) SetSource(source string) T {
	n := w.node.JSValue()
	if source == w.Source() && n.Get("srcObject").IsNull() {
		return w.self
	}
	releaseMediaSource(w.node)
	if source != "" {
		w.node.Attr("src", source)
	}
	n.Call("load")
	return w.self
}

func releaseMediaSource(node dom.Element) {
	n := node.JSValue()
	_, _ = jsOperation(func() js.Value { return n.Call("pause") })
	n.Set("srcObject", js.Null())
	node.RemoveAttr("src")
	if url, ok := node.GetAttr(mediaOwnedURL); ok {
		_, _ = jsOperation(func() js.Value { return js.Global().Get("URL").Call("revokeObjectURL", url) })
		node.RemoveAttr(mediaOwnedURL)
	}
}

// stopMediaTree is part of the toolkit's subtree disposal path; replacing
// content releases owned resources, but Detach and retained dock/tab panels
// deliberately do not destroy their media sources.
func stopMediaTree(root dom.Element, includeSelf bool, keep ...dom.Element) {
	if !root.Exists() || root.JSValue().Get("querySelectorAll").Type() != js.TypeFunction {
		return
	}
	stop := func(node dom.Element) {
		for _, item := range keep {
			if item.Contains(node) {
				return
			}
		}
		releaseMediaSource(node)
		_, _ = jsOperation(func() js.Value { return node.JSValue().Call("load") })
	}
	if includeSelf && root.JSValue().Get("matches").Type() == js.TypeFunction && root.Matches("video.lu-media,audio.lu-media") {
		stop(root)
	}
	for _, node := range root.QueryAll("video.lu-media,audio.lu-media") {
		stop(node)
	}
}

func (w *MediaWidget[T]) Controls(v bool) T { w.node.Prop("controls", v); return w.self }
func (w *MediaWidget[T]) Autoplay(v bool) T { w.node.Prop("autoplay", v); return w.self }
func (w *MediaWidget[T]) Loop(v bool) T     { w.node.Prop("loop", v); return w.self }
func (w *MediaWidget[T]) Muted(v bool) T    { w.node.Prop("muted", v); return w.self }
func (w *MediaWidget[T]) IsMuted() bool     { return w.node.GetProp("muted").Bool() }
func (w *MediaWidget[T]) Preload(value MediaPreload) T {
	switch value {
	case PreloadNone, PreloadMetadata, PreloadAuto:
		w.node.Attr("preload", string(value))
	}
	return w.self
}
func (w *MediaWidget[T]) SetVolume(value float64) T {
	if finiteNumber(value) {
		w.node.Prop("volume", min(1, max(0, value)))
	}
	return w.self
}
func (w *MediaWidget[T]) Volume() float64 { return w.node.GetProp("volume").Float() }
func (w *MediaWidget[T]) SetPlaybackRate(rate float64) T {
	if finiteNumber(rate) && rate > 0 {
		_, err := jsOperation(func() js.Value {
			w.node.Prop("playbackRate", rate).Prop("defaultPlaybackRate", rate)
			return js.Undefined()
		})
		if err != nil {
			w.report(err)
		}
	}
	return w.self
}
func (w *MediaWidget[T]) PlaybackRate() float64 { return w.node.GetProp("playbackRate").Float() }
func (w *MediaWidget[T]) CurrentTime() float64  { return w.node.GetProp("currentTime").Float() }
func (w *MediaWidget[T]) Duration() float64     { return w.node.GetProp("duration").Float() }
func (w *MediaWidget[T]) IsPaused() bool        { return w.node.GetProp("paused").Bool() }
func (w *MediaWidget[T]) IsEnded() bool         { return w.node.GetProp("ended").Bool() }
func (w *MediaWidget[T]) IsPlaying() bool       { return !w.IsPaused() && !w.IsEnded() }
func (w *MediaWidget[T]) Info() MediaInfo {
	n := w.node.JSValue()
	return MediaInfo{Duration: w.Duration(), Width: int(numberProperty(n, "videoWidth")), Height: int(numberProperty(n, "videoHeight"))}
}

// Seek changes the playback position in seconds, clamped to finite duration.
func (w *MediaWidget[T]) Seek(seconds float64) T {
	if !finiteNumber(seconds) {
		return w.self
	}
	seconds = max(0, seconds)
	if duration := w.Duration(); finiteNumber(duration) {
		seconds = min(seconds, max(0, duration))
	}
	_, err := jsOperation(func() js.Value { w.node.Prop("currentTime", seconds); return js.Undefined() })
	if err != nil {
		w.report(err)
	}
	return w.self
}

// Play starts playback without blocking the browser event loop. An optional
// completion receives the browser's play-promise error (including autoplay
// restrictions); without one, failures are reported to OnError.
func (w *MediaWidget[T]) Play(done ...func(error)) T {
	if len(done) > 1 {
		panic("ui: Play accepts at most one completion callback")
	}
	finish := func(err error) {
		if len(done) == 1 && done[0] != nil {
			done[0](err)
		} else if err != nil {
			w.report(err)
		}
	}
	promise, err := jsOperation(func() js.Value { return w.node.JSValue().Call("play") })
	if err != nil {
		finish(err)
		return w.self
	}
	if promise.IsUndefined() || promise.IsNull() {
		finish(nil)
		return w.self
	}
	result := pickerPromise(promise)
	go func() { r := <-result; finish(r.err) }()
	return w.self
}
func (w *MediaWidget[T]) Pause() T {
	w.node.JSValue().Call("pause")
	return w.self
}

// Stop pauses and seeks to the beginning when supported by the media.
func (w *MediaWidget[T]) Stop() T { w.Pause(); return w.Seek(0) }

func (w *MediaWidget[T]) report(err error) {
	if w.failed != nil {
		w.failed(err)
	}
}
func (w *MediaWidget[T]) mediaEvent(name string, fn func()) T {
	var handler func(dom.Event)
	if fn != nil {
		handler = func(dom.Event) { fn() }
	}
	w.on("media:"+name, w.node, name, handler)
	return w.self
}
func (w *MediaWidget[T]) OnPlay(fn func()) T    { return w.mediaEvent("play", fn) }
func (w *MediaWidget[T]) OnPause(fn func()) T   { return w.mediaEvent("pause", fn) }
func (w *MediaWidget[T]) OnEnded(fn func()) T   { return w.mediaEvent("ended", fn) }
func (w *MediaWidget[T]) OnCanPlay(fn func()) T { return w.mediaEvent("canplay", fn) }
func (w *MediaWidget[T]) OnWaiting(fn func()) T { return w.mediaEvent("waiting", fn) }
func (w *MediaWidget[T]) OnSeeked(fn func()) T  { return w.mediaEvent("seeked", fn) }
func (w *MediaWidget[T]) OnLoadedMetadata(fn func(MediaInfo)) T {
	if fn == nil {
		return w.mediaEvent("loadedmetadata", nil)
	}
	return w.mediaEvent("loadedmetadata", func() { fn(w.Info()) })
}
func (w *MediaWidget[T]) OnTimeUpdate(fn func(float64)) T {
	if fn == nil {
		return w.mediaEvent("timeupdate", nil)
	}
	return w.mediaEvent("timeupdate", func() { fn(w.CurrentTime()) })
}
func (w *MediaWidget[T]) OnDurationChange(fn func(float64)) T {
	if fn == nil {
		return w.mediaEvent("durationchange", nil)
	}
	return w.mediaEvent("durationchange", func() { fn(w.Duration()) })
}
func (w *MediaWidget[T]) OnVolumeChange(fn func(float64, bool)) T {
	if fn == nil {
		return w.mediaEvent("volumechange", nil)
	}
	return w.mediaEvent("volumechange", func() { fn(w.Volume(), w.IsMuted()) })
}
func (w *MediaWidget[T]) OnRateChange(fn func(float64)) T {
	if fn == nil {
		return w.mediaEvent("ratechange", nil)
	}
	return w.mediaEvent("ratechange", func() { fn(w.PlaybackRate()) })
}
func (w *MediaWidget[T]) OnError(fn func(error)) T {
	w.failed = fn
	if fn == nil {
		return w.mediaEvent("error", nil)
	}
	return w.mediaEvent("error", func() {
		v := w.node.GetProp("error")
		if v.IsNull() || v.IsUndefined() {
			fn(fmt.Errorf("media loading or playback failed"))
			return
		}
		fn(MediaError{Code: v.Get("code").Int(), Message: v.Get("message").String()})
	})
}

func (w *VideoWidget) Poster(source string) *VideoWidget {
	if source == "" {
		w.node.RemoveAttr("poster")
	} else {
		w.node.Attr("poster", source)
	}
	return w
}
func (w *VideoWidget) Fit(fit ImageFit) *VideoWidget   { w.node.ObjectFit(fit); return w }
func (w *VideoWidget) PlaysInline(v bool) *VideoWidget { w.node.Prop("playsInline", v); return w }
func (w *VideoWidget) NaturalSize() ImageInfo {
	info := w.Info()
	return ImageInfo{Width: info.Width, Height: info.Height}
}

// SetScreenStream previews an explicitly authorized screen capture session.
// The caller retains ownership of the session and must call its Stop method.
func (w *VideoWidget) SetScreenStream(stream *ScreenStream) *VideoWidget {
	releaseMediaSource(w.node)
	w.node.JSValue().Call("load")
	if stream != nil && stream.Active() {
		w.node.Prop("srcObject", stream.stream)
	}
	return w
}
