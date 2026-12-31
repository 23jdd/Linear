# 基础控件与文字样式

[返回组件手册](components.md) · [通用 Widget API](widget.md)

## 通用枚举

| 类型 | 可用常量 |
|---|---|
| Variant | Primary、Secondary、Ghost、Danger、Outline |
| Size | Small、Medium、Large |
| Tone | Neutral、Accent、Success、Warning、Error、Info |
| IconName | IconPlus、IconCheck、IconClose、IconChevronDown、IconChevronRight、IconChevronLeft、IconSearch、IconSettings、IconGrid、IconMoon、IconSun、IconBox、IconEdit、IconTrash、IconArrowRight、IconInfo、IconWarning、IconMore |

这些是内置样式选项，并非 CSS 类名。各组件只支持其公开方法对应的枚举，例如 Button.Variant、Badge.Tone。

## Text / Label / Heading

均返回 TextWidget，可直接修改内容。

```go
title := ui.Heading("Project")
label := ui.Label("Username")
text := ui.Text("Edit project settings").Muted()
text.SetText("Settings saved")
fmt.Println(text.Text())
```

| 方法 | 说明 |
|---|---|
| SetText(string) | 替换文本，不解析 HTML |
| Text() string | 获取文本 |
| Muted() | 应用主题次要文本颜色 |
| SetMuted(bool) | 启用或取消次要文本样式 |
| For(string) | Label 关联目标输入控件的 ID |
| Ellipsis(bool) | 单行溢出省略 |
| MaxLines(int) | 多行省略，0 恢复常规显示 |
| Selectable(bool) | 允许或禁止选择文本 |

### 文字样式

以下方法适用于通用 Widget；Text、Label、Heading 支持更专门的截断和选择行为。

```go
ui.Text("Hello").
    FontFamily("Segoe UI", "Microsoft YaHei").
    FontSize(18).FontWeight(ui.WeightSemibold).
    Italic(true).Underline(true).
    TextAlign(ui.TextCenter).LineHeight(1.5).
    LetterSpacing(0.5).WidthPx(200).MaxLines(2)
```

| 方法 | 参数 / 含义 |
|---|---|
| FontFamily(...string) | 字体优先顺序，空列表清除显式设置 |
| Font(FontKind) | FontSans、FontSerif、FontMono |
| FontSize(float64) | CSS 像素 |
| FontWeight(FontWeight) | WeightThin、WeightExtraLight、WeightLight、WeightNormal、WeightMedium、WeightSemibold、WeightBold、WeightExtraBold、WeightBlack |
| Bold() | 快捷设置粗体 |
| Italic(bool) | 斜体开关 |
| TextAlign(TextAlignment) | TextLeft、TextCenter、TextRight、TextJustify |
| Color(Color) | 文字颜色 |
| LineHeight(float64) | 行高倍数，例如 1.5 |
| LetterSpacing(float64) | 字距，像素 |
| TextIndent(float64) | 首行缩进，像素 |
| Decoration(TextDecoration) | DecorationNone、DecorationUnderline、DecorationOverline、DecorationStrikeThrough |
| Underline(bool) | 下划线开关 |
| DecorationColor(Color) | 文本装饰颜色 |
| WrapText(TextWrap) | WrapNormal、WrapNone、WrapPreserve、WrapAnywhere |

WrapNormal 使用常规换行，WrapNone 禁止换行，WrapPreserve 保留原有换行和空白，
WrapAnywhere 允许长单词在任意位置折断。Ellipsis/MaxLines 通常需要明确的可用宽度；
它们只改变显示，不截断 SetText/Text 中的真实内容。两种截断方式相互替换。

## RichText / Span

RichText 将多个具有独立样式的 Span、Link、LineBreak 和 InlineImage 放在同一段原生行内文本流中，保留空白、自然换行与文字选择能力。

```go
rich := ui.RichText(
    ui.Span("Hello "),
    ui.Span("World").Bold(true),
    ui.Span(" Go").Color("#00ADD8"),
    ui.Span(" WASM").Italic(true),
).FontSize(18)
```

Span 是保留式文本控件，可直接修改局部内容和样式：

```go
value := ui.Span("0").Bold(true).ColorValue(ui.RGB(0x6366F1))
label := ui.RichText(ui.Span("Count: "), value)
button := ui.Button("增加").OnClick(func() {
    value.SetText("1").Color("#00ADD8")
})
ui.Run(ui.Column(label, button))
```

| Span API | 说明 |
|---|---|
| Span(text string) | 创建行内文本段 |
| SetText(string) / Text() string | 更新 / 读取该段文字 |
| Bold(bool) | 粗体 / 正常字重 |
| Color(hex string) | 经验证的十六进制颜色，支持 #RGB、#RGBA、#RRGGBB、#RRGGBBAA |
| ColorValue(Color) | 使用已有 RGB / RGBA 类型安全颜色 |
| Italic(bool)、Underline(bool)、StrikeThrough(bool) | 斜体、下划线、删除线 |
| FontSize(float64)、FontWeight(FontWeight)、FontFamily(...string) | 字体属性 |
| Background(Color) | 局部背景色 |

