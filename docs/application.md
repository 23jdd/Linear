# 应用、主题和 Router

## 启动应用

```go
package main

import ui "github.com/23jdd/Linear"

func main() {
    ui.SetTitle("My App")
    ui.SetTheme(ui.Dark)
    ui.Run(ui.Column(
        ui.Heading("My App"),
        ui.Text("Hello World"),
    ).Padding(24).Gap(12))
}
```

| 函数 | 说明 |
|---|---|
| `Run(root Component)` | 挂载根组件并保持 Go WASM 程序运行 |
| `Mount(root Component)` | 挂载/替换根组件，不阻塞 |
| `SetTitle(title string)` | 修改浏览器标签页标题 |
| `CurrentTitle() string` | 读取当前标题 |

程序入口调用 Run 即可。动态更新使用具体组件的 setter，而不是每次变化后重新调用 Mount。

## 应用图标

```go
ui.SetTitle("Project Manager")
ui.SetIcon("https://example.com/icon.png")
fmt.Println(ui.CurrentTitle(), ui.CurrentIcon())
```

也可以把图标嵌入 Go WASM 程序，无需额外部署图片文件。以下是完整示例，需在源码同目录放置 icon.png：

```go
package main

import (
    _ "embed"
    ui "github.com/23jdd/Linear"
)

//go:embed icon.png
var iconBytes []byte

func main() {
    ui.SetTitle("My App")
    ui.SetIconBytes(ui.ImagePNG, iconBytes)
    ui.Run(ui.Text("Hello"))
}
```

| 函数 | 说明 |
|---|---|
| `SetIcon(source string)` | 设置 favicon URL 或 data URL，空字符串移除 favicon 声明 |
| `SetIconBytes(format ImageFormat, data []byte)` | 从 Go 字节嵌入 favicon |
| `CurrentIcon() string` | 当前声明的 favicon 地址，没有时返回空字符串 |

推荐 PNG、SVG 或 ICO。SetIcon("") 不会删除 Apple touch icon，也不能控制浏览器自己的默认图标。标题和图标在 WASM 启动后设置。

## 打开网页和下载文件

```go
ui.Row(
    ui.Button("下载报告").OnClick(func() {
        ui.DownLoad("/api/report.pdf")
    }),
    ui.Button("打开文档").OnClick(func() {
        ui.Open("https://go.dev/doc/")
    }),
)
```

| 函数 | 说明 |
|---|---|
| `DownLoad(href string)` | 请求浏览器原生下载，支持同源相对路径、HTTP(S) 和 blob URL，不将整个文件加载到 WASM 内存 |
| `Open(href string)` | 在新标签页或窗口打开 URL；支持相对路径、HTTP(S)、mailto、tel 和 blob URL |

直接在 `OnClick` 等用户事件中调用，避免被浏览器的弹窗或下载策略拦截。无效或不支持的 URL 会触发 panic，与 Link 的行为一致。
同源文件使用原生下载属性；跨域时服务器应返回 `Content-Disposition: attachment`，否则目标可能在新标签页打开。这两个函数不返回文件内容或下载成功状态。
应用内部无刷新导航仍应使用 `Navigate` 或 `RouteLink`。

## 主题模式

```go
ui.SetTheme(ui.System) // 跟随操作系统
ui.SetTheme(ui.Light)
ui.SetTheme(ui.Dark)
ui.SetTheme(ui.Ocean)

mode := ui.CurrentTheme()
fmt.Println(mode)
ui.ToggleTheme()
toggle := ui.ThemeToggle()
selector := ui.ThemeSelect()
```

Linear 内置 10 套调色板，另有 System 自动跟随系统的模式。

| 主题 | 风格 | 背景色 | 主强调色 |
|---|---|---|---|
| `ui.Light` | 浅色 | `#f7f8fb` | `#535ab8` |
| `ui.Dark` | 深色 | `#171a22` | `#9298f5` |
| `ui.Graphite` | 中性石墨灰 | `#181818` | `#b8c0cd` |
| `ui.Midnight` | 午夜蓝 | `#0e1220` | `#91a8ff` |
| `ui.Ocean` | 深海青 | `#0e1c24` | `#5fd3eb` |
| `ui.Forest` | 森林绿 | `#111e17` | `#81d8a0` |
| `ui.Plum` | 深梅紫 | `#201725` | `#d3a3fa` |
| `ui.Sand` | 暖沙米白 | `#f6f1e9` | `#93552b` |
| `ui.Rose` | 浅玫瑰粉 | `#fcf2f4` | `#ad4261` |
| `ui.HighContrast` | 黑底高对比度 | `#000000` | `#ffe66d` |
| `ui.System` | 跟随操作系统 | 自动 | 自动 |

