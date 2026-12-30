# 图片、Canvas、图表与裁剪

## Image

显示 URL 图片，或直接将 Go 中的资源嵌入控件。

```go
image := ui.Image("https://example.com/photo.png").
    Alt("封面").
    WidthPx(240).HeightPx(140).
    Fit(ui.FitCover).Radius(8).
    OnLoad(func(info ui.ImageInfo) {
        fmt.Println(info.Width, info.Height)
    }).
    OnError(func() { ui.Toast("加载失败") })
```

对于本地资源，可用 Go 的 embed 包：

```go
// 文件级声明，需 import _ "embed"
//go:embed photo.png
var photo []byte

// 在构建界面时创建图片：
// ui.ImageBytes(ui.ImagePNG, photo).Fit(ui.FitContain)
```

| 方法 | 说明 |
|---|---|
| `Image(source string)` | 浏览器能够访问的 URL 或 data URL |
| `ImageBytes(format ImageFormat, data []byte)` | 从 Go 字节创建图片 |
| `SetSource(string)` / `Source() string` | 替换 / 读取图片地址 |
| `SetBytes(ImageFormat, []byte)` | 替换嵌入图片 |
| `Alt(string)` | 替代文本 |
| `Fit(ImageFit)` | 图片缩放方式 |
| `ObjectPosition(x, y DefiniteLength)` | 图片在框内的位置，如 Percent(50) |
| `Lazy(bool)` | 浏览器延迟加载 |
| `NaturalSize() ImageInfo` | 图片原始尺寸（Width、Height 为 int） |
| `IsLoaded() bool` | 是否加载成功 |
| `OnLoad(func(ImageInfo))` / `OnError(func())` | 加载成功 / 失败 |

ImageFormat：ImagePNG、ImageJPEG、ImageGIF、ImageWebP、ImageSVG、ImageICO。

| ImageFit | 效果 |
|---|---|
| FitContain | 等比完整显示，可能留白 |
| FitCover | 等比填满，可能裁掉部分 |
| FitFill | 拉伸至控件尺寸 |
| FitNone | 不自动缩放 |
| FitScaleDown | 原始尺寸和完整缩放中选较小者 |

图片加载是异步过程，原始尺寸应在加载成功后读取。ImageBytes 使用 data URL，适合小型内嵌资源；大型资源建议使用 URL。

## Canvas

Canvas 提供浏览器的 2D 绘制能力，用户只调用 Go Painter API。不需要直接使用 DOM 或 JavaScript。

```go
canvas := ui.Canvas(480, 240).Radius(8)
canvas.Draw(func(p *ui.Painter) {
    p.Clear().
        FillColor(ui.RGB(0x17171E)).FillRect(0, 0, 480, 240).
        FillColor(ui.RGB(0x6366F1)).BeginPath().Circle(100, 100, 40).Fill().
        StrokeColor(ui.RGB(0xFFFFFF)).LineWidth(2).
        BeginPath().MoveTo(180, 140).LineTo(320, 60).Stroke()
})
```

| 方法 | 说明 |
|---|---|
| `Canvas(width, height int)` | 创建指定绘图缓冲区尺寸 |
| `Resize(width, height int)` | 调整绘图缓冲区；尺寸改变时清空 |
| `CanvasSize() (int, int)` | 当前绘图缓冲区尺寸 |
| `Draw(func(*Painter))` | 执行绘图回调 |
| `Clear()` | 清空绘图区域 |
| `CanvasPoint(viewportX, viewportY float64) (float64, float64)` | 将视口坐标转换到 Canvas 坐标 |

Canvas 默认显示尺寸与绘图缓冲区相同；Width、Height 等属性改变的是显示尺寸，而 Resize 改变绘图缓冲区。两者不等时浏览器会缩放画面。Canvas 不自动持续重绘，应用在数据或输入改变时调用 Draw。

### Painter 绘制 API

除 MeasureText 外，下表方法均返回 *Painter，可链式调用。Painter 在 Draw 回调内使用。

| 类别 | 方法 |
|---|---|
| 填充 / 描边 | FillColor(Color)、StrokeColor(Color)、LineWidth(float64)、Opacity(float64) |
| 线段样式 | LineCap(LineCap)、LineJoin(LineJoin) |
| 清空 | Clear()、ClearRect(x, y, w, h float64) |
| 矩形 | FillRect(x, y, w, h)、StrokeRect(x, y, w, h) |
| 路径 | BeginPath()、ClosePath()、MoveTo(x,y)、LineTo(x,y) |
| 曲线 | QuadTo(cx,cy,x,y)、CubicTo(cx1,cy1,cx2,cy2,x,y) |
| 圆弧 | Arc(x,y,r,start,end float64, counterclockwise bool) |
| 几何 | Rect(x,y,w,h)、RoundRect(x,y,w,h,r)、Circle(x,y,r) |
| 执行路径 | Fill()、Stroke()、Clip() |
| 状态 | Save()、Restore() |
| 变换 | Translate(x,y)、Rotate(radians)、Scale(x,y)、ResetTransform() |
| 文字 | Font(size float64, weight FontWeight, family string)、TextAlign(TextAlignment)、Baseline(CanvasBaseline) |
| 文字绘制 | FillText(text string,x,y float64)、StrokeText(text string,x,y float64)、MeasureText(text string) float64 |
| 图片 | DrawImage(image *ImageWidget,x,y,w,h float64) |

坐标和长度参数为 float64。原点在左上，X 向右、Y 向下；角度以弧度为单位。绘制路径需 BeginPath 后添加几何，再调用 Fill 或 Stroke；Clip 改变之后的绘制裁剪，通常配合 Save/Restore。

