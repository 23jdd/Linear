//go:build js && wasm

package ui

import (
	"encoding/base64"
	"fmt"
	"strings"
	"syscall/js"
	"time"

	"github.com/23jdd/dom"
)

// ScreenCaptureSupported reports whether the browser exposes getDisplayMedia.
// Availability does not imply permission has been granted.
func ScreenCaptureSupported() bool {
	media := js.Global().Get("navigator").Get("mediaDevices")
	return !media.IsUndefined() && !media.IsNull() && media.Get("getDisplayMedia").Type() == js.TypeFunction
}

// ScreenStream is a user-authorized screen, window or tab capture. Call Stop
// when finished. The source is always selected in the native browser picker.
type ScreenStream struct {
	stream, video, track js.Value
	cancel               dom.CancelFunc
	stopped              bool
}

// ScreenCapture starts a video-only screen sharing session. Call directly
// from a user gesture; the browser requires transient user activation.
// It never captures a screen without the browser's permission prompt.
func ScreenCapture(fn func(*ScreenStream, error)) {
	if fn == nil {
		return
	}
	if !ScreenCaptureSupported() {
		fn(nil, fmt.Errorf("screen capture is unavailable in this browser or context"))
		return
	}
	media := js.Global().Get("navigator").Get("mediaDevices")
	promise, err := jsOperation(func() js.Value {
		return media.Call("getDisplayMedia", map[string]any{"video": true, "audio": false})
	})
	if err != nil {
		fn(nil, err)
		return
	}
	result := pickerPromise(promise)
	go func() {
		r := <-result
		if r.err != nil {
			fn(nil, r.err)
			return
		}
		tracks := r.value.Call("getVideoTracks")
		if tracks.Length() == 0 {
			stopScreenTracks(r.value)
			fn(nil, fmt.Errorf("the selected source has no video track"))
			return
		}
		video := js.Global().Get("document").Call("createElement", "video")
		video.Set("muted", true)
		video.Set("playsInline", true)
		video.Set("srcObject", r.value)
		session := &ScreenStream{stream: r.value, video: video, track: tracks.Index(0)}
		session.cancel = dom.Wrap(session.track).Listen("ended", func(dom.Event) { session.Stop() })
		fn(session, nil)
	}()
}

func stopScreenTracks(stream js.Value) {
	tracks := stream.Call("getTracks")
	for i := range tracks.Length() {
		_, _ = jsOperation(func() js.Value { return tracks.Index(i).Call("stop") })
	}
}

// Active indicates that the selected screen is still being shared.
func (s *ScreenStream) Active() bool {
	return s != nil && !s.stopped && !s.track.IsUndefined() && s.track.Get("readyState").String() == "live"
}

// Stop releases the display capture, including the browser's sharing indicator.
func (s *ScreenStream) Stop() {
	if s == nil || s.stopped || s.stream.IsUndefined() {
		return
	}
	s.stopped = true
	if s.cancel != nil {
		s.cancel()
		s.cancel = nil
	}
	stopScreenTracks(s.stream)
	s.video.Call("pause")
	s.video.Set("srcObject", js.Null())
}

// Snapshot captures the current shared frame as PNG bytes. It waits for a real
// video frame asynchronously and reports an error if the source is stopped.
func (s *ScreenStream) Snapshot(fn func([]byte, error)) {
	if fn == nil {
		return
	}
	if !s.Active() {
		fn(nil, fmt.Errorf("screen sharing is not active"))
		return
	}
	promise, err := jsOperation(func() js.Value { return s.video.Call("play") })
	if err != nil {
		fn(nil, err)
		return
	}
	result := pickerPromise(promise)
	go func() {
		timeout := time.NewTimer(10 * time.Second)
		defer timeout.Stop()
		select {
		case r := <-result:
			if r.err != nil {
				fn(nil, r.err)
				return
			}
		case <-timeout.C:
			fn(nil, fmt.Errorf("screen capture playback timed out"))
			return
		}
		ticker := time.NewTicker(20 * time.Millisecond)
		defer ticker.Stop()
		for s.Active() {
			width, height := s.video.Get("videoWidth").Int(), s.video.Get("videoHeight").Int()
			if width > 0 && height > 0 && s.video.Get("readyState").Int() >= 2 {
				data, err := s.pngFrame(width, height)
				fn(data, err)
				return
			}
			select {
			case <-ticker.C:
			case <-timeout.C:
				fn(nil, fmt.Errorf("no screen capture frame received"))
				return
			}
		}
		fn(nil, fmt.Errorf("screen sharing ended"))
	}()
}

func (s *ScreenStream) pngFrame(width, height int) ([]byte, error) {
	data, err := jsOperation(func() js.Value {
		canvas := js.Global().Get("document").Call("createElement", "canvas")
		canvas.Set("width", width)
		canvas.Set("height", height)
		canvas.Call("getContext", "2d").Call("drawImage", s.video, 0, 0)
		return canvas.Call("toDataURL", "image/png")
	})
	if err != nil {
		return nil, err
	}
	const prefix = "data:image/png;base64,"
	if !strings.HasPrefix(data.String(), prefix) {
		return nil, fmt.Errorf("screen snapshot could not be encoded")
	}
	return base64.StdEncoding.DecodeString(strings.TrimPrefix(data.String(), prefix))
}

// ScreenCapturePNG is the one-shot screenshot API. It stops sharing before
// invoking the callback, on both success and failure.
func ScreenCapturePNG(fn func([]byte, error)) {
	if fn == nil {
		return
	}
	ScreenCapture(func(session *ScreenStream, err error) {
		if err != nil {
			fn(nil, err)
			return
		}
		session.Snapshot(func(data []byte, err error) {
			session.Stop()
			fn(data, err)
		})
	})
}