Span 会继承 RichText 的字体、字号、颜色等默认文字样式，单独指定的属性优先。Color 的字符串参数仅接受合法十六进制颜色；不接受任意 CSS，非法输入会 panic。其他控件继续使用原有 Color(Color) API。

| RichText API | 说明 |
|---|---|
| RichText(items ...Inline) | 创建富文本控件，接受 Span、Link、RouteLink、LineBreak 和 InlineImage |
| SetSpans(items ...Inline) | 替换内容，保留再次传入的控件实例 |
| Add(items ...Inline) / Clear() | 追加 / 清空内容 |
| SetText(string) / Text() string | 替换为纯文本 / 获取全部文本（LineBreak 转为换行，图片转为 Alt 文本） |
| Selectable(bool) | 是否允许文字选择 |
| Ellipsis(bool) / MaxLines(int) | 整段文本的截断行为 |

可在同一段中放置真正的链接：

```go
ui.RichText(
    ui.Span("阅读 "),
    ui.Link("Go 文档", "https://go.dev/doc/").NewTab(true),
    ui.Span(" 或 "),
    ui.RouteLink("打开设置", "/settings"),
).LineHeight(1.6)
```


### LineBreak / InlineImage

```go
ui.RichText(
    ui.Span("第一行").Bold(true),
    ui.LineBreak(),
    ui.InlineImage("/logo.png").HeightPx(20).Alt("Logo"),
    ui.Span(" 第二行"),
).FontSize(16)
```

| API | 说明 |
|---|---|
| LineBreak() | 原生行内强制换行 |
| InlineImage(source string) | 行内图片，默认高度为一个当前字号单位、宽度自动、垂直居中 |
| InlineImageBytes(format ImageFormat, data []byte) | 从 Go 字节创建行内图片 |

InlineImage 返回 ImageWidget，可继续使用 WidthPx、HeightPx、Fit、Alt、SetSource、SetBytes、OnLoad 等现有 Image API。普通 Image 在 RichText 中也参与行内排版，但不自动缩小到字号大小。RichText.Text() 将 LineBreak 转为换行符、图片转为 Alt 文本；无 Alt 时不额外插入文字。
RichText 本身继承 Widget 的链式属性，适合放入任意布局。Span 不解析 HTML，所有内容作为普通文本。这里的富文本是展示控件，不是可编辑富文本编辑器。
## Button / IconButton

```go
button := ui.Button("Create").
    Icon(ui.IconPlus).
    Variant(ui.Primary).
    Size(ui.Medium).
    OnClick(func() { ui.Toast("Created") })

deleteButton := ui.IconButton(ui.IconTrash, "Delete").Variant(ui.Danger)
button.SetLoading(true)
button.SetLoading(false).SetEnabled(false)
```

| 方法 | 行为 |
|---|---|
| SetText(string)、Text() string | 更新/读取按钮文字 |
| Variant(Variant)、Size(Size) | 视觉样式 |
| Icon(IconValue) | 设置内置或自定义图标；空值去除图标 |
| IconSource(string) | 通过图片 URL 设置图标；空地址清除图标 |
| IconBytes(ImageFormat, []byte) | 通过嵌入图片字节设置图标；空数据清除图标 |
| SetEnabled(bool) | 禁用/启用 |
| SetLoading(bool) | 显示加载指示器并禁用，结束后恢复启用设定 |
| Submit() | 设为 Form 的提交按钮 |
| Click() | 程序触发按钮点击（禁用时浏览器不触发） |
| OnClick(func()) | 继承的点击事件 |

IconButton 的第二个参数是可访问名称/提示文字，不是按钮中可见的文本。
普通 Button 默认是非提交按钮，需要 Submit() 才提交所在 Form。

## Icon

```go
ui.Icon(ui.IconSettings).Color(ui.RGB(0x6366F1)).WidthPx(20).HeightPx(20)
```

Icon 支持内置 SVG 图标和自定义图片。所有带 Icon 字段或 Icon 方法的组件统一接受 `IconValue`；它与原有 `IconName` 完全兼容。

```go
// 同一个图标值可在任意组件、任意数量的条目中复用。
settings := ui.IconSource("/icons/settings.svg")
ui.Icon(settings).WidthPx(24).HeightPx(24)
ui.Button("设置").Icon(settings)
ui.IconButton(settings, "设置")
ui.List(ui.ListItem{Title: "设置", Icon: settings})
ui.Tree(ui.TreeNode{Label: "设置", Icon: settings})
ui.Sidebar("导航", ui.NavItem{Label: "设置", Icon: settings})
ui.Dropdown("操作", ui.MenuItem{Label: "设置", Icon: settings})
ui.CommandPalette(ui.CommandItem{Label: "设置", Icon: settings})
```

也可以通过 `go:embed` 将 SVG、PNG 等图片直接嵌入 WASM：

```go
// 在 Go 源码顶部声明，并导入 _ "embed"。
//go:embed icons/settings.svg
var settingsSVG []byte
```

