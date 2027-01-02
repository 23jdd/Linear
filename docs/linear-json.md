# linear.json 配置参考

`linear.json` 位于 Linear Desktop 项目根目录，供 `linear generate`、`linear dev`、`linear build`、`linear package`、`linear run` 和 `linear clean` 使用。它描述构建目标、资源、RPC Client 生成和发布配置，不是运行时窗口配置。

在项目根目录执行 `linear init`（目录须为空）可生成初始配置，或使用 `linear init myapp` 创建新项目。其他命令默认使用当前目录，也可以通过 `-dir` 指定项目目录，例如 `linear build -dir ./myapp`。

## 完整配置

以下列出当前版本支持的全部字段。示例中的 `static/`、`static/app.ico` 需要实际存在；没有静态资源或应用图标时可省略对应字段。

```json
{
  "name": "myapp",
  "native": ".",
  "frontend": "./frontend",
  "assets": "assets",
  "static": "static",
  "bindings": "frontend/bindings/bindings_gen.go",
  "wasmOpt": false,
  "services": [
    {
      "package": "./services",
      "type": "UserService"
    }
  ],
  "package": {
    "format": "zip",
    "backend": "webview2",
    "version": "0.1.0",
    "publisher": "My Company",
    "id": "com.example.myapp",
    "icon": "static/app.ico",
    "cefDir": ""
  }
}
```

使用标准 JSON，不支持注释。未填写的字段采用下文默认值；不要将必需的非空路径显式设为 `""`。`native`、`frontend`、`assets`、`bindings`、`static` 均以项目根目录为基准，不允许使用绝对路径或 `..` 跳出项目。

## 项目与构建

| 字段 | 类型 | 默认值 | 说明 |
| --- | --- | --- | --- |
| `name` | string | `app` | 应用名称、Native 输出文件名和发布包名称。不是窗口标题；不得包含路径分隔符，发布时还须符合 Windows 文件名规则。 |
| `native` | string | `.` | Native Go main package 的构建目标，例如 `./cmd/myapp`。以宿主系统和架构编译。 |
| `frontend` | string | `./frontend` | Go WASM main package 的构建目标。使用 `GOOS=js GOARCH=wasm CGO_ENABLED=0` 编译。 |
| `assets` | string | `assets` | 正式构建时发布 WASM、Go runtime loader 和静态资源的目录。必须与项目根目录不同。 |
| `static` | string | 空 | 可选静态资源源目录。复制内容并保留相对目录结构；不能与 `assets` 相同、互相包含或指向项目根目录。 |
| `bindings` | string | `frontend/bindings/bindings_gen.go` | 自动生成的 Go WASM Client 源文件路径，须以 `.go` 结尾。会覆盖生成文件，不要在其中编写手动代码。 |
| `wasmOpt` | boolean | `false` | 是否在 Release WASM 构建中运行 `wasm-opt -Oz`；需要 PATH 中安装 Binaryen 的 `wasm-opt`。 |
| `services` | array | 空数组 | 需要分析并生成 WASM Client 的 Go Service 列表。 |
| `package` | object | 见发布配置 | 可选桌面发布配置；仅在打包时使用。 |

### 目录与资源

```text
myapp/
  linear.json
  go.mod
  main.go                         # Native
  services/
    user.go
  frontend/
    main.go                       # Go WASM
    bindings/bindings_gen.go      # 自动生成
  static/                         # 自己维护的静态资源，可选
    app.ico
    images/logo.png
  assets/                         # 正式构建资源目录
    keep.txt
    app.wasm.gz
    wasm_exec.js
    images/logo.png
  .linear/                        # 开发与临时构建产物
  dist/
    myapp.exe
    packages/                     # 发布产物
```

`linear build` 生成 Client，编译 WASM，将资源发布至 `assets`，再编译 Native。Native 代码需要将生成资源嵌入，并交给 `desktop.Options.Assets`：

```go
//go:embed assets/*
var assets embed.FS

func main() {
    app := desktop.New(&desktop.Options{Title: "My App", Assets: assets})
    if err := app.Run(); err != nil {
        log.Fatal(err)
    }
}
```

