//go:build js && wasm

package ui

import (
	"encoding/binary"
	"math"
	"strings"
	"syscall/js"
	"testing"
	"time"
)

// A generated silent PCM WAV tests browser decoding without external media.
func silentMediaWAV(seconds int) []byte {
	const rate = 8000
	samples := seconds * rate
	data := make([]byte, 44+samples*2)
	copy(data, "RIFF")
	binary.LittleEndian.PutUint32(data[4:], uint32(len(data)-8))
	copy(data[8:], "WAVEfmt ")
	binary.LittleEndian.PutUint32(data[16:], 16)
	binary.LittleEndian.PutUint16(data[20:], 1)
	binary.LittleEndian.PutUint16(data[22:], 1)
	binary.LittleEndian.PutUint32(data[24:], rate)
	binary.LittleEndian.PutUint32(data[28:], rate*2)
	binary.LittleEndian.PutUint16(data[32:], 2)
	binary.LittleEndian.PutUint16(data[34:], 16)
	copy(data[36:], "data")
	binary.LittleEndian.PutUint32(data[40:], uint32(samples*2))
	return data
}

func TestAudioPlaybackAndEvents(t *testing.T) {
	metadata := make(chan MediaInfo, 1)
	ready := make(chan struct{}, 1)
	audio := Audio("").Controls(false).Muted(true).Loop(true).Preload(PreloadAuto).
		SetVolume(0.35).SetPlaybackRate(1.25).WidthPx(220).
		OnLoadedMetadata(func(info MediaInfo) { metadata <- info }).
		OnCanPlay(func() {
			select {
			case ready <- struct{}{}:
			default:
			}
		})
	Mount(audio)
	defer audio.Remove()
	audio.SetBytes(AudioWAV, silentMediaWAV(2))
	if !strings.HasPrefix(audio.Source(), "blob:") || audio.Volume() != 0.35 || audio.PlaybackRate() != 1.25 ||
		!audio.IsMuted() || audio.node.GetProp("controls").Bool() || !audio.node.GetProp("loop").Bool() {
		t.Fatal("media configuration")
	}
	info := waitPicker(t, metadata)
	if math.Abs(info.Duration-2) > 0.1 || info.Width != 0 || info.Height != 0 {
		t.Fatal("WAV metadata", info)
	}
	waitPicker(t, ready)
	audio.Seek(0.75)
	if math.Abs(audio.CurrentTime()-0.75) > 0.1 {
		t.Fatal("seek", audio.CurrentTime())
	}
	// Verify the real browser play promise and decode pipeline using silence.
	played := make(chan error, 1)
	audio.Play(func(err error) { played <- err })
	if err := waitPicker(t, played); err != nil {
		// Chromium may require a real user gesture even for muted audio.
		// A rejected autoplay is valid; all other decoding/playback errors fail.
		if failure, ok := err.(pickerFailure); !ok || failure.name != "NotAllowedError" {
			t.Fatal("WAV playback:", err)
		}
		t.Log("browser requires a user gesture for audio playback")
	}
	audio.Pause()
	if !audio.IsPaused() {
		t.Fatal("pause")
	}
	audio.Stop()
	if audio.CurrentTime() != 0 {
		t.Fatal("stop")
	}
	audio.SetVolume(2)
	if audio.Volume() != 1 {
		t.Fatal("volume clamp")
	}
	count := 0
	audio.OnTimeUpdate(func(float64) { count++ })
	audio.node.Dispatch("timeupdate")
	audio.OnTimeUpdate(nil)
	audio.node.Dispatch("timeupdate")
	if count != 1 {
		t.Fatal("time update callback replacement", count)
	}
}

