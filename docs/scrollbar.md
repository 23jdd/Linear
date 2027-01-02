# 滚动条 Scrollbar

Scrollbar API 只改变原生滚动条外观，不修改滚动行为。适用于 Scroll、VirtualList 以及启用滚动的 Widget。

```go
list := ui.VirtualList(10000, 32, func(i int) ui.Component {
    return ui.Text(fmt.Sprintf("Item %d", i+1))
}).HeightPx(320).Scrollbar(ui.ScrollbarRounded)
```

## 预设样式

| 样式 | 说明 |
|---|---|
| ScrollbarThin | 默认，细滚动条 |
| ScrollbarRounded | 较宽的圆角滚动条 |
| ScrollbarHover | 非悬停且无内部焦点时隐藏颜色 |
| ScrollbarClassic | 较宽、轨道明显 |
| ScrollbarHidden | 隐藏滚动条，保留滚动能力 |
| ScrollbarNative | 浏览器原生外观 |

## 局部配置

```go
list.Scrollbar(ui.ScrollbarRounded).
    ScrollbarWidth(12).
    ScrollbarRadius(6).
    ScrollbarColors(ui.RGB(0x52525B), ui.RGBA(0)).
    ScrollbarHoverColor(ui.RGB(0x71717A))

list.ResetScrollbar()
```

| 方法 | 说明 |
|---|---|
| `Scrollbar(style ScrollbarStyle)` | 选择滚动条预设 |
| `ScrollbarWidth(px float64)` | 滚动条宽度(px)，最小 3 |
| `ScrollbarRadius(px float64)` | 滑块、轨道圆角(px) |
| `ScrollbarColors(thumb, track Color)` | 滑块和轨道颜色 |
| `ScrollbarHoverColor(Color)` | 悬停滑块颜色 |
| `ResetScrollbar()` | 清除局部覆盖并恢复主题默认样式 |

滚动条属性不负责启用滚动本身；滚动区需要有限尺寸以及对应溢出配置。

## 全局主题

```go
ui.SetThemePalette(ui.ThemePalette{
    ScrollbarThumb: ui.RGB(0x52525B),
    ScrollbarTrack: ui.RGBA(0),
    ScrollbarHover: ui.RGB(0x71717A),
})
```

局部颜色优先于主题。完整主题见 [应用主题](application.md)。
Chromium/WebKit 支持像素宽度和自定义圆角；Firefox 使用原生 thin/auto 宽度，圆角、悬停效果不完全一致。操作系统的覆盖式滚动条设置也会影响外观。

运行 `go run ./cmd/linear serve ./examples/features`，在 Virtual list 和 Scrollbar 页面可查看并切换滚动样式。