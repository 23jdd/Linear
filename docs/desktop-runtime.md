# Linear Desktop

Linear Desktop 是可选的 Native Host：**仅承载 Linear UI 的 Go WASM Assets**，不要求用户编写 HTML、CSS 或 JavaScript。已有纯 Web 应用及 `linear serve ./examples/showcase` 开发方式不变。

## 运行示例

`linear init myapp` 生成的 Starter 应用展示完整的 Go WASM → Native Go 调用：输入姓名，点击 Say hello 或按 Enter，查看 Native Go 返回的问候、平台、Go 版本及 RPC 往返时间。主题选择器可切换内置主题。Starter 不依赖 HTML、CSS、JavaScript 或 npm。

在仓库根目录可直接体验同一个 [Starter 示例](../desktop/examples/starter)：

```powershell
go run ./cmd/linear dev -dir ./desktop/examples/starter
```

原有 Native 示例继续展示资源发布和窗口操作：

在仓库根目录执行：

```powershell
go run ./cmd/linear doctor
go run ./cmd/linear generate -dir ./desktop/examples/native
go run ./cmd/linear dev -dir ./desktop/examples/native
go run ./cmd/linear build -dir ./desktop/examples/native
go run ./cmd/linear run -dir ./desktop/examples/native
```

Windows 默认使用 WebView2，Linux/macOS 默认使用 Chrome App Mode，三个平台都可选择外部 CEF Host。所有后端均通过 HTTP 通信，不需要 WebView JavaScript Binding。具体配置见下方 Window System。

## 项目结构

所有 `linear.json` 字段、默认值、路径约束及 CLI 覆盖规则见 [linear.json 配置参考](linear-json.md)。

```text
myapp/
  linear.json
  main.go
  services/
  frontend/
    main.go
    bindings/bindings_gen.go
  assets/
    keep.txt
    app.wasm.gz
    wasm_exec.js
  dist/myapp.exe
```

```go
//go:embed assets/*
var assets embed.FS

func main() {
    app := desktop.New(&desktop.Options{
        Title: "My App", Width: 1000, Height: 700,
        Assets: assets,
    })
    if err := app.RegisterService(&services.UserService{}); err != nil {
        log.Fatal(err)
    }
    if err := app.Run(); err != nil {
        log.Fatal(err)
    }
}
```

`linear build` 编译 WASM、生成 gzip 压缩资产、复制对应 Go runtime loader、再编译 Native（Windows Release 采用 GUI Subsystem）。开发模式用独立目录 `.linear/devassets`，保留已有运行程序直到编译成功。`wasmOpt: true` 可启用 PATH 中的 `wasm-opt -Oz`（可选）。

## HTTP RPC 与 Client 生成

Native 服务代码作为 IDL，显式列出需要生成的服务：

```json
{
  "name": "myapp",
  "native": ".",
  "frontend": "./frontend",
  "assets": "assets",
  "bindings": "frontend/bindings/bindings_gen.go",
  "services": [{"package":"./services", "type":"UserService"}]
}
```

```go
type User struct {
    ID int64
    Name string
}

type UserService struct{}

func (*UserService) GetUser(id int64) (User, error) {
    return User{ID: id, Name: "Tom"}, nil
}
```

运行 `linear generate` 后，WASM 中直接调用：

```go
ui.Button("Load").OnClick(func() {
    go func() {
        user, err := bindings.UserService.GetUser(1)
        if err != nil {
            status.SetText(err.Error())
            return
        }
        status.SetText(user.Name)
    }()
})
```

网络请求需要从 goroutine 发起，避免阻塞浏览器事件循环。服务方法可以有任意数量的可序列化参数、可选首参数 `context.Context`，结果支持 `T`、`error`、`(T,error)` 或无结果；生成的客户端始终返回 error。支持基本数据类型、切片、数组、指针、字符串键 Map、导出结构体字段以及 `time.Time`。不支持接口参数、channel、函数、泛型实例、嵌入 Model 字段和变长参数。服务方法可能被并发调用，Native 业务数据需要自己同步。

