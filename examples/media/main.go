//go:build js && wasm

package main

import (
	"fmt"
	"math"

	ui "github.com/23jdd/Linear"
)

func main() {
	ui.SetTitle("Linear — Media players")
	videoStatus := ui.Text("Choose a local video file to begin.").Muted()
	audioStatus := ui.Text("Choose a local audio file to begin.").Muted()
	video := ui.Video("").FillWidth().HeightPx(280).Fit(ui.FitContain).
		OnError(func(err error) { videoStatus.SetText(err.Error()) })
	audio := ui.Audio("").Controls(false).FillWidth().
		OnError(func(err error) { audioStatus.SetText(err.Error()) })
	video.OnLoadedMetadata(func(info ui.MediaInfo) {
		videoStatus.SetText(fmt.Sprintf("%d × %d · %.1f seconds", info.Width, info.Height, info.Duration))
	})
	progress := ui.Slider("Position").Range(0, 100).SetValue(0).FillWidth()
	progress.OnChange(func(v float64) {
		if d := audio.Duration(); d > 0 && !math.IsInf(d, 0) {
			audio.Seek(v * d / 100)
		}
	})
	audio.OnTimeUpdate(func(t float64) {
		d := audio.Duration()
		if d > 0 && !math.IsInf(d, 0) {
			progress.SetValue(t / d * 100)
			audioStatus.SetText(fmt.Sprintf("%.1f / %.1f seconds", t, d))
		}
	})
	openVideo := ui.Button("Open video").OnClick(func() {
		ui.OpenFileDialog(ui.FileDialogOptions{Accept: []string{"video/*"}, OnError: func(err error) { videoStatus.SetText(err.Error()) }}, func(files []ui.File) {
			if len(files) != 0 {
				if err := video.SetFile(files[0]); err != nil {
					videoStatus.SetText(err.Error())
					return
				}
				videoStatus.SetText(files[0].Name)
			}
		})
	})
	openAudio := ui.Button("Open audio").OnClick(func() {
		ui.OpenFileDialog(ui.FileDialogOptions{Accept: []string{"audio/*"}, OnError: func(err error) { audioStatus.SetText(err.Error()) }}, func(files []ui.File) {
			if len(files) != 0 {
				if err := audio.SetFile(files[0]); err != nil {
					audioStatus.SetText(err.Error())
					return
				}
				progress.SetValue(0)
				audioStatus.SetText(files[0].Name)
			}
		})
	})
	ui.Run(ui.Column(
		ui.Row(ui.Heading("Media players"), ui.Spacer(), ui.ThemeToggle()),
		ui.Card("", ui.Column(
			ui.Row(ui.Heading("Video"), ui.Spacer(), openVideo),
			video, videoStatus,
		).Gap(12)),
		ui.Card("", ui.Column(
			ui.Row(ui.Heading("Audio"), ui.Spacer(), openAudio),
			audio,
			ui.Row(
				ui.Button("Play").OnClick(func() { audio.Play() }),
				ui.Button("Pause").Variant(ui.Secondary).OnClick(func() { audio.Pause() }),
				ui.Button("Stop").Variant(ui.Secondary).OnClick(func() { audio.Stop() }),
			).Gap(8),
			progress,
			ui.Slider("Volume").Range(0, 100).SetValue(100).OnChange(func(v float64) { audio.SetVolume(v / 100) }),
			audioStatus,
		).Gap(12)),
	).Gap(20).Padding(24).MaxWidth(ui.Px(840)).FillWidth())
}
