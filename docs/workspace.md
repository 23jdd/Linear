# DockLayout 与浏览器工作区

## DockLayout

五个停靠区域：Left、Right、Top、Bottom、Center。每个区域支持多个标签页；
拖动标签到出现的停靠目标即可移动到新区域，同一区域内的面板组成标签组。
拖动边缘分隔线调整区域尺寸，也可聚焦分隔线后用方向键调整。
聚焦标签后使用 Alt + 方向键移动到对应边缘区域，Alt + Home 停靠到中心。

```go
dock := ui.DockLayout().
    Left(ui.DockPanel("Explorer", explorer).Key("explorer")).
    Right(ui.DockPanel("Properties", properties).Key("properties")).
    Bottom(ui.DockPanel("Terminal", terminal).Key("terminal")).
    Center(
        ui.DockPanel("Editor", editor).Key("editor").Closable(false),
        ui.DockPanel("Preview", preview).Key("preview"),
    ).
    SetRegionSize(ui.DockLeft, 220).
    SetRegionSize(ui.DockBottom, 160).
    Height(ui.Vh(85)).FillWidth()
```

同一区域可加入任意数量的 `DockPanel`，也可以直接传入 Component，由组件库创建默认面板。
面板 Key 默认为标题；持久化布局时建议使用唯一且稳定的 Key。同一布局内不允许重复 Key。
关闭面板、切换标签和移动位置只改变视图，原有组件实例及内部状态不丢失。
初版支持五区停靠和分隔线调整，不包含任意递归分割或独立浮动窗口。

| API | 作用 |
|---|---|
| `DockLayout()` | 构建布局 |
| `DockPanel(title, content)` | 构建可停靠面板 |
| `Key(id)` / `PanelKey()` | 配置 / 读取稳定键 |
| `Closable(bool)` | 面板是否可以关闭 |
| `Left/Right/Top/Bottom/Center(...Component)` | 添加面板 |
| `Select(id)` / `Active(region)` | 选中 / 获取活动标签 |
| `MovePanel(id, region)` | 移动到指定区域 |
| `ClosePanel(id)` / `OpenPanel(id)` | 关闭 / 重开面板 |
| `PanelRegion(id) (DockRegion, bool)` | 面板位置及是否打开 |
| `SetRegionSize(region, pixels)` / `RegionSize(region)` | 设置 / 读取期望的边缘区域尺寸 |
| `SaveLayout() DockLayoutState` / `RestoreLayout(state)` | 保存 / 恢复布局 |
| `OnLayoutChange(func(DockLayoutState))` | 用户主动修改布局时通知 |

保存状态使用普通 Go 数据，可序列化为 JSON。状态仅包含布局信息，
不会序列化组件对象或业务数据。

```go
data, _ := json.Marshal(dock.SaveLayout())
_ = ui.LocalStorage.Set("layout", string(data))

if data, ok := ui.LocalStorage.Get("layout"); ok {
    var state ui.DockLayoutState
    if json.Unmarshal([]byte(data), &state) == nil {
        dock.RestoreLayout(state)
    }
}
```

## 窗口尺寸与 viewport 单位

```go
size := ui.WindowSize()
fmt.Println(size.Width, size.Height)
fmt.Println(ui.WindowWidth(), ui.WindowHeight())

cancel := ui.OnWindowResize(func(size ui.LayoutSize) {
    fmt.Println(size.Width, size.Height)
})
// 不再需要监听时调用 cancel()

ui.Box().Width(ui.Vw(50)).Height(ui.Vh(100))
```

`WindowSize` 是浏览器内容视口的 innerWidth / innerHeight（CSS 像素），
不是物理屏幕大小。Vw(50) 为视口宽度的 50%，Vh(100) 为视口高度的 100%，
二者是类型安全的 Length，可用于 Width、Height、MinWidth、MaxHeight 等。

## 打印

```go
ui.Button("Print page").OnClick(func() {
    if err := ui.Print(); err != nil {
        ui.Toast(err.Error())
    }
})

ui.Button("Print report").OnClick(func() {
    if err := ui.Print(report); err != nil {
        ui.Toast(err.Error())
    }
})
```

`Print()` 打印整个当前页面，`Print(component, ...)` 打印指定组件的临时副本。
调用原生浏览器打印对话框，用户可以选择打印机或另存为 PDF。不会直接提交打印任务、
返回 PDF 文件或修改原组件。打印快照保留表单现值和 Canvas 像素；
滚动容器、虚拟列表及隐藏标签只会按当前渲染状态打印，并非自动遍历全部数据。

## 屏幕捕获

一次性 PNG 截图：

```go
image := ui.Image("")
ui.Button("Capture").OnClick(func() {
    ui.ScreenCapturePNG(func(data []byte, err error) {
        if err != nil {
            ui.Toast(err.Error())
            return
        }
        image.SetBytes(ui.ImagePNG, data)
    })
})
```

手动控制捕获会话：

```go
var stream *ui.ScreenStream
start := ui.Button("Share").OnClick(func() {
    ui.ScreenCapture(func(s *ui.ScreenStream, err error) {
        if err != nil {
            ui.Toast(err.Error())
            return
        }
        stream = s
    })
})
capture := ui.Button("Frame").OnClick(func() {
    if stream != nil && stream.Active() {
        stream.Snapshot(func(data []byte, err error) {
            if err == nil {
                image.SetBytes(ui.ImagePNG, data)
            }
        })
    }
})
stop := ui.Button("Stop").OnClick(func() {
    if stream != nil {
        stream.Stop()
    }
})
```

`ScreenCaptureSupported()` 检测浏览器 API。必须从真实用户交互中调用捕获；
浏览器会让用户选择屏幕、窗口或标签页，拒绝、取消及功能不可用均通过 error 返回。
通常需要 HTTPS 或 localhost。ScreenCapturePNG 无论成功或失败均会停止共享；
手动会话应在使用完毕后调用 Stop。截图是 PNG 字节，不会上传到服务器。
当前仅捕获视频画面，不包含音频录制。

## 运行完整示例

```bash
go run ./cmd/linear serve ./examples/workspace
```