生成器使用 Go 的 export data 和 `go/types` 分析指针方法集，生成 WASM Client、Model、Service ID / Method ID。Native 不生成注册文件，由 `RegisterService` 反射注册导出方法；请只注册愿意向 UI 开放的服务。请求和响应都使用 MessagePack；每个参数在 MessagePack 信封中携带独立二进制值，避免无类型 JSON 数字转换。RPC 单条消息限制 8 MiB，大文件走资源系统。

Server 自动监听随机 `127.0.0.1` 端口。启动 URL 包含随机会话凭据，首次导航后使用 HttpOnly SameSite Cookie；服务验证 Host、Origin 和会话。不会向局域网开放，不提供跨域 RPC。此机制防范外部网页访问，不是针对同一台计算机上有权限的恶意 Native 进程构建的沙箱。

## Package & Release

`linear build` 生成开发者可直接运行的 `dist/<name>.exe`（Windows）或 `dist/<name>`（Linux/macOS）；`linear package` 独立生成分发产物，默认执行 Release 构建，也可复用已经构建好的程序。

```json
{
  "name": "myapp",
  "native": ".",
  "frontend": "./frontend",
  "assets": "assets",
  "bindings": "frontend/bindings/bindings_gen.go",
  "services": [],
  "package": {
    "format": "zip",
    "backend": "webview2",
    "version": "1.2.3",
    "publisher": "My Company",
    "id": "com.example.myapp",
    "icon": "app.ico"
  }
}
```

版本使用三段数字 `major.minor.patch`（MSI 的 major/minor 最大 255）；`id` 应在不同版本保持稳定以便安装包升级。图标可选，使用 ICO 文件。命令行参数覆盖 JSON 配置：

```powershell
linear package
linear package -format exe -version 1.2.3
linear package -format zip -no-build
linear package -format portable -backend chrome
linear package -format msi
linear package -format zip -backend cef -cef-dir C:/CEF/runtime
```

| Format | 产物 |
|---|---|
| exe | 单 EXE（WebView2 / Chrome） |
| zip | 可直接解压使用的便携 ZIP |
| portable | 已展开的发布目录 |
| msi | WiX v4+ 生成的 Windows Installer 安装包 |

发布文件位于 `dist/packages/<name>-<version>-windows-<arch>-<backend>.*`。EXE、ZIP 和 MSI 另外生成 `.sha256` 校验文件。不覆盖开发用的 `dist/<name>.exe`；便携版目录已存在时提示更换版本或移动旧目录，`linear clean` 不删除已发布的包。

- 生成真实 Windows PE 版本、产品名、发布者和可选 ICO 图标；先打包再进行外部 Authenticode 签名（Linear 不负责签名）。
- Package 将窗口后端写入 EXE 资源，`desktop.New` 未指定 Backend 时会自动采用此配置。Native 源码显式设置的 `Options.Backend` / `WindowOptions.Backend` 优先；`-no-build` 复用的程序需要已使用支持 `desktop.PackagedBackend()` 的 Linear 版本。
- WebView2 和 Chrome 依赖目标机器已有对应 Runtime，不自动下载安装浏览器。
- CEF 需要已经组装好的运行时目录，至少包含 `cefclient.exe`、`libcef.dll`、`icudtl.dat`、`locales/` 以及该版本所需的其余 DLL、资源与许可证。将该目录完整复制到应用旁的 `cef/`，CEF 不能打包为单 EXE。
- MSI 依赖 PATH 中的 WiX Toolset v4 或更新版本（`wix.exe`）。生成 per-machine 安装器、开始菜单快捷方式、升级与卸载入口。安装时通常需要管理员权限；打包时不会安装应用或 Runtime。
- Linux 支持 `zip`、`tar.gz`、`portable`；macOS 支持 `app`、`zip`。必须在目标 OS/架构上运行 `linear package`。没有显式 `package.backend` 时，Windows 默认 `webview2`，Linux/macOS 默认 `chrome`。旧配置若显式设置 `webview2`，可用 `-backend chrome` 覆盖。

