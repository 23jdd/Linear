# 渐变、阴影、状态样式与实际尺寸

以下 API 是所有 Widget 的通用属性，适用于 Box、按钮、卡片等组件，无需编写 HTML、CSS、JS。

## LinearGradient / RadialGradient

```go
box := ui.Box(ui.Text("Gradient").At(16, 16)).
    WidthPx(240).HeightPx(100).Radius(12).
    BackgroundGradient(ui.LinearGradient(120,
        ui.Stop(ui.RGB(0x6366F1)),
        ui.StopAt(ui.RGB(0x8B5CF6), ui.Percent(70)),
        ui.Stop(ui.RGB(0xEC4899)),
    ))
```

线性渐变角度以度为单位：0 向上、90 向右、180 向下、270 向左。
至少提供两个色标，不指定位置的色标按可用区间均匀分布。

```go
box.BackgroundGradient(ui.RadialGradientAt(
    ui.Percent(25), ui.Percent(30),
    ui.Stop(ui.RGB(0x818CF8)),
    ui.Stop(ui.RGB(0x191923)),
))
```

| API | 说明 |
|---|---|
| `Stop(color Color) ColorStop` | 自动确定位置的色标 |
| `StopAt(color Color, position DefiniteLength) ColorStop` | 指定位置（Px、Percent 等） |
| `LinearGradient(degrees float64, stops ...ColorStop) Gradient` | 线性渐变 |
| `RadialGradient(stops ...ColorStop) Gradient` | 中心圆形径向渐变 |
| `RadialGradientAt(x, y DefiniteLength, stops ...ColorStop) Gradient` | 指定圆形渐变中心 |
| `BackgroundGradient(Gradient)` | 设置或替换渐变 |
| `ClearGradient()` | 移除自定义渐变，恢复默认背景图层 |

Background(Color) 设置渐变下方的纯色背景，透明色标会露出该颜色。切回纯色时调用 ClearGradient().Background(color)。

## Shadow

```go
box := ui.Box().WidthPx(160).HeightPx(80).Radius(10).
    Background(ui.RGB(0x252733)).
    Shadow(
        ui.BoxShadow{OffsetY: ui.Px(6), Blur: ui.Px(18),
            Color: ui.RGBA(0x00000044)},
        ui.BoxShadow{Blur: ui.Px(2), Spread: ui.Px(1),
            Color: ui.RGBA(0xFFFFFF20), Inset: true},
    )
```

BoxShadow：

| 字段 | 含义 |
|---|---|
| OffsetX、OffsetY | 阴影偏移（Length） |
| Blur | 模糊半径（Length，不能为负值） |
| Spread | 扩展距离（Length，可为负值） |
| Color | 阴影颜色（Color，支持 RGBA） |
| Inset | true 为内阴影 |

`Shadow(shadows ...BoxShadow)` 替换所有阴影层，不传参数显式隐藏阴影；
`ClearShadow()` 移除自定义设置，恢复控件主题中的默认阴影。
阴影不参与布局尺寸计算。

## HoverStyle / PressedStyle

```go
control := ui.Box(ui.Text("Hover / Press").At(12, 12)).
    WidthPx(180).HeightPx(48).Radius(8).
    Background(ui.RGB(0x6366F1)).
    Color(ui.RGB(0xFFFFFF)).
    PointerCursor(true).
    Transition(150*time.Millisecond, ui.TransitionBackground, ui.TransitionScale).
    HoverStyle(ui.Style().Background(ui.RGB(0x818CF8))).
    PressedStyle(ui.Style().Scale(0.95)).
    OnClick(func() { ui.Toast("clicked") })
```

Style() 返回 WidgetStyle 值，支持独立复用和链式派生。不会在悬停或按下时执行 Go 回调；浏览器直接切换样式，既不重建组件，也不需要响应式状态。