`ThemeSelect()` 是可直接挂载的主题下拉选择器，包含所有模式；选择后立即切换应用主题，调用 `SetTheme` 也会同步已经挂载的主题选择器。可以通过 `AvailableThemes()` 获取完整的 `[]Theme`，并用 `theme.Name()` 获取显示名称。

```go
ui.Run(ui.Column(
    ui.ThemeSelect(),
    ui.Button("Primary"),
    ui.Input("Name"),
).Gap(12).Padding(20))
```

`ToggleTheme()` 保留明暗快速切换的行为：深色预设切至 Light，浅色预设切至 Dark；System 根据系统当前模式切换。使用未知主题值时 `SetTheme` 回退到 System。自定义调色板覆盖不因切换预设而丢失。

SetTheme 立即修改应用全局主题，已经挂载的使用主题色的组件也会随之变化。手动指定了颜色的控件仍使用指定值。

## 自定义主题 ThemePalette

```go
ui.SetTheme(ui.Dark)
ui.SetThemePalette(ui.ThemePalette{
    Background: ui.RGB(0x101117),
    Surface: ui.RGB(0x181A23),
    Text: ui.RGB(0xF3F4F6),
    Muted: ui.RGB(0xA1A1AA),
    Accent: ui.RGB(0x7C6AF7),
    Primary: ui.RGB(0x7C6AF7),
    PrimaryText: ui.RGB(0xFFFFFF),
    Border: ui.RGB(0x333440),
    FontFamilies: []string{"Microsoft YaHei", "sans-serif"},
    Radius: 8,
})
```

| 主题字段 | 用途 |
|---|---|
| Background | 应用背景 |
| Surface、SurfaceRaised、Subtle | 面板、浮层、弱背景 |
| Border、BorderStrong | 普通 / 强边框 |
| Text、Muted | 主要 / 次要文字 |
| Accent、AccentHover、AccentSoft、AccentInk | 强调色、悬停、浅背景、强调文本 |
| Primary、PrimaryHover、PrimaryText | 主按钮色、悬停色、文字色 |
| Success、SuccessSoft | 成功状态及弱背景 |
| Warning、WarningSoft | 警告状态及弱背景 |
| Error、ErrorSoft | 错误状态及弱背景 |
| Info、InfoSoft | 信息状态及弱背景 |
| Focus | 焦点指示色 |
| ScrollbarThumb、ScrollbarTrack、ScrollbarHover | 滚动条颜色 |
| FontFamilies | 字体优先级列表 |
| Radius、RadiusSet | 默认圆角(px)，需要显式设为 0 时 RadiusSet=true |

SetThemePalette 替换整套覆盖配置；未填写的字段使用内置主题默认值，而非保留上次的覆盖。使用 RGB / RGBA 指定颜色，RGBA(0) 表示明确设置透明色。
如果未设置 Primary，Accent 也会覆盖对应主按钮色；AccentHover 同理。

```go
ui.SetThemePalette(ui.ThemePalette{
    RadiusSet: true,
    Radius: 0,
})
ui.ResetThemePalette()
```

ThemePalette 是全局配置，与内置主题模式独立。切换模式不会清除覆盖。ResetThemePalette 恢复内置调色板。若希望不同模式采用不同自定义颜色，由应用切换时显式更新调色板。
控件级外观通过 [Widget 属性](widget.md) 修改；当前没有子树独立主题。图表系列配色由图表数据配置控制。

## LocalStorage

使用浏览器当前 Origin 的持久化字符串存储，不需要直接操作 DOM 或 JavaScript。

```go
if err := ui.LocalStorage.Set("theme", "dark"); err != nil {
    ui.Toast(err.Error())
}

if value, ok := ui.LocalStorage.Get("theme"); ok {
    ui.SetTheme(ui.Theme(value))
}

keys := ui.LocalStorage.Keys()
fmt.Println(keys)

_ = ui.LocalStorage.Remove("theme")
// 注意：清除当前 Origin 的全部 LocalStorage 数据。
_ = ui.LocalStorage.Clear()
```