| 平台 | 格式 | Runtime | 图标 |
| --- | --- | --- | --- |
| Windows | exe / zip / portable / msi | WebView2 / Chrome / CEF | .ico |
| Linux | zip / tar.gz / portable | Chrome / CEF | .png / .svg（包内资源） |
| macOS | app / zip（内含 .app） | Chrome / CEF | .icns |

```bash
# Linux
linear package -format tar.gz
linear package -format portable -backend chrome
linear package -format zip -backend cef -cef-dir /path/to/cef-runtime
# macOS
linear package -format app
linear package -format zip -backend cef -cef-dir /path/to/cefclient.app
```

Linux CEF 目录需包含可执行的 `cefclient`、`libcef.so`、`icudtl.dat`、`locales/` 及匹配版本的资源和库。macOS 需要完整 `cefclient.app`（可传入其父目录），包括 `Contents/MacOS/cefclient`、`Contents/Frameworks/Chromium Embedded Framework.framework`、Helper 应用等。相对且不逃逸运行时目录的符号链接会被保留。CEF 的系统依赖与沙箱配置需满足宿主发行版要求，Linear 不关闭沙箱。

Linux/macOS 使用可执行文件旁的 `linear-package.json` 选择后端，必须保留完整发布目录。macOS `.app` 内包含 `Contents/Info.plist`、`Contents/MacOS/<name>`、`Contents/Resources/`（可选图标）；CEF 位于 `Contents/MacOS/cef/cefclient.app`。ZIP/TAR.GZ 带 `.sha256`，便携目录与 `.app` 不自动覆盖。macOS 发布签名、公证、DEB、DMG 均不在本版范围内。

## Resource System

```go
store := app.Resources()
file, err := store.Expose("C:/files/demo.mp4")
image, err := store.Bytes("preview.png", pngData)
embedded, err := store.Embed(assets, "assets/icon.png")
stream, err := store.Stream("output.txt", reader)
store.Release(file.ID)
```

每个成功调用返回 `Resource{ID, URL, Name, MIME}`，可直接作为 Service 返回值。UI 使用已有的图片和媒体控件：

```go
ui.Image(image.URL)
ui.Video(file.URL)
ui.Audio(audio.URL)
```

`Expose` 只公开显式注册的单个文件；`Bytes` 复制数据，`Embed` 使用 fs.FS。可 Seek 的文件和内存支持 GET/HEAD、HTTP Range 和下载，URL 加 `?download=1` 以附件形式下载。非 Seekable Stream 为一次性流，不支持 Range。`AcceptUpload(name, maxBytes, receive)` 创建一次性限额 POST 资源 URL，Native 回调可以流式处理上传数据。释放资源后不接受新请求，关闭应用时清理资源。

资源访问权限 V1 为同一应用的 authenticated session；不同窗口共享同一个资源 Store，暂不提供窗口级权限隔离。

## Window System

### Window Backend

三个后端使用相同的 HTTP Server、MessagePack RPC 和 Linear WASM Assets。Windows 默认 WebView2 原生嵌入；Linux/macOS 默认 Chrome App Mode。Chrome 与 CEF 是独立的浏览器宿主进程，不与用户正在使用的浏览器共享 profile。

```go
app := desktop.New(&desktop.Options{
    Title: "My Application", Width: 1000, Height: 700,
    Assets: assets,
    Backend: desktop.WebView2(), // 默认
    Frameless: true,
    Resizable: desktop.Bool(true), // nil 也表示可调整大小
    AlwaysOnTop: false,
    MinWidth: 600, MinHeight: 400, // WebView2 专用
})
```

其他后端：

```go
desktop.ChromeAppMode()
desktop.ChromeAppMode(desktop.ChromeOptions{
    Executable: "C:/Program Files/Google/Chrome/Application/chrome.exe",
})
desktop.CEF(desktop.CEFOptions{
    Executable: "C:/CEF/cefclient.exe",
})
```

