# Linear UI

基于 Go WebAssembly 的桌面式 Web UI 组件库，采用独立的 Linear-inspired 视觉主题，底层使用 [23jdd/dom](https://github.com/23jdd/dom)。

**应用只需要 Go。** 无 templ、HTML 模板、JavaScript、CSS 编写、npm、响应式状态或虚拟 DOM。组件拥有原生浏览器控件，实现显式更新。

## 使用

```powershell
go run ./cmd/linear ./examples/counter
```

打开 http://127.0.0.1:8080。完整组件展示：

```powershell
go run ./cmd/linear ./examples/showcase
```

## Hello Linear

应用标题和浏览器标签页图标可以直接用 Go 设置：

```go
ui.SetTitle("My App")
ui.SetIcon("https://example.com/favicon.png")
```

```go
package main

import (
    "strconv"
    ui "github.com/23jdd/Linear"
)

func main() {
    count := 0
    label := ui.Label("0").FontSize(32).Bold()
    button := ui.Button("增加").OnClick(func() {
        count++
        label.SetText(strconv.Itoa(count))
    })

    ui.Run(ui.Stack(label, button).Gap(12).Padding(24))
}
```

普通 Go 变量不自动更新 UI。通过组件的 SetText、SetValue、SetChecked、SetVisible 等方法修改具体控件，不重新渲染整棵组件树。

## 布局

```go
ui.Row(ui.Text("Left"), ui.Spacer(), ui.Button("Right")).
    Align(ui.AlignCenter).
    Gap(12).
    Padding(16).
    FillWidth()
```

链式方法保留具体控件类型，例如 `ui.Button("OK").WidthPx(120).OnClick(fn).Variant(ui.Primary)`。

## 组件

- 布局：Box、Flex、Row、Stack、Column、Grid、Container、Scroll、Spacer、Card、Header、Sidebar
- 基础：Text、Label、Heading、RichText、Span、LineBreak、InlineImage、Link、RouteLink、Button、IconButton、Icon、Badge、Avatar、Separator、Skeleton、Kbd、Tooltip、ThemeToggle、Progress、Alert、EmptyState、Image、Canvas
- 输入：Input、Textbox、Textarea、DatePicker、NumberInput、Select、Combobox、Checkbox、Radio、RadioGroup、Switch、Slider、FileUpload、Form
- 数据：Table、DataGrid、List、Tree、Accordion、Tabs、Breadcrumb、Pagination、VirtualList
- 交互：Dropdown、Popover、Dialog、Drawer、Toast、ToastRegion、ContextMenu、CommandPalette、Resizable
- 图表：ChartLine、ChartArea、ChartBar、ChartScatter、ChartPie、ChartDonut
- 应用：Router、主题配置、键鼠/Pointer 事件、Transition、Animation、文字样式

## 组件文档

- [完整组件手册与快速开始](docs/components.md)
- [应用、标题与图标、主题、Router](docs/application.md)
- [通用 Widget 属性与事件](docs/widget.md)
- [渐变、阴影、状态样式和实际尺寸](docs/appearance.md)
- [布局和自定义控件](docs/layout.md)
- [基础控件与文字样式](docs/basic.md)
- [表单控件](docs/forms.md)
- [数据与导航](docs/data.md)
- [交互组件](docs/interaction.md)
- [图片、Canvas、Chart、ClipPath](docs/graphics.md)
- [滚动条样式](docs/scrollbar.md)
- [完整公开 API 签名](docs/api.md)

通过源码生成和检查 API 参考：

```powershell
go run ./cmd/docgen
go run ./cmd/docgen -check
```

完整高级功能示例：

```powershell
go run ./cmd/linear ./examples/features
```

示例包括 10 万行虚拟列表、可绘制 Canvas、图片、字体样式、输入事件、动画、路由和自定义主题。

### 自定义控件

```go
ui.Box(
    ui.Text("Custom").At(12, 12),
    ui.Box().WidthPx(80).HeightPx(80).
        Background(ui.RGB(0x6366F1)).Radius(40).At(90, -12),
).WidthPx(150).HeightPx(70).
    Border(1, ui.RGB(0x80849B)).Radius(10).Clip(true)
```

`Box` 是无预设外观的矩形容器；可以嵌入普通 Go struct 实现可复用控件。
`At(x,y)` 使用像素坐标相对最近的定位祖先（Box 本身即为定位容器），
`InFlow()` 恢复正常布局。裁剪默认关闭，`Clip(true)` 隐藏越界内容。
任意控件还可以通过 `ClipPath(CircleClip(...))`、`EllipseClip`、
`PolygonClip` 和 `InsetClip` 设置几何裁剪形状，使用 `ClearClipPath()` 清除。

运行自定义控件示例：

```powershell
go run ./cmd/linear ./examples/custom
```

## 编译与部署

控件实现以 Go 的 `js/wasm` 为目标；应用不需要直接编写引导文档或 Go runtime JavaScript。开发命令会自动编译应用并提供内部启动页面、WASM 和标准 Go loader。

在 GoLand 中将应用的目标环境设为 GOOS=js / GOARCH=wasm。Windows 本地构建示例：

```powershell
$env:GOOS = "js"
$env:GOARCH = "wasm"
$env:CGO_ENABLED = "0"
go build -o app.wasm ./examples/counter
```

运行开发命令时请使用宿主机环境，不要给命令本身设置 js/wasm。

库内置主题 CSS（业务无需编写），不依赖前端框架或图表 JS 库。


## CI

[GitHub Actions CI](.github/workflows/ci.yml) 会在 push、pull request 或手动触发时执行两个并行任务：

- Native：gofmt、依赖校验、go vet、原生测试、API 文档一致性检查。
- WASM：js/wasm 静态检查、WASM 测试编译、在 Chrome/Chromium 中实际执行测试、编译所有示例并保存 WASM 构建产物（7 天）。

Go 版本从 go.mod 读取。CI 使用 GitHub 托管 Ubuntu runner，检测其预装的 Chrome/Chromium；浏览器测试不需要 npm 依赖。

本地运行相同的浏览器测试（PowerShell，需 Node.js 和 Chrome/Chromium）：

```powershell
$env:GOOS = "js"
$env:GOARCH = "wasm"
$env:CGO_ENABLED = "0"
go test -c -o "$env:TEMP/linear.test.wasm" .
Remove-Item Env:GOOS, Env:GOARCH, Env:CGO_ENABLED

# 如果未能自动定位浏览器，可设置 $env:BROWSER 为浏览器可执行文件路径。
node .github/scripts/test-wasm.mjs "$env:TEMP/linear.test.wasm"
```

测试程序的非零退出状态、浏览器提前退出和超时都会使 CI 失败。CI 不会自动发布或上传到 Git tag/release；WASM 示例仅保存为对应运行的 artifacts。