| 方法 | 返回值 |
|---|---|
| `Set(key, value string)` | `error` |
| `Get(key string)` | `(string, bool)`，空字符串可以是有效值 |
| `Remove(key string)` | `error` |
| `Clear()` | `error` |
| `Keys()` | `[]string`（字典序） |

数据按协议、域名和端口隔离，通常刷新或重新打开页面后仍保留。访问受限或超出配额时写操作返回错误；`Get` 返回 `("", false)`，`Keys` 返回 `nil`。不要在 LocalStorage 中存放密码、密钥等敏感数据。

## Router

基于 URL 路径及浏览器历史记录的单出口路由。页面以普通 Go 函数创建。

```go
func main() {
    router := ui.Router(
        ui.Route{Path: "/", View: func(ctx ui.RouteContext) ui.Component {
            return ui.Heading("首页")
        }},
        ui.Route{Path: "/projects/:id", View: func(ctx ui.RouteContext) ui.Component {
            return ui.Column(
                ui.Heading("项目 " + ctx.Params["id"]),
                ui.Text("Tab: " + ctx.Query.Get("tab")),
            )
        }},
        ui.Route{Path: "/*rest", View: func(ctx ui.RouteContext) ui.Component {
            return ui.Text("页面不存在")
        }},
    )

    ui.Run(ui.Column(
        ui.Row(
            ui.Button("首页").OnClick(func() { _ = ui.Navigate("/") }),
            ui.Button("项目").OnClick(func() {
                _ = ui.Navigate("/projects/42?tab=overview")
            }),
            ui.Button("返回").OnClick(ui.Back),
        ).Gap(8),
        router,
    ).Gap(16).Padding(24))
}
```

| 类型 | 字段 |
|---|---|
| Route | Path string；View func(RouteContext) Component |
| RouteContext | 内嵌 Location；Params map[string]string |
| Location | Href、Path、Search、Hash (string)；Query (url.Values) |

路由按声明顺序匹配，支持固定路径、:参数以及末尾 *通配参数。兜底匹配应放在最后。没有匹配时使用默认 404 页面。新页面通过 View 创建，当路由切换时替换旧页面组件，因此需要跨页面保留的数据应存放在外部 Go 状态中。

| 函数 / 方法 | 说明 |
|---|---|
| `Router(routes ...Route)` | 创建路由出口 |
| `router.SetRoutes(...Route)` | 替换路由表 |
| `Navigate(path string) error` | 导航并添加历史记录 |
| `ReplaceLocation(path string) error` | 导航并替换当前历史记录 |
| `Back()` / `Forward()` | 浏览器历史前进、后退 |
| `CurrentLocation() Location` | 全局当前位置 |
| `router.Navigate(path string) error` | 同全局 Navigate |
| `router.Replace(path string) error` | 同全局 ReplaceLocation |
| `router.Location() Location` | 读取当前位置 |
| `router.Close()` | 解除路由监听 |

正式应用应处理导航函数返回的错误。Router 随组件管理监听器。目前不提供嵌套路由、多出口、异步守卫或页面缓存。

## 开发运行与部署

在 Linear 项目目录运行：

```powershell
go run ./cmd/linear serve ./examples/showcase
go run ./cmd/linear serve -addr 127.0.0.1:8081 ./examples/features
```

开发命令内部执行 Go WASM 构建，提供启动页、app.wasm 和 Go runtime loader。应用源码只需要 Go。命令会为直接访问的路由 URL 返回启动页。

单独构建：

```powershell
$env:GOOS = "js"
$env:GOARCH = "wasm"
$env:CGO_ENABLED = "0"
go build -trimpath -o app.wasm ./examples/showcase
Remove-Item Env:GOOS, Env:GOARCH, Env:CGO_ENABLED
```

生产服务需要提供与构建 Go 版本匹配的 wasm_exec.js 和启动页；WASM 响应 MIME 类型应为 application/wasm，并为使用 Router 的应用配置 URL 回退到启动页。开发命令的默认处理并非通用静态文件服务，图片等资源可以使用 Go embed，或由独立服务提供可访问的 URL。