```go
custom := ui.IconBytes(ui.ImageSVG, settingsSVG)
ui.Button("设置").Icon(custom)
ui.Button("设置").IconBytes(ui.ImageSVG, settingsSVG)
ui.Button("设置").IconSource("/icons/settings.svg")
```

`IconSource` 支持浏览器可访问的相对路径、绝对 URL 和 data URL；`IconBytes` 支持 ImageFormat 中的全部格式。图标值不是 Widget，可以安全地在多处使用；每次渲染会创建独立的节点。自定义图标默认 16 × 16 px，保持原始比例。内置 SVG 使用当前文字颜色，而自定义图片保留自身颜色，不会随主题自动着色。任意尺寸的普通图片使用 Image。

## Badge

```go
badge := ui.Badge("In Progress").Tone(ui.Warning).Dot(true)
badge.SetText("Done").Tone(ui.Success)
```

专用方法：SetText(string)、Tone(Tone)、Dot(bool)。不含独立点击逻辑，可使用通用 OnClick。

## Avatar

```go
avatar := ui.Avatar("Alex Chen").Size(ui.Large).Tone(ui.Accent)
avatar.SetImage("/avatar.png")
avatar.SetImage("") // 恢复姓名形式的头像
```

专用方法：SetName(string)、SetImage(string)、Size(Size)、Tone(Tone)。
Image URL 必须可被浏览器访问。

## Separator / Skeleton / Kbd / Tooltip

```go
ui.Separator()
ui.Skeleton().WidthPx(160).HeightPx(12)
ui.Kbd("Ctrl K")
ui.Tooltip("Create a new project", ui.IconButton(ui.IconPlus, "New project"))
```

| 构造 | 行为 |
|---|---|
| Separator() | 分隔线 |
| Skeleton() | 用于加载状态的占位条，可以设置尺寸 |
| Kbd(string) | 快捷键文字徽标 |
| Tooltip(text string, content Component) | 包装一个控件，在悬停时展示提示 |

均返回 PlainWidget，使用通用样式。Tooltip 接管传入的子控件位置，不会复制该控件。

## ThemeToggle

```go
ui.ThemeToggle()
```

返回预绑定主题切换事件的 ButtonWidget。点击默认在 Light/Dark 间切换；
如自行覆盖 OnClick，应在回调内调用 ToggleTheme() 才保留切换能力。

## Progress

```go
progress := ui.Progress(35).Label("Download").Tone(ui.Accent)
progress.SetValue(80)
fmt.Println(progress.Value())
```

SetValue(int) 使用 0–100 的百分比，并限制超界值；Value() int 获取当前值。
Label(string) 设置标题；Tone(Tone) 设置状态色。需要任意自定义形状时，可用 Box 构建业务进度控件。

## Alert

```go
alert := ui.Alert("Success", "The task was saved.").Tone(ui.Success)
alert.SetTitle("Warning").SetText("Check your settings.").Tone(ui.Warning)
```

Alert(title, message string) 生成内联提示，支持 SetTitle、SetText、Tone。
需要浮层通知时使用 [Toast](interaction.md#toast)。

## EmptyState

```go
empty := ui.EmptyState("No issues", "Create your first issue").
    Icon(ui.IconBox).
    Actions(ui.Button("New issue").OnClick(func() { ui.Toast("Create") }))
```

专用方法：SetTitle(string)、SetDescription(string)、Icon(IconValue)、Actions(...Component)。
Actions 会替换之前的操作区域。可与数据表或列表通过 SetVisible/SetChildren 显式切换。

图片与绘制控件见 [Image、Canvas 和 Chart](graphics.md)。

## Link / RouteLink

原生链接控件，支持键盘焦点、Enter 激活、鼠标中键、新标签页和浏览器链接菜单。

```go
website := ui.Link("Go 官网", "https://go.dev").NewTab(true)
page := ui.RouteLink("项目详情", "/projects/42")
page.SetHref("/projects/99").SetText("项目 99")

cardLink := ui.Link("", "/projects/42").SetChildren(
    ui.Row(ui.Icon(ui.IconBox), ui.Text("项目详情")).Gap(8),
)
```

| API | 说明 |
|---|---|
| Link(text, href string) | 普通浏览器链接 |
| RouteLink(text, href string) | 同源 SPA 路由链接 |
| SetText(string) / Text() string | 设置 / 查询文本 |
| SetHref(string) / Href() string | 设置 / 查询原始链接地址 |
| SetChildren(...Component) | 替换为非交互组件内容 |
| NewTab(bool) | 新标签页打开，自动使用安全 rel 属性 |
| Route(bool) | 启用 / 禁用同源 SPA 路由导航 |

允许相对路径、片段、HTTP(S)、mailto、tel 和 blob 地址；不允许可执行 URL 或其他未支持的协议。普通 Link 走浏览器原生导航。RouteLink 在 Mount 后拦截无修饰键的普通同源点击，通过现有 Router 更新路径；外部地址、新标签页或修饰键点击保留原生行为。OnClickEvent 中调用 PreventDefault() 可以阻止导航。

不要在 Link 内嵌套 Button、Input、其他 Link 等交互元素。更多路由用法见 [应用与路由](application.md)。