LineCap：CapButt、CapRound、CapSquare；LineJoin：JoinMiter、JoinRound、JoinBevel。
CanvasBaseline：BaselineAlphabetic、BaselineTop、BaselineMiddle、BaselineBottom。
DrawImage 应在图片加载完成后使用。

鼠标/指针事件可配合 CanvasPoint 实现画笔等交互；完整可绘制 Canvas 见 [features 示例](../examples/features/main.go)。

Canvas 是即时绘制接口，不维护可编辑的图形节点树，也不包含 WebGL 渲染器。

## Chart

统一构造函数 `Chart(kind ChartKind)`，支持六种图表。

| 类型 | 对应常量 | 数据 |
|---|---|---|
| 折线 | ChartLine | Labels + Series.Values |
| 面积 | ChartArea | Labels + Series.Values |
| 柱状 | ChartBar | Labels + Series.Values |
| 散点 | ChartScatter | Series.Points |
| 饼图 | ChartPie | Slices |
| 环形 | ChartDonut | Slices |

### 分类数据

```go
chart := ui.Chart(ui.ChartLine).SetData(ui.ChartProps{
    Kind: ui.ChartLine,
    Title: "请求趋势",
    Labels: []string{"Mon", "Tue", "Wed", "Thu", "Fri"},
    Series: []ui.ChartSeries{
        {Name: "Requests", Color: "#6366F1", Values: []float64{12, 18, 15, 27, 32}},
        {Name: "Errors", Values: []float64{2, 1, 4, 3, 1}},
    },
    Unit: " 次", ShowData: true,
    Width: 640, Height: 320,
}).FillWidth()

chart.SetSeriesValue(0, 4, 45)
```

ChartArea、ChartBar 使用相同的分类数据结构。

### 散点

```go
scatter := ui.Chart(ui.ChartScatter).
    Axes("耗时", "吞吐量").Units(" ms", "").
    SetSeries(ui.ChartSeries{
        Name: "Benchmark",
        Points: []ui.ChartPoint{{X: 10, Y: 120}, {X: 20, Y: 150}, {X: 35, Y: 90}},
    })
```

### 饼图 / 环形图

```go
pie := ui.Chart(ui.ChartDonut).
    SetTitle("存储分布").
    SetSlices(
        ui.ChartSlice{Label: "源码", Value: 35, Color: "#6366F1"},
        ui.ChartSlice{Label: "资源", Value: 65},
    )
```

### 配置与更新

| 类型 | 字段 |
|---|---|
| ChartProps | Kind、Title、Description、Labels、Series、Slices、Width、Height、Unit、XUnit、XLabel、YLabel、HideLegend、HideGrid、ShowData |
| ChartSeries | Name、Color (string)、Values ([]float64)、Points ([]ChartPoint) |
| ChartPoint | X、Y (float64) |
| ChartSlice | Label、Color (string)、Value (float64) |

ChartSeries.Color 和 ChartSlice.Color 使用可选十六进制颜色字符串，如 "#6366F1"，不是通用 Color 类型。未设置时采用图表默认配色。

| 方法 | 说明 |
|---|---|
| `SetData(ChartProps)` | 替换全部配置，包括 Kind |
| `SetKind(ChartKind)` | 切换图表类型 |
| `SetTitle(string)` / `SetDescription(string)` | 标题 / 描述 |
| `SetLabels(...string)` / `SetSeries(...ChartSeries)` | 替换分类标签 / 系列 |
| `SetSlices(...ChartSlice)` | 替换饼图数据 |
| `Viewport(width, height int)` | 内部图表视口尺寸 |
| `Axes(x, y string)` / `Units(x, y string)` | 坐标轴标题 / 单位 |
| `ShowLegend(bool)` / `ShowGrid(bool)` / `ShowData(bool)` | 图例 / 网格 / 数据标记 |
| `SetSeriesValue(series,index int,value float64)` | 更新 Values 内某个值（从 0 开始） |
| `MarkCount() int` | 当前渲染的数据标记数量 |
| `ViewportSize() string` | 内部视口尺寸字符串 |

图表使用内部 SVG 绘制，更新只重绘当前图表，而非整棵 UI。非有限值视为缺失；饼图数据使用非负值。暂未提供缩放、选区、图表数据点点击回调等高级交互。

## ClipPath

ClipPath 改变组件及子组件的可见形状，不改变布局占位；所有 Widget 都可以设置。

```go
round := ui.Image("https://example.com/avatar.png").
    WidthPx(80).HeightPx(80).Fit(ui.FitCover).
    ClipPath(ui.CircleClip(ui.Percent(50), ui.Percent(50), ui.Percent(50)))

triangle := ui.Box().WidthPx(120).HeightPx(100).
    Background(ui.RGB(0x6366F1)).
    ClipPath(ui.PolygonClip(
        ui.ClipPoint{X: ui.Percent(50), Y: ui.Percent(0)},
        ui.ClipPoint{X: ui.Percent(100), Y: ui.Percent(100)},
        ui.ClipPoint{X: ui.Percent(0), Y: ui.Percent(100)},
    ))
```

| 构造函数 | 说明 |
|---|---|
| `CircleClip(radius, x, y DefiniteLength)` | 圆半径及圆心 |
| `EllipseClip(rx, ry, x, y DefiniteLength)` | 椭圆半径及圆心 |
| `InsetClip(top, right, bottom, left DefiniteLength)` | 从四边向内裁剪 |
| `PolygonClip(points ...ClipPoint)` | 多边形，至少三个点 |

用 `ClipPath(shape)` 设置，`ClearClipPath()` 取消；长度可使用 Px、Percent 等类型安全构造器。
普通矩形溢出裁剪使用 [Box.Clip(true)](layout.md)，Canvas 绘图内部裁剪使用 Painter.Clip。
