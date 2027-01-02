# Linear 组件手册

Linear 是基于 Go WASM 的命令式 Web GUI 工具包。应用只导入 `ui "github.com/23jdd/Linear"`，使用具体控件实例及 Go 回调。

## 快速开始

```go
package main

import (
    "strconv"
    ui "github.com/23jdd/Linear"
)

func main() {
    count := 0
    label := ui.Label("0").FontSize(32)
    button := ui.Button("增加").OnClick(func() {
        count++
        label.SetText(strconv.Itoa(count))
    })
    ui.Run(ui.Column(label, button).Gap(12).Padding(24))
}
```

在项目根目录运行 `go run ./cmd/linear serve ./examples/counter`。
打开 http://127.0.0.1:8080。编译目标为 GOOS=js、GOARCH=wasm；
启动命令本身则使用宿主平台运行。

## 文档目录

| 手册 | 内容 |
|---|---|
| [DockLayout 与工作区](workspace.md) | DockLayout、Print、ScreenCapture、WindowSize、Vh/Vw |
| [应用与主题](application.md) | Run、Mount、标题、图标、主题、Router、启动与部署 |
| [通用 Widget API](widget.md) | 生命周期、尺寸、颜色、事件、定位、动画 |
| [外观与实际尺寸](appearance.md) | LinearGradient、RadialGradient、Shadow、HoverStyle、PressedStyle、Bounds、ActualSize、OnSizeChanged |
| [布局和自定义控件](layout.md) | Box、Flex、Row、Column、Stack、Grid、Container、Scroll、Spacer、Card、Header、Sidebar |
| [基础控件和文字样式](basic.md) | Text、Label、Heading、RichText、Span、LineBreak、InlineImage、Link、RouteLink、Button、IconButton、Icon、Badge、Avatar、Separator、Skeleton、Kbd、Tooltip、ThemeToggle、ThemeSelect、Progress、Alert、EmptyState |
| [表单控件](forms.md) | Input、Textbox、Textarea、DatePicker、NumberInput、Select、Combobox、Checkbox、Radio、RadioGroup、Switch、Slider、FileUpload、OpenFileDialog、OpenDirectoryDialog、Form |
| [底层文本输入](edit.md) | Box.Edit、EditContext、IME、自定义文本编辑器 |
| [HTTP Fetch](fetch.md) | Go WASM HTTP 客户端、JSON、表单与异步请求 |
| [桌面控件与应用能力](desktop.md) | Clipboard、Notification、Shortcut、Command、MenuBar、ToolBar、StatusBar、ColorPicker、PropertyGrid、Timeline、Calendar、Carousel、SplitButton、NumberSlider |
| [数据和导航](data.md) | Table、DataGrid、List、Tree、Accordion、Tabs、Breadcrumb、Pagination、VirtualList |
| [高级交互](interaction.md) | Dropdown、Popover、Dialog、Drawer、Toast、ToastRegion、ContextMenu、CommandPalette、Resizable |
| [音频和视频](media.md) | Video、Audio、播放控制和媒体事件 |
| [图形与媒体](graphics.md) | Image、Canvas、Chart、ClipPath |
| [滚动条](scrollbar.md) | 六种滚动条样式、宽度、颜色及全局配置 |
| [API 签名参考](api.md) | 从源码生成的导出类型、枚举、函数和方法签名 |

## 设计约定

- 构造函数返回具体 Widget 指针，链式样式属性返回同一实例。
- `Component` 是可以作为子组件的封闭接口，不要求应用操作 DOM；通过嵌入 BoxWidget 可扩展业务控件。
- 普通变量不自动更新界面；使用 SetText、SetValue、SetChecked 等显式方法。
- 用户触发的事件和程序调用 setter 是不同操作。一般 setter 不主动派发用户事件。
- 控件实例同一时刻只能有一个父容器；Detach 后可重新挂载，Remove/Dispose 会释放底层监听器。
- 各控件都继承 [通用 Widget API](widget.md)，除非文档说明它覆盖了特定方法。
- 所有示例均以当前源码的 API 为准。片段默认已导入 ui；strconv、fmt、time 等标准库按代码需要导入。

## 示例程序

| 路径 | 内容 |
|---|---|
| [examples/counter](../examples/counter/main.go) | 计数器和直接更新 |
| [examples/showcase](../examples/showcase/main.go) | 基础、表单、交互、数据、图表、RichText、路由链接及外观演示 |
| [examples/custom](../examples/custom/main.go) | 自定义 Widget、Box、Clip、ClipPath |
| [examples/media](../examples/media/main.go) | 本地音视频播放和自定义播放栏 |
| [examples/features](../examples/features/main.go) | 文字样式、Image、Canvas、键鼠、动画、VirtualList、路由、主题和滚动条 |

```powershell
go run ./cmd/linear serve ./examples/showcase
go run ./cmd/linear serve ./examples/custom
go run ./cmd/linear serve ./examples/features
```

## 当前限制

组件以现代浏览器原生能力为基础，部分原生输入控件和滚动条在不同浏览器上的外观存在差异。
VirtualList 仅支持固定行高；Router 仅支持单出口；主题是应用级全局覆盖；Grid 是简单等宽网格。
目前各模块通过 WASM 编译，浏览器运行测试仍需要在实际环境验证，不能将编译成功视为全交互测试通过。