| 样式方法 | 说明 |
|---|---|
| Background(Color) | 状态下的纯色背景（隐藏渐变） |
| BackgroundGradient(Gradient) | 状态下的渐变背景 |
| Color(Color) | 文字色 |
| BorderColor(Color) | 边框色 |
| Radius(float64) | 圆角 |
| Opacity(float64) | 透明度 |
| Shadow(...BoxShadow) | 阴影 |
| Scale(float64) | 缩放 |
| Translate(x,y float64) | 平移 |
| Rotate(degrees float64) | 旋转 |

| Widget 方法 | 说明 |
|---|---|
| `HoverStyle(style WidgetStyle)` | 替换悬停样式（支持悬停的指针设备） |
| `PressedStyle(style WidgetStyle)` | 替换原生按下状态样式 |
| `ClearHoverStyle()` | 恢复默认悬停行为 |
| `ClearPressedStyle()` | 恢复默认按下行为 |

样式只覆盖指定属性；同一属性同时指定时 Pressed 优先。重新设置状态样式会删除之前未再次指定的属性。状态结束后自动恢复普通属性及主题。
原生 disabled 或 aria-disabled 的控件根节点不会触发这些自定义状态样式。
Pressed 对应浏览器原生 active 状态，不等同于业务数据中的选中状态。样式优先于普通主题属性；避免同时通过 Animate 改变同一属性。

阴影可配合 TransitionShadow 平滑过渡，渐变图层替换不保证颜色间有连续动画。

## Bounds 与实际尺寸

布局可能将 FillWidth、Grow、Percent 等请求转换为具体尺寸。挂载后即可查询实际几何信息：

```go
box := ui.Box().WidthPx(120).HeightPx(60).Scale(2)
ui.Mount(ui.Box(box))
rect := box.Bounds()
size := box.ActualSize()
fmt.Println(rect.X, rect.Y, rect.Width, rect.Height)
fmt.Println(size.Width, size.Height)
```

| API | 说明 |
|---|---|
| `Bounds() Rect` | 相对浏览器视口的位置和轴对齐边界，包含缩放、旋转等变换 |
| `ActualSize() LayoutSize` | 不包含变换的实际布局 border-box 尺寸 |
| `ActualWidth() float64` | 实际布局宽度 |
| `ActualHeight() float64` | 实际布局高度 |
| `OnSizeChanged(func(LayoutSize))` | 实际布局尺寸变化通知 |

Rect 具有 X、Y、Width、Height 四个 float64 字段。LayoutSize 具有 Width、Height，单位都是 CSS 像素，不是设备像素。
实际尺寸包含内边距和边框，不包含外边距或阴影。使用 LayoutSize 命名是为了避免和已有的 Size（Small、Medium、Large）类型冲突。

例如上面 Box 的布局尺寸为 120×60，Bounds 的宽高为 240×120。Bounds 的位置会随滚动改变，但 ActualSize 不会。未挂载或隐藏的控件通常返回零尺寸；部分元素的布局测量使用原生整数尺寸作为回退。

```go
status := ui.Text("")
box := ui.Box().FillWidth().HeightPx(80).
    OnSizeChanged(func(size ui.LayoutSize) {
        status.SetText(fmt.Sprintf("%.1f × %.1f", size.Width, size.Height))
    })
ui.Run(ui.Column(box, status).Gap(8))
```

OnSizeChanged 通过共享 ResizeObserver 侦测布局尺寸变化，并合并同一控件的待处理通知，在后续动画帧异步回调，不轮询。回调不在 ResizeObserver 的通知阶段执行，因此可以安全地进行一次布局更新；取消注册或销毁会丢弃待处理通知。支持挂载前注册、Detach 后重新挂载、传 nil 取消。组件树移除时停止观察，被 Dispose 的控件不可继续使用原回调。回调只报告实际尺寸变化，不报告位置、滚动或纯视觉变换。
避免在回调里反复改变同一组件的尺寸导致不断触发测量。对 Resizable 的分隔比例事件仍使用其原有 OnResize。

完整示例：`go run ./cmd/linear serve ./examples/features`。
