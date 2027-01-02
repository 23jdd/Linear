<p align="center">
  <img src="logo.svg" width="108" alt="Linear UI logo" />
</p>

<h1 align="center">Linear UI</h1>

<p align="center"><strong>用 Go 开发 Web UI，像开发桌面应用一样。</strong></p>

<p align="center">
  <a href="https://github.com/23jdd/Linear/actions/workflows/ci.yml"><img src="https://github.com/23jdd/Linear/actions/workflows/ci.yml/badge.svg" alt="CI" /></a>
  &nbsp; Go 1.27+ &nbsp;·&nbsp; WebAssembly
</p>

<p align="center">
  <a href="#快速开始">快速开始</a> ·
  <a href="#组件总览">组件总览</a> ·
  <a href="#示例">示例</a> ·
  <a href="docs/components.md">开发文档</a>
</p>

Linear 是一个基于 Go WebAssembly 的命令式 Web UI 组件库，底层使用 [23jdd/dom](https://github.com/23jdd/dom)，采用独立的简洁视觉主题。它以 WPF、Swing、Slint 的桌面 GUI 编程体验为目标：创建控件、设置属性、注册事件，然后直接更新控件。

**应用开发只需要 Go。** 不需要编写 HTML、CSS 或 JavaScript，不依赖 npm、响应式状态系统或虚拟 DOM。

![Linear UI Component Showcase](docs/showcase.jpg)

## 核心特性

- **命令式更新** — 使用 `SetText`、`SetValue`、`SetChecked` 等方法直接修改控件，而不是重新构建整棵 UI 树。
- **类型安全** — 通过链式 API 设置布局、外观、控件属性和事件。
- **自定义控件** — 使用 `Box`、Canvas、ClipPath、实际尺寸测量和指针事件组合自己的控件。
- **丰富组件** — 表单、数据表格、图表、虚拟列表、菜单、弹窗和应用路由。
- **视觉系统** — 支持亮色、暗色、系统主题、自定义图标、渐变、阴影和动画。

内置 **10 套主题**（Light、Dark、Graphite、Midnight、Ocean、Forest、Plum、Sand、Rose、HighContrast）及 System 模式。调用 `ui.SetTheme(ui.Ocean)` 切换，使用 `ui.ThemeSelect()` 提供下拉选择器。支持自定义调色板，详见 [主题文档](docs/application.md)。

## 快速开始

需要 Go 1.27 或以上版本，以及支持 WebAssembly 的浏览器。

### 运行仓库示例

```bash
git clone https://github.com/23jdd/Linear.git
cd Linear
go run ./cmd/linear ./examples/showcase
```

打开 <http://127.0.0.1:8080>。开发命令自动构建 WASM，并提供启动页面和 Go runtime loader。

### 创建自己的应用

```bash
mkdir hello-linear
cd hello-linear
go mod init hello-linear
go get github.com/23jdd/Linear
```

创建 `main.go`：

```go
package main

import (
    "strconv"

    ui "github.com/23jdd/Linear"
)

func main() {
    ui.SetTitle("Hello Linear")

    count := 0
    label := ui.Label("0").FontSize(32).Bold()
    button := ui.Button("增加").OnClick(func() {
        count++
        label.SetText(strconv.Itoa(count))
    })

    ui.Run(ui.Column(label, button).Gap(12).Padding(24))
}
```

启动应用：

```bash
go run github.com/23jdd/Linear/cmd/linear .
```

普通 Go 变量不会自动更新 UI；需要更新哪个控件，就直接调用其方法。

## 组件总览

| 类别 | 组件 |
| --- | --- |
| 布局 | Box、Flex、Row、Column、Stack、Grid、Container、Scroll、Spacer、Card、Header、Sidebar |
| 基础 | Text、Label、Heading、RichText、Span、LineBreak、InlineImage、Link、RouteLink、Button、IconButton、Icon、Badge、Avatar、Separator、Skeleton、Kbd、Tooltip、Progress、Alert、EmptyState、ThemeToggle、ThemeSelect |
| 输入 | Input、Textbox、Textarea、DatePicker、NumberInput、Select、Combobox、Checkbox、Radio、RadioGroup、Switch、Slider、FileUpload、OpenFileDialog、OpenDirectoryDialog、Form |
| 数据 | Table、DataGrid（虚拟滚动、排序、列宽调整、编辑）、List、Tree、Accordion、Tabs、Breadcrumb、Pagination、VirtualList |
| 桌面 | MenuBar、ToolBar、StatusBar、ColorPicker、PropertyGrid、Timeline、Calendar、Carousel、SplitButton、NumberSlider |
| 交互 | Dropdown、Popover、Dialog、Drawer、Toast、ToastRegion、ContextMenu、CommandPalette、Resizable |
| 图形 | Image、Canvas、Chart（折线、面积、柱状、散点、饼图、环形图） |
| 应用 | Router、主题、浏览器标题和图标、Open、DownLoad、LocalStorage、Clipboard、Notification、Shortcut、Command、键鼠与 Pointer 事件 |

## 开发体验

### 链式布局

```go
ui.Row(
    ui.Text("Project"),
    ui.Spacer(),
    ui.Button("Create").Icon(ui.IconPlus),
).Align(ui.AlignCenter).Gap(12).Padding(16).FillWidth()
```

### 自定义控件

`Box` 是一个没有预设外观的矩形容器。通过尺寸、背景、边框、定位和裁剪，可以像桌面 GUI 一样组合控件。

```go
ui.Box(
    ui.Text("Custom widget").At(12, 12),
    ui.Box().WidthPx(80).HeightPx(80).
        Background(ui.RGB(0x6366F1)).Radius(40).At(120, -12),
).WidthPx(220).HeightPx(80).
    Border(1, ui.RGB(0x80849B)).Radius(12).Clip(true)
```

`At(x, y)` 使用相对最近定位容器的像素坐标，`InFlow()` 恢复普通布局。应用可通过嵌入 `*ui.BoxWidget` 实现可复用组件，还支持几何裁剪、渐变、阴影、实际尺寸测量和 Pointer Capture。

### 富文本、自定义图标与应用

```go
ui.RichText(
    ui.Span("Hello "),
    ui.Span("Go").Bold(true).Color("#00ADD8"),
    ui.Span(" WASM").Italic(true),
)

icon := ui.IconSource("/icons/settings.svg")
ui.List(ui.ListItem{Title: "Settings", Icon: icon})

ui.SetTitle("My App")
ui.SetTheme(ui.Dark)
```

`IconSource` 和 `IconBytes` 创建的图标可以在 Button、List、Tree、Sidebar 和菜单等组件中复用。外部资源需由服务器提供，也可以使用 `go:embed` 嵌入图片。应用还可以使用 `Open` 打开网页、`DownLoad` 下载文件，以及 `Router` 实现无刷新路由导航。

## 示例

| 示例 | 说明 |
| --- | --- |
| [Counter](examples/counter/main.go) | 最基础的命令式状态更新 |
| [Showcase](examples/showcase/main.go) | 完整组件、表单、图表、富文本和图标展示 |
| [Custom widgets](examples/custom/main.go) | Box 自定义控件、定位与裁剪 |
| [Custom Slider](examples/customslider/main.go) | 纯 Box 实现滑块和 RGB Color Picker |
| [Easy Editor](examples/editor/main.go) | Box + Canvas 自定义文本、光标、选区和 IME |
| [Fetch](examples/fetch/main.go) | Browser Fetch HTTP 请求与取消示例 |
| [Desktop](examples/desktop/main.go) | 菜单栏、属性编辑器、日历、剪贴板及命令 |
| [Media players](examples/media/main.go) | 视频和音频播放、自定义控制栏、本地文件 |
| [Advanced features](examples/features/main.go) | 虚拟列表、Canvas、事件、动画、路由和主题 |

```bash
go run ./cmd/linear ./examples/customslider
go run ./cmd/linear ./examples/editor
go run ./cmd/linear ./examples/fetch
go run ./cmd/linear ./examples/desktop
go run ./cmd/linear ./examples/media
go run ./cmd/linear ./examples/features
```

## 开发文档

| 文档 | 内容 |
| --- | --- |
| [组件手册](docs/components.md) | 完整组件目录与快速开始 |
| [应用与路由](docs/application.md) | 标题、图标、主题、Router、文件操作 |
| [Widget API](docs/widget.md) | 通用属性、事件、生命周期 |
| [外观与测量](docs/appearance.md) | 渐变、阴影、Hover/Pressed、Bounds、实际尺寸 |
| [布局与自定义控件](docs/layout.md) | Box、Flex、Grid、定位与裁剪 |
| [基础控件](docs/basic.md) | 文字、富文本、图标、按钮、链接 |
| [表单控件](docs/forms.md) | 输入、选择、滑块、文件上传 |
| [底层文本输入](docs/edit.md) | EditContext、IME、UTF-8 索引、自定义编辑器 |
| [HTTP Fetch](docs/fetch.md) | 泛型 JSON、链式请求、文件上传与异步取消 |
| [桌面控件与应用能力](docs/desktop.md) | Clipboard、Notification、Shortcut、Command、10 个控件 |
| [数据与导航](docs/data.md) | 表格、列表、树、标签页、虚拟列表 |
| [交互组件](docs/interaction.md) | 弹窗、菜单、Toast、命令面板 |
| [音频和视频](docs/media.md) | Video、Audio、播放控制、本地文件、屏幕流预览 |
| [图形与媒体](docs/graphics.md) | Image、Canvas、Chart、ClipPath |
| [滚动条](docs/scrollbar.md) | 滚动条主题与样式 |
| [完整 API 参考](docs/api.md) | 由源码生成的公开签名 |

## 编译与部署

应用的目标平台为 `GOOS=js`、`GOARCH=wasm`。

Linux / macOS：

```bash
GOOS=js GOARCH=wasm CGO_ENABLED=0 go build -o app.wasm ./examples/counter
```

Windows PowerShell：

```powershell
$env:GOOS = "js"
$env:GOARCH = "wasm"
$env:CGO_ENABLED = "0"
go build -o app.wasm ./examples/counter
```

部署需要 HTTP 服务提供 WASM 文件、启动页面和与编译器匹配的 `wasm_exec.js`；WASM 的 MIME 类型应为 `application/wasm`。使用 Router 时，应为应用路径配置启动页面回退。`cmd/linear` 已提供本地开发所需的启动流程，该命令本身使用宿主机环境运行。

## 开发与测试

```bash
go test ./...
go run ./cmd/docgen
go run ./cmd/docgen -check
```

GitHub CI 检查代码格式、原生测试、WASM 编译、浏览器测试、示例构建和 API 文档，详见 [CI 配置](.github/workflows/ci.yml)。


## Dock 工作区

支持五区停靠、标签合并、边缘尺寸调整和布局恢复，以及原生打印、屏幕捕获、窗口尺寸监听和 Vh/Vw 单位。

```bash
go run ./cmd/linear ./examples/workspace
```

详见 [DockLayout 与浏览器工作区](docs/workspace.md)。