- Chrome App Mode：自动查找已安装 Chrome，也可指定 Chromium/Edge 可执行文件。每个窗口使用独立临时 `--user-data-dir`。可以设置 `LINEAR_CHROME_EXECUTABLE`。退出时尽量关闭所属进程树并清理临时 profile；受文件锁或文件系统权限影响时，临时目录可能残留。
- CEF：使用官方 CEF 二进制发行包的 `cefclient.exe` 或兼容该参数协议的自定义 CEF Host；需要同时部署对应版本的 CEF DLL、资源和 locales。通过 `--url`、`--cache-path`、`--hide-controls` 等参数启动。可设置 `LINEAR_CEF_EXECUTABLE`，也可放在应用旁的 `cef/` 目录。cefclient 是示例宿主，生产发布建议使用精简、经过安全审查的 CEF Host；Linear 不自动下载或打包 CEF。
- 外部宿主仅接管启动进程 PID 所拥有的顶层窗口，不通过窗口标题匹配，不关闭用户已有浏览器窗口。外部窗口大小、标题、边框、置顶与拖动由 Windows 窗口 API 控制，Chromium 自身可能重设样式或标题，因此这些操作是 best-effort。
- `Transparent: true` 当前返回明确的不支持错误；WebView2 的透明网页背景不等于原生窗口逐像素透明。
- `MinWidth/MinHeight/MaxWidth/MaxHeight` 在 WebView2 后端通过原生窗口尺寸约束实现；外部宿主不支持跨进程交互式尺寸约束，配置这些属性会返回错误。
- `WindowOptions.Backend` 可以为独立窗口覆盖应用默认后端。
- Linux/macOS：Chrome 自动查找 PATH 上的浏览器，macOS 也查找 `/Applications` 与 `~/Applications` 下的 Chrome、Chromium、Edge。CEF 优先查找 `LINEAR_CEF_EXECUTABLE` 或应用旁的 `cef/cefclient`（Linux）、`cef/cefclient.app`（macOS）。也可显式设置 Executable；macOS 支持 `.app` 路径。进程使用独立进程组和临时 profile，等待经过认证的窗口 SSE 连接再报告启动完成；关闭应用时停止所属进程组。最后一个页面连接消失超过 10 秒时也会关闭仍驻留的宿主，短暂 Reload/重连不影响窗口。`StartupTimeout` 默认 15 秒。`linear dev` 重启 Native 时先发送 SIGTERM，给应用正常关闭外部浏览器的机会。
- Linux/macOS 支持窗口启动、独立 profile、关闭、多窗口和 HTTP Reload；Chrome 使用 `--window-size` 请求初始尺寸（由浏览器和窗口管理器决定），CEF 使用宿主默认尺寸，`Frameless` 通过 CEF 的 `--hide-frame` 请求。需要强制无边框、隐藏、置顶、关闭交互缩放、透明或尺寸约束的 Chrome/CEF 原生窗口选项会明确报错（CEF 的无边框除外）。运行时 `State`、`Minimize`、`Maximize`、`Restore`、`SetTitle` 等原生控制及 WASM 的 `Show`、`Hide`、`SetBounds` 返回不支持；Native Go 旧的无返回值 `Show`/`Hide`/`SetBounds` 不执行原生操作。窗口标题可使用 UI 的网页标题 API。没有要求额外的 X11/Wayland/Accessibility 依赖。

### WASM Window Control

每个窗口都有独立的随机 token；启动页将 token 交给当前 WASM 实例。控制请求通过已有同源会话鉴权和 MessagePack，不使用 JS Binding，也不会操作其他窗口。

```go
// Frontend (GOOS=js GOARCH=wasm)
window := desktop.CurrentWindow()
if window.Available() {
    ui.Button("Minimize").OnClick(func() {
        go func() { _ = window.Minimize() }()
    })

    ui.Box().OnMouseDown(func(e ui.MouseEvent) {
        if e.Button == 0 {
            go func() { _ = window.StartDrag() }()
        }
    })
}
```

