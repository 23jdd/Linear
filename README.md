<p align="center">
  <img src="logo.svg" width="108" alt="Linear UI logo" />
</p>

<h1 align="center">Linear UI</h1>

<p align="center"><strong>用 Go 开发 Web UI，像开发桌面应用一样。</strong></p>

<p align="center">
  <a href="https://github.com/23jdd/Linear/actions/workflows/ci.yml"><img src="https://github.com/23jdd/Linear/actions/workflows/ci.yml/badge.svg" alt="CI" /></a>
  &nbsp; Go 1.27+ &nbsp;·&nbsp; WebAssembly &nbsp;·&nbsp; Windows / Linux / macOS &nbsp;·&nbsp; <a href="LICENSE">MIT License</a>
</p>

<p align="center">
  <a href="#快速开始">快速开始</a> ·
  <a href="#linear-desktop">Desktop</a> ·
  <a href="#组件总览">组件总览</a> ·
  <a href="#示例">示例</a> ·
  <a href="docs/components.md">开发文档</a>
</p>

Linear 是一个基于 Go WebAssembly 的命令式 Web UI 组件库，底层使用 [23jdd/dom](https://github.com/23jdd/dom)，采用独立的简洁视觉主题。它以 WPF、Swing、Slint 的桌面 GUI 编程体验为目标：创建控件、设置属性、注册事件，然后直接更新控件。

**应用开发只需要 Go。** 不需要编写 HTML、CSS 或 JavaScript，不依赖 npm、响应式状态系统或虚拟 DOM。

同一套 Linear UI 可以直接运行在浏览器，也可以通过 **Linear Desktop** 运行于 Windows、Linux 和 macOS 桌面窗口中，使用 Native Go 服务访问本地文件和系统能力。

![Linear UI Component Showcase](docs/showcase.jpg)

## 核心特性

- **命令式更新** — 使用 `SetText`、`SetValue`、`SetChecked` 等方法直接修改控件，而不是重新构建整棵 UI 树。
- **类型安全** — 通过链式 API 设置布局、外观、控件属性和事件。
- **自定义控件** — 使用 `Box`、Canvas、ClipPath、实际尺寸测量和指针事件组合自己的控件。
- **丰富组件** — 表单、数据表格、图表、虚拟列表、菜单、弹窗和应用路由。
- **视觉系统** — 支持亮色、暗色、系统主题、自定义图标、渐变、阴影和动画。
- **桌面运行时** — Go WASM UI + Native Go，提供类型安全的 HTTP MessagePack RPC、资源系统、原生窗口控制、热重载与应用发布。

内置 **10 套主题**（Light、Dark、Graphite、Midnight、Ocean、Forest、Plum、Sand、Rose、HighContrast）及 System 模式。调用 `ui.SetTheme(ui.Ocean)` 切换，使用 `ui.ThemeSelect()` 提供下拉选择器。支持自定义调色板，详见 [主题文档](docs/application.md)。

## 快速开始

需要 Go 1.27 或以上版本，以及支持 WebAssembly 的浏览器。

### 运行仓库示例

```bash
git clone https://github.com/23jdd/Linear.git
cd Linear
go run ./cmd/linear serve ./examples/showcase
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
go run github.com/23jdd/Linear/cmd/linear serve .
```

普通 Go 变量不会自动更新 UI；需要更新哪个控件，就直接调用其方法。

## Linear Desktop

**使用同一套 Linear UI 开发桌面应用。** Linear Desktop 将 Go WASM 前端作为资源嵌入 Native Go 程序，由本地 HTTP Server 提供页面、RPC 和资源访问，不使用 WebView JavaScript Binding，也不需要额外的前端技术栈。

![Linear Desktop build and runtime flow](docs/desktop-flow.svg)

### 核心能力

| 模块 | 说明 |
| --- | --- |
| Native Service | 直接注册 Go 服务，使用 HTTP + MessagePack 通信，自动管理端口、会话鉴权与生命周期 |
| Code Generation | 从 Go Service 生成类型安全的 WASM Client、Model、Service ID 和 Method ID，无需另写 IDL |
| Resource System | 将本地文件、内存数据、嵌入资源和流转换为 HTTP URL，支持 MIME、Range、上传与下载 |
| Window System | 多窗口、进程生命周期、WebView2 原生窗口控制；Chrome/CEF 外部窗口后端 |
| Development | 文件监听、WASM 热重载、Native 重新编译与重启、编译成功后替换运行程序 |
| Build & Package | WASM 压缩、资源嵌入、Windows GUI EXE、Linux 便携发布和 macOS .app |

### Native Go 与 Linear WASM

Native 端提供普通 Go 服务：

```go
// services/user.go
package services

type User struct {
    ID   int
    Name string
}

type UserService struct{}

func (*UserService) GetUser(id int) (User, error) {
    return User{ID: id, Name: "Tom"}, nil
}
```

Native 应用启动时注册服务，并嵌入 Linear UI 构建资源：

```go
package main

import (
    "embed"
    "log"

    "example.com/myapp/services"
    "github.com/23jdd/Linear/desktop"
)

//go:embed assets/*
var assets embed.FS

func main() {
    app := desktop.New(&desktop.Options{
        Title:     "My Application",
        Width:     1000,
        Height:    700,
        Frameless: true,
        Assets:    assets,
    })

    if err := app.RegisterService(&services.UserService{}); err != nil {
        log.Fatal(err)
    }
    if err := app.Run(); err != nil {
        log.Fatal(err)
    }
}
```

配置 `linear.json` 中的服务并运行 `linear generate` 后，WASM 端像调用普通 Go 方法一样调用服务：

```go
package main

import (
    "example.com/myapp/frontend/bindings"
    ui "github.com/23jdd/Linear"
)

func main() {
    label := ui.Text("Ready")
    button := ui.Button("Get user").OnClick(func() {
        go func() {
            user, err := bindings.UserService.GetUser(1)
            if err != nil {
                label.SetText(err.Error())
                return
            }
            label.SetText(user.Name)
        }()
    })
    ui.Run(ui.Column(label, button).Gap(12).Padding(24))
}
```

本地资源通过 `app.Resources()` 暴露为同源 URL，可以直接交给 Image、Video、Audio 等现有组件；不需要把大文件编码到 RPC 消息中。

### Window Backend

| 后端 | 选择方式 | 运行时 |
| --- | --- | --- |
| WebView2 | `desktop.WebView2()` | Windows 默认，原生嵌入，依赖 WebView2 Runtime |
| Chrome App Mode | `desktop.ChromeAppMode()` | Windows / Linux / macOS；Linux、macOS 默认；独立 Chromium 窗口，使用隔离 profile |
| CEF Host | `desktop.CEF()` | Windows / Linux / macOS；外部 CEF 宿主，需要单独部署对应 Runtime |

通过 `desktop.Options.Backend` 或独立窗口的 `WindowOptions.Backend` 选择后端。WASM 可使用 `desktop.CurrentWindow()` 从 goroutine 调用窗口控制 API（如 `Minimize`、`Maximize`、`Restore`、`StartDrag`）。

WebView2 的窗口宽高和尺寸限制使用 DPI 无关的逻辑像素，自动适配 Windows 显示缩放及不同 DPI 的显示器。

Windows 提供原生窗口控制；Linux/macOS 的 Chrome/CEF 进程后端支持独立窗口、生命周期和 HTTP Reload。Chrome 支持启动尺寸；CEF 使用宿主默认尺寸。Linux/macOS 暂不支持运行时窗口位置、大小、显示/隐藏、拖动等原生控制，相关 RPC 返回不支持错误。真实窗口需在安装对应 Runtime 的图形会话中验证。

### Desktop CLI

使用 Starter 模板创建一个全新的纯 Go 桌面应用：

```bash
linear init hello-linear
cd hello-linear
go get github.com/23jdd/Linear
linear generate
go mod tidy
linear dev
```

默认 Starter 演示输入姓名、调用真实 Native Go Service、显示运行平台和 RPC 往返耗时，以及主题切换。无需 React 或 npm；可直接运行仓库中的 [Desktop Starter 示例](desktop/examples/starter)。

| 命令 | 功能 |
| --- | --- |
| `linear init` | 初始化桌面项目 |
| `linear generate` | 生成 WASM Client |
| `linear dev` | 文件监听、自动构建、热重载 |
| `linear build` | 编译 WASM 和 Native Go，生成可执行文件 |
| `linear package` | Windows：EXE/ZIP/Portable/MSI；Linux：ZIP/TAR.GZ/Portable；macOS：.app/ZIP |
| `linear run` | 运行已构建的原生程序 |
| `linear clean` | 清理开发构建产物（保留发布包） |
| `linear doctor` | 检查 Go、窗口 Runtime 和可选打包工具 |
| `linear serve` | 构建并运行独立 Go WASM Web 应用 |

运行仓库中的 [Native Desktop 示例](desktop/examples/native)：

```bash
go run ./cmd/linear dev -dir ./desktop/examples/native
go run ./cmd/linear build -dir ./desktop/examples/native
go run ./cmd/linear package -dir ./desktop/examples/native -format zip -no-build
```

构建产物位于 `dist/`，发布包位于 `dist/packages/`。Package 默认执行 Release 构建，也可使用 `-no-build` 复用已有程序。

```bash
linear package -format exe
linear package -format portable -backend chrome
linear package -format zip -backend cef -cef-dir C:/CEF/runtime
linear package -format msi
```

EXE、ZIP、Portable 已验证；MSI 需要 WiX Toolset v4 或更新版本，本机尚未验证实际安装包生成。CEF 包携带已组装的运行时目录；WebView2 和 Chrome 不自动下载安装 Runtime。

Linux/macOS 在目标平台执行打包，默认选择 Chrome：

```bash
# Linux
linear package -format tar.gz
linear package -format portable -backend chrome
linear package -format zip -backend cef -cef-dir /path/to/cef-runtime

# macOS
linear package -format app
linear package -format zip -backend cef -cef-dir /path/to/cefclient.app
```

Linux 归档保留执行权限；macOS ZIP 包含完整 `.app`，可选 `.icns` 图标。ZIP/TAR.GZ 生成 SHA256 校验文件；不包含 macOS 公证或代码签名，也暂不提供 DEB/DMG 安装器。

更多配置、窗口 API、RPC、资源生命周期和发布说明，见 [Linear Desktop 开发文档](docs/desktop-runtime.md)。

项目配置文件的全部字段、默认值与约束，见 [linear.json 配置参考](docs/linear-json.md)。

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
| [Desktop controls](examples/desktop/main.go) | Web UI 中的菜单栏、属性编辑器、日历、剪贴板及命令 |
| [Native Desktop](desktop/examples/native) | 原生窗口、自定义标题栏、Go Service、WASM RPC 和本地资源 |
| [Desktop Starter](desktop/examples/starter) | `linear init` 默认示例：问候、Native 运行时信息、RPC 耗时与主题 |
| [Media players](examples/media/main.go) | 视频和音频播放、自定义控制栏、本地文件 |
| [Advanced features](examples/features/main.go) | 虚拟列表、Canvas、事件、动画、路由和主题 |

```bash
go run ./cmd/linear serve ./examples/customslider
go run ./cmd/linear serve ./examples/editor
go run ./cmd/linear serve ./examples/fetch
go run ./cmd/linear serve ./examples/desktop
go run ./cmd/linear serve ./examples/media
go run ./cmd/linear serve ./examples/features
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
| [Linear Desktop](docs/desktop-runtime.md) | Native Host、窗口后端、代码生成、HTTP RPC、资源系统、开发与发布 |
| [linear.json 配置参考](docs/linear-json.md) | 项目配置、Service 映射、资源目录、打包字段与默认值 |
| [数据与导航](docs/data.md) | 表格、列表、树、标签页、虚拟列表 |
| [交互组件](docs/interaction.md) | 弹窗、菜单、Toast、命令面板 |
| [音频和视频](docs/media.md) | Video、Audio、播放控制、本地文件、屏幕流预览 |
| [图形与媒体](docs/graphics.md) | Image、Canvas、Chart、ClipPath |
| [滚动条](docs/scrollbar.md) | 滚动条主题与样式 |
| [完整 API 参考](docs/api.md) | 由源码生成的公开签名 |

## Web 编译与部署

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

GitHub CI 检查代码格式、原生测试、WASM 编译、浏览器测试、示例构建、API 文档，以及 Windows、Linux、macOS Desktop 构建与发布打包，详见 [CI 配置](.github/workflows/ci.yml)。


## Dock 工作区

支持五区停靠、标签合并、边缘尺寸调整和布局恢复，以及原生打印、屏幕捕获、窗口尺寸监听和 Vh/Vw 单位。

```bash
go run ./cmd/linear serve ./examples/workspace
```

详见 [DockLayout 与浏览器工作区](docs/workspace.md)。

## 许可证

Linear 使用 [MIT License](LICENSE) 开源协议。