func TestMediaFileAndResourceCleanup(t *testing.T) {
	bytes := silentMediaWAV(1)
	array := js.Global().Get("Uint8Array").New(len(bytes))
	js.CopyBytesToJS(array, bytes)
	file := browserFile(js.Global().Get("File").New([]any{array}, "silence.wav", map[string]any{"type": "audio/wav"}))
	a := Audio("").Preload(PreloadNone)
	defer a.Dispose()
	if err := a.SetFile(file); err != nil {
		t.Fatal(err)
	}
	first := a.Source()
	if !strings.HasPrefix(first, "blob:") {
		t.Fatal("expected local blob URL")
	}
	revoke := js.Global().Get("URL").Get("revokeObjectURL")
	var revoked []string
	f := js.FuncOf(func(_ js.Value, args []js.Value) any {
		revoked = append(revoked, args[0].String())
		revoke.Invoke(args[0])
		return nil
	})
	defer f.Release()
	setTestProperty(t, js.Global().Get("URL"), "revokeObjectURL", f)
	a.SetBytes(AudioWAV, bytes)
	second := a.Source()
	if first == second || len(revoked) != 1 || revoked[0] != first {
		t.Fatal("replace blob", revoked)
	}
	root := Column(a)
	Mount(root)
	root.SetChildren(a)
	if len(revoked) != 1 || a.Source() != second {
		t.Fatal("retained widget released")
	}
	root.Clear()
	root.Remove()
	if len(revoked) != 2 || revoked[1] != second || a.Source() != "" {
		t.Fatal("subtree media cleanup", revoked)
	}
	if err := a.SetFile(File{}); err == nil {
		t.Fatal("invalid file")
	}
}

func TestVideoScreenStreamAndPlaybackError(t *testing.T) {
	// Capture an internal canvas, not a real screen.
	canvas := js.Global().Get("document").Call("createElement", "canvas")
	canvas.Set("width", 80)
	canvas.Set("height", 45)
	ctx := canvas.Call("getContext", "2d")
	ctx.Set("fillStyle", "#356789")
	ctx.Call("fillRect", 0, 0, 80, 45)
	stream := canvas.Call("captureStream", 30)
	defer stopScreenTracks(stream)
	session := &ScreenStream{stream: stream, track: stream.Call("getVideoTracks").Index(0)}
	metadata := make(chan MediaInfo, 1)
	v := Video("").Controls(true).Muted(true).Poster("data:image/svg+xml,%3Csvg%20xmlns='http://www.w3.org/2000/svg'/%3E").
		Fit(FitContain).WidthPx(160).HeightPx(90).OnLoadedMetadata(func(info MediaInfo) { metadata <- info })
	Mount(v)
	defer v.Remove()
	v.SetScreenStream(session)
	if !v.node.GetProp("srcObject").Equal(stream) || !v.node.GetProp("playsInline").Bool() {
		t.Fatal("video source or inline playback")
	}
	played := make(chan error, 1)
	v.Play(func(err error) { played <- err })
	ticker := time.NewTicker(30 * time.Millisecond)
	defer ticker.Stop()
	deadline := time.After(5 * time.Second)
	loaded, playing := false, false
	for !loaded || !playing {
		select {
		case <-ticker.C:
			ctx.Call("fillRect", 0, 0, 80, 45)
		case info := <-metadata:
			if info.Width != 80 || info.Height != 45 || v.NaturalSize() != (ImageInfo{80, 45}) {
				t.Fatal("video metadata", info)
			}
			loaded = true
		case err := <-played:
			if err != nil {
				t.Fatal(err)
			}
			playing = true
		case <-deadline:
			t.Fatal("video playback timed out")
		}
	}
	v.SetSource("")
	if !v.node.GetProp("srcObject").IsNull() || !session.Active() {
		t.Fatal("video must not own screen stream")
	}
	denied := js.FuncOf(func(js.Value, []js.Value) any {
		return js.Global().Get("Promise").Call("reject", js.Global().Get("DOMException").New("Playback declined", "NotAllowedError"))
	})
	defer denied.Release()
	setTestProperty(t, v.node.JSValue(), "play", denied)
	failed := make(chan error, 1)
	v.OnError(func(err error) { failed <- err }).Play()
	if err := waitPicker(t, failed); err == nil {
		t.Fatal("play rejection must reach OnError")
	}
}