Native 和 WASM 均提供 `Minimize()`、`Maximize()`、`Restore()`、`IsMaximized()`、`State()`、`SetTitle()`、`SetFrameless()`、`SetResizable()`、`SetAlwaysOnTop()`、`StartDrag()`、`StartResize(edge)`，原有 Show/Hide/Close/Reload/SetBounds 也可使用。WASM 请求必须从 goroutine 发起，避免阻塞浏览器事件循环。拖动或调整大小在鼠标按下事件中发起，外部宿主对原生消息的响应取决于版本。

WebView2 的 `Options`、`WindowOptions`、`SetBounds` 和 `State().Bounds` 中的 Width/Height，以及 Min/MaxWidth/Height，均使用 **DPI 无关的逻辑像素（96 DPI）**，表示包含窗口边框和标题栏在内的外部尺寸。例如 `Width: 900, Height: 640` 在 150% 缩放时对应 1350×960 物理像素；跨显示器移动时自动适配新的 DPI。`Bounds.X/Y` 仍为原生屏幕坐标，支持负坐标；Chrome/CEF 外部宿主的尺寸保持原来的原生像素语义。

运行带自定义标题栏的示例：

```powershell
$env:LINEAR_WINDOW_BACKEND = "chrome" # webview2 / chrome / cef
go run ./cmd/linear dev -dir ./desktop/examples/native
```

在已安装对应 Runtime 的图形会话中，可以通过 `LINEAR_TEST_CHROME=1` 或 `LINEAR_TEST_CEF=1` 运行 `go test ./desktop -run TestExternalWindowSmoke -v` 启用真实外部窗口冒烟测试。Windows 另支持 `LINEAR_TEST_WEBVIEW2=1`。

Windows 后端为每个窗口建立独立的 COM STA 线程和消息循环。默认 WebView2 用户数据目录为 `%APPDATA%/LinearDesktop/<exe-name>`，可通过 `desktop.Options.DataPath` 或 `desktop.WindowOptions.DataPath` 指定其他可写目录。由于 HTTP Server 每次启动分配随机端口，浏览器的 LocalStorage 不保证跨进程重启持久化；持久设置建议由 Native Service 管理。

```go
window, err := app.NewWindow(desktop.WindowOptions{
    Title: "Inspector", Width: 500, Height: 700, Center: true,
})
window.SetBounds(desktop.Bounds{X:100,Y:150,Width:600,Height:700})
window.Show()
window.Hide()
window.Reload()
window.Close()
```

`Run()` 默认创建一个窗口；应用可在运行前或运行中追加窗口。最后一个窗口退出后停止 Server 并释放资源。`Window.Done()` 可等待窗口关闭。`WindowBackend` 是独立的原生窗口后端接口，通信协议不依赖具体浏览器。

## 开发命令

| 命令 | 行为 |
|---|---|
| `linear init [dir]` | 初始化空目录，生成 Go 源码、项目配置、资源目录；本地开发版 CLI 需先添加模块依赖 |
| `linear generate` | 只生成 WASM Client，未改变的文件不写入 |
| `linear dev` | fsnotify、防抖、WASM 重编译 + SSE Reload，静态文件直接更新并 Reload；Native 变化重新生成并编译两端、成功后重启 |
| `linear build` | Release 构建、gzip 压缩、单一 Native EXE |
| `linear build -debug` | 调试构建，保留符号和控制台 |
| `linear package` | Windows: EXE / ZIP / Portable / MSI；Linux: ZIP / TAR.GZ / Portable；macOS: .app / ZIP |
| `linear run` | 执行 dist 中的已构建应用 |
| `linear clean` | 清理构建缓存、生成的 WASM/loader 和当前应用 EXE |
| `linear doctor` | 检查 Go、可选 wasm-opt、平台窗口 Runtime |

项目目录默认是当前目录，也可用 `-dir` 指定。原生源码和共享 Model 的变化目前统一走保守的完整重编译；生成文件内容相同时不重写。静态文件可在 `linear.json` 指定 `static` 目录。编译错误输出到 CLI 控制台。非 Windows 平台的安装包、代码签名与窗口间资源权限隔离属于后续阶段。
