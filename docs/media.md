# 音频和视频

`Video` 和 `Audio` 基于浏览器原生媒体元素，不需要应用编写 HTML、JavaScript 或 CSS。两者继承通用 Widget API，默认显示原生播放控制栏。

```go
video := ui.Video("/video/demo.mp4").FillWidth().HeightPx(360).
    Poster("/images/cover.png").Fit(ui.FitContain)
audio := ui.Audio("/audio/demo.ogg").FillWidth().Loop(true)

play := ui.Button("Play").OnClick(func() { video.Play() })
pause := ui.Button("Pause").OnClick(func() { video.Pause() })
```

## 播放与事件

| 方法 | 说明 |
|---|---|
| `SetSource(url)`, `Source()` | 更换或获取 URL；传空字符串清除媒体 |
| `Controls(bool)` | 显示原生控制栏，可关闭后自行构建播放器 |
| `Autoplay(bool)`, `Loop(bool)`, `Muted(bool)`, `IsMuted()` | 自动播放、循环、静音 |
| `Preload(PreloadNone / PreloadMetadata / PreloadAuto)` | 浏览器预加载提示，默认 Metadata |
| `Play()`, `Play(func(error))` | 异步开始播放，可接收播放结果 |
| `Pause()`, `Stop()` | 暂停；暂停并回到起点 |
| `Seek(seconds)`, `CurrentTime()`, `Duration()` | 跳转与进度，单位均为秒 |
| `SetVolume(v)`, `Volume()` | 音量（0～1），超出范围自动限制 |
| `SetPlaybackRate(v)`, `PlaybackRate()` | 播放倍速，默认 1.0 |
| `IsPlaying()`, `IsPaused()`, `IsEnded()` | 播放状态 |
| `Info()` | `MediaInfo{Duration, Width, Height}` |
| `OnLoadedMetadata(func(MediaInfo))` | 元数据加载完成 |
| `OnTimeUpdate(func(float64))`, `OnDurationChange(func(float64))` | 进度、时长变化 |
| `OnPlay`, `OnPause`, `OnEnded`, `OnCanPlay`, `OnWaiting`, `OnSeeked` | 无参数播放事件 |
| `OnVolumeChange(func(float64, bool))`, `OnRateChange(func(float64))` | 音量/静音与倍速变化 |
| `OnError(func(error))` | 媒体加载、播放异常 |

`Duration()` 在元数据加载前可能为 NaN，实时流可能为正无穷。浏览器会限制未经用户操作的自动播放，建议在按钮事件中调用 `Play()`，并处理失败回调。事件注册传入 `nil` 可移除回调。`IsPlaying()` 表示非暂停且未结束，不保证此刻没有缓冲等待。

Video 另支持 `Poster(url)`、`Fit(ImageFit)`、`PlaysInline(bool)`（默认开启）、`NaturalSize()` 和 `SetScreenStream(*ScreenStream)`。

## 自定义控制栏

```go
audio := ui.Audio("/audio/demo.wav").Controls(false)
position := ui.Text("0.0 s")
audio.OnTimeUpdate(func(seconds float64) {
    position.SetText(fmt.Sprintf("%.1f s", seconds))
}).OnError(func(err error) { position.SetText(err.Error()) })

player := ui.Column(
    audio,
    ui.Row(
        ui.Button("Play").OnClick(func() { audio.Play() }),
        ui.Button("Pause").OnClick(func() { audio.Pause() }),
        ui.Button("Stop").OnClick(func() { audio.Stop() }),
    ),
    ui.Slider("Volume").Range(0, 100).SetValue(100).
        OnChange(func(v float64) { audio.SetVolume(v / 100) }),
    position,
)
```

## 本地文件及 Go 字节数据

```go
video := ui.Video("").FillWidth()
ui.OpenFileDialog(ui.FileDialogOptions{Accept: []string{"video/*"}}, func(files []ui.File) {
    if len(files) > 0 {
        if err := video.SetFile(files[0]); err != nil {
            fmt.Println(err)
        }
    }
})
```

同样支持 `audio.SetFile(file)`、`ui.VideoBytes(ui.VideoMP4, data)`、`ui.AudioBytes(ui.AudioWAV, data)` 和 `.SetBytes(format, data)`。文件选择不会上传本地文件，直接使用浏览器 File；Go 字节数据会复制到浏览器 Blob。控件自行管理这些 Blob URL，在替换媒体或销毁时释放；外部 URL 仍由调用者管理。`Detach()` 只分离控件，不释放媒体。

格式：Video 支持 MP4、WebM、Ogg；Audio 支持 MP3、WAV、Ogg、AAC、M4A、WebM、FLAC。具体编码和网络资源能否播放取决于浏览器及系统，格式枚举并不保证解码成功。库不包含编解码器。

`SetScreenStream` 可预览已获用户授权的 ScreenStream（见 [workspace](workspace.md)）；调用方仍负责停止屏幕共享，销毁视频控件并不会停止外部捕获会话。

## 运行示例

```bash
go run ./cmd/linear serve ./examples/media
```

示例使用本地文件选择器，展示原生视频播放栏和完全由 Linear 组件构建的音频播放栏。
