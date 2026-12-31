# 布局与自定义控件

[返回组件手册](components.md) · [Widget 通用方法](widget.md)

## 布局组件

| 构造 | 默认行为 |
|---|---|
| Flex(items ...Component) | 横向弹性布局 |
| Row(items ...Component) | Flex 的水平布局入口 |
| Stack(items ...Component) | 纵向弹性布局，不是 Z 轴叠层 |
| Column(items ...Component) | Stack 的垂直布局入口 |
| Grid(columns int, items ...Component) | 等宽列，按添加顺序自动换行 |
| Container(items ...Component) | 普通内容容器，默认最大宽度 1200px |
| Scroll(items ...Component) | 可滚动容器，子项保持正常流 |
| Spacer() | 弹性占位，Grow(1) |

这些构造函数返回 LayoutWidget，通用尺寸属性返回该类型。

## Flex / Row / Column

```go
ui.Row(
    ui.Label("Workspace"),
    ui.Spacer(),
    ui.Button("Create").Shrink(0),
).Align(ui.AlignCenter).Gap(12).Padding(16).FillWidth()

ui.Column(
    ui.Heading("Settings"),
    ui.Input("Name"),
    ui.Button("Save"),
).Gap(10)
```

| 方法 | 参数 |
|---|---|
| Direction | Horizontal、Vertical、HorizontalReverse、VerticalReverse |
| Align | AlignStretch、AlignStart、AlignCenter、AlignEnd、AlignBaseline（交叉轴） |
| Justify | JustifyStart、JustifyCenter、JustifyEnd、JustifyBetween、JustifyAround、JustifyEvenly（主轴） |
| Gap | float64，子项间隔像素 |
| Wrap | bool，允许主轴空间不足时换行 |
| Add、SetChildren | ...Component |
| Clear | 无参数 |

常用分栏布局：

```go
ui.Row(
    ui.Sidebar("Workspace").WidthPx(220).Shrink(0),
    ui.Column(
        ui.Header("Dashboard"),
        ui.Scroll(ui.Column(ui.Text("Content")).Gap(12)).
            Grow(1).MinHeight(ui.Px(0)),
    ).Grow(1).MinWidth(ui.Px(0)),
).HeightPx(640)
```

Flex 的 Grow 只在有剩余空间时起作用。Scroll 嵌套于 Flex 时通常需要高度约束和 MinHeight(Px(0))，
防止内容自身的最小尺寸把父容器撑开。

## Grid

```go
grid := ui.Grid(3, ui.Card("A"), ui.Card("B"), ui.Card("C"), ui.Card("D")).Gap(12)
grid.Columns(2)
grid.Add(ui.Card("E"))
```

默认等宽列，宽度约为 (可用宽度 - 总列间距) / 列数。列数最少为 1；
不同行的高度由内容决定。当前不支持显式行列坐标、跨行、跨列、独立列宽和行高。
复杂结构优先使用 Row、Column 嵌套。

## Scroll

```go
scroll := ui.Scroll(
    ui.Column(ui.Text("One"), ui.Text("Two"), ui.Text("Three")).Gap(12),
).HeightPx(160).Scrollbar(ui.ScrollbarHover)
```

Scroll 本身不强制 Flex 方向；若需要纵向排列和间距，可在内部放 Column。
需要给滚动区域一个可用高度/宽度，否则通常会随内容增长。
滚动条配置见 [滚动条手册](scrollbar.md)。大量等高数据请使用 [VirtualList](data.md#virtuallist)。

## Card / Header / Sidebar

```go
card := ui.Card("Project", ui.Text("Description")).
    SetDescription("Project information")
card.Add(ui.Button("Edit"))

header := ui.Header("Dashboard", ui.ThemeToggle()).
    SetDescription("Workspace overview")

sidebar := ui.Sidebar("Workspace",
    ui.NavItem{Label: "Home", Icon: ui.IconGrid, Active: true, OnClick: func() {
        _ = ui.Navigate("/")
    }},
    ui.NavItem{Label: "Settings", Icon: ui.IconSettings, OnClick: func() {
        _ = ui.Navigate("/settings")
    }},
).SetFooter(ui.ThemeToggle()).WidthPx(220)
```

| 控件 | 专用方法 |
|---|---|
| CardWidget | SetTitle(string)、SetDescription(string)、Add(...Component)、SetChildren(...Component)、Clear() |
| HeaderWidget | SetTitle(string)、SetDescription(string)、SetActions(...Component) |
| SidebarWidget | SetTitle(string)、SetItems(...NavItem)、SetFooter(...Component)、SetActive(index int) |

NavItem 字段：Label string、Icon IconValue、Active bool、Disabled bool、OnClick func()。
SetActive 使用从 0 开始的索引，无效索引清除活动状态；它只负责导航外观，不会自动进行路由跳转。

## Box

Box 是透明、无边框、没有强制布局方向的矩形容器。它建立自身局部坐标系，可以作为自定义控件外壳。

```go
box := ui.Box(
    ui.Text("Hello").At(12, 12),
    ui.Box().WidthPx(80).HeightPx(80).
        Background(ui.RGB(0x6366F1)).Radius(40).At(120, -10),
).WidthPx(160).HeightPx(80).
    Border(1, ui.RGB(0x80849B)).Radius(10).Clip(true)
```

| 方法 | 说明 |
|---|---|
| Add、SetChildren | ...Component，管理子组件 |
| Clear | 清空子组件并释放监听 |
| Clip(bool)、IsClipped() | 切换/读取矩形与圆角越界裁剪（默认关闭） |
| Border(width float64, color Color) | 设置实线边框 |
| BorderWidth(px float64) | 设置边框宽度，0 隐藏 |
| BorderColor(color Color) | 设置边框颜色 |

普通子项按正常布局排列；需要 Flex 时把 Row/Column 放入 Box。At(x,y) 使用局部像素坐标。
Clip(true) 对越界子组件生效，不会改变布局尺寸。ClipPath 是独立的几何遮罩，见 [图形与媒体](graphics.md#clippath)。

## 自定义 Widget

```go
type Meter struct {
    *ui.BoxWidget
    fill *ui.BoxWidget
}

func NewMeter() *Meter {
    fill := ui.Box().FillHeight().Width(ui.Percent(0)).
        Background(ui.RGB(0x6366F1))
    return &Meter{
        BoxWidget: ui.Box(fill).HeightPx(12).FillWidth().
            Radius(6).Background(ui.RGB(0x27272A)).Clip(true),
        fill: fill,
    }
}

func (m *Meter) SetValue(value float64) {
    m.fill.Width(ui.Percent(min(max(value, 0), 100)))
}
```

应用只需要保存控件指针和普通状态：

```go
meter := NewMeter()
ui.Run(ui.Column(
    meter,
    ui.Slider("Progress").OnChange(func(v float64) { meter.SetValue(v) }),
).Gap(12).Padding(16))
```

嵌入已有 Widget 即可参与 Component 组合，不需要实现私有 DOM 方法。
嵌入的链式方法会返回其原始具体控件类型（例如 *BoxWidget），如需自定义类型的链式 API，
可在业务 struct 上自行封装返回 *Meter 的方法。
完整示例见 [examples/custom](../examples/custom/main.go)。

## 自定义文本输入

使用 `Box().Edit()` 接收文本和 IME 输入，不自动渲染 DOM。详见[底层文本输入](edit.md)及自定义 Editor 示例。