默认运行时支持直接包含 `app.wasm` / `app.wasm.gz` 的文件系统，或包含 `assets/` 子目录的文件系统。若调整 `assets` 的目录名或 Native 源码位置，请同步修改 Go 的 `//go:embed` 路径（相对于 Go 源文件目录），必要时用 `fs.Sub` 将资源目录作为文件系统根传给 `Options.Assets`。仅修改 JSON 不会自动修改 Go 源码。

静态文件被复制到资源目录根，例如 `static/images/logo.png` 可在 WASM UI 中通过 `ui.Image("/images/logo.png")` 使用。不要在 `static` 中放入保留文件 `app.wasm`、`app.wasm.gz`、`wasm_exec.js`、`revision`、`.linear-static.json`；不支持隐藏文件及符号链接。需要在运行时访问的外部文件应使用 [Resource System](desktop-runtime.md#resource-system)，而非静态目录。

- Release 构建会生成 `app.wasm.gz`（Gzip 压缩），即使 `wasmOpt` 为 `false`。
- `linear dev` 使用独立的 `.linear/devassets`，开发模式不执行 `wasm-opt`，监控 `static` 中的资源并在改动后刷新窗口。
- `linear build -debug` 生成未压缩的 `app.wasm`，也不会执行 `wasm-opt`。

启用 `wasmOpt` 后若未找到 `wasm-opt`，Release 构建会报错，而不是静默跳过优化。

## Services 与 Client 生成

每个 `services` 数组元素支持两个字段：

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `package` | string | 必需。Service 所在 Go package 的路径或导入路径，由 `go list` 解析。例如 `./services`。 |
| `type` | string | 必需。该 package 中导出的、非泛型的命名 struct 类型名称，例如 `UserService`。 |

```json
{
  "services": [
    {"package": "./services", "type": "UserService"},
    {"package": "./services", "type": "FileService"}
  ]
}
```

`linear generate` 根据 Service 的导出方法和 Model 生成 `bindings` 所指向的一个 Go 文件。`linear build` 和 `linear dev` 会在需要时执行生成。Service 名称应唯一；支持的方法参数及返回值类型参见 [HTTP RPC 与 Client 生成](desktop-runtime.md#http-rpc-与-client-生成)。

此配置只用于生成 WASM Client，**不会自动注册 Native Service**。在 Native 端仍须执行：

```go
app.RegisterService(&services.UserService{})
app.RegisterService(&services.FileService{})
```

随后可以在 WASM 中调用生成的 Client（从 goroutine 发起请求）：

```go
user, err := bindings.UserService.GetUser(1)
```

不使用 RPC 的项目可省略 `services` 或设置 `"services": []`。

## 发布配置 `package`

`package` 由 `linear package` 读取，可省略整个对象或任意可选字段。Windows、Linux 和 macOS 在各自目标平台打包。

| 字段 | 类型 | 默认值 | 说明 | CLI 参数 |
| --- | --- | --- | --- | --- |
| `format` | string | `zip` | Windows：`exe`、`zip`、`portable`、`msi`；Linux：`zip`、`tar.gz`、`portable`；macOS：`app`、`zip`。 | `-format` |
| `backend` | string | Windows: `webview2`；Linux/macOS: `chrome` | 打包窗口后端：`webview2`（仅 Windows）、`chrome`、`cef`。跨平台项目建议省略以采用平台默认值。 | `-backend` |
| `version` | string | `0.1.0` | 三段数字版本 `major.minor.patch`；每段最大 65535，MSI 的 major/minor 最大 255。 | `-version` |
| `publisher` | string | `name` 的值 | 发布者/公司名称，写入发布元数据及 Windows 版本信息和 MSI 元数据。不是代码签名证书。 | `-publisher` |
| `id` | string | `linear.<name>`（必要时生成稳定 ID） | 稳定的应用标识。1–128 个字符，首字符须为 ASCII 字母或数字，其余允许字母、数字、`.`、`_`、`-`。 | `-id` |
| `icon` | string | 空 | Windows `.ico`、Linux `.png`/`.svg`（包内资源）、macOS `.icns`；支持项目相对路径或绝对路径。 | `-icon` |
| `cefDir` | string | 空 | CEF 运行时目录（macOS 为完整 `cefclient.app` 或其父目录）；仅 `backend: "cef"` 时有效且必需，支持相对路径或绝对路径。 | `-cef-dir` |

`id` 在应用升级时应保持不变，尤其用于 MSI 升级。版本号不要加 `v` 前缀或 `-beta` 等后缀。

### Format

| 值 | 输出方式 | 说明 |
| --- | --- | --- |
| `exe` | 独立 EXE | 支持 WebView2 / Chrome；不支持 CEF。 |
| `zip` | ZIP 压缩包 | 全平台；解压后运行，macOS 内含 `.app`。 |
| `portable` | 便携目录 | Windows / Linux；已展开的应用和必要文件。 |
| `msi` | Windows 安装包 | 需要 PATH 中的 WiX Toolset v4+。支持安装、卸载和升级。 |
| `tar.gz` | Linux 归档 | 保留执行权限和内部相对符号链接。 |
| `app` | macOS 应用包 | 完整 `.app`，含 Info.plist、可执行文件及资源。macOS ZIP 内也包含完整 `.app`。 |

### Backend

| 值 | 依赖 | 发布要求 |
| --- | --- | --- |
| `webview2` | Microsoft WebView2 Runtime | 仅 Windows，目标机器需已安装 Runtime。 |
| `chrome` | Chrome/Chromium 应用窗口 | 目标机器需安装受支持的浏览器。 |
| `cef` | 外部 CEF Host | 需要已组装的 `cefDir`，打包时复制到应用旁的 `cef/` 目录。 |

CEF 配置示例：

```json
{
  "package": {
    "format": "zip",
    "backend": "cef",
    "cefDir": "C:/CEF/runtime"
  }
}
```

CEF 目录应包含 `cefclient.exe`、`libcef.dll`、`icudtl.dat`、`locales/` 及其余匹配版本、架构的 DLL、资源、许可证。Linear 打包不会自动下载对应 Runtime。

## CLI 与配置优先级

发布字段的优先级：**命令行参数 > `linear.json` > 默认值**。

```powershell
linear package
linear package -format msi -version 1.0.0
linear package -format zip -backend cef -cef-dir C:/CEF/runtime
```

`-dir`、`-debug`、`-no-build` 是 CLI 参数，不是 JSON 字段。`-no-build` 复用现有的 `dist/<name>.exe`（Windows）或 `dist/<name>`（Linux/macOS）；默认 `linear package` 会先进行 Release 构建。

发布包位于 `dist/packages/`，例如 `myapp-1.0.0-windows-amd64-webview2.msi`、`myapp-1.0.0-linux-amd64-chrome.tar.gz`、`myapp-1.0.0-darwin-arm64-chrome.app`。EXE、ZIP、MSI 和 TAR.GZ 还会生成对应的 `.sha256` 文件；`linear clean` 不删除已发布的包。Linux/macOS 依赖可执行文件旁的 `linear-package.json` 选择后端，必须保留完整发布目录。macOS 发布签名和公证需要另外完成。

### 与 Go `desktop.Options` 的关系

`package.backend` 在打包时写入 EXE 资源，**不是** `linear dev` 的运行时后端配置。Native 代码如果显式设置 `Options.Backend` 或 `WindowOptions.Backend`，该设置优先于打包配置。要让已打包 EXE 自动选择后端，应将 `Backend` 留为 nil。

窗口标题、大小、DPI 逻辑尺寸、无边框、是否可调整大小、运行时数据目录等均在 Go 代码中配置，不在 `linear.json` 中配置：

```go
app := desktop.New(&desktop.Options{
    Title:     "My Application",
    Width:     1000,
    Height:    700,
    Frameless: true,
    Assets:    assets,
})
```

更多运行时 API、资源、RPC、开发与发布细节见 [Linear Desktop 开发文档](desktop-runtime.md)。
