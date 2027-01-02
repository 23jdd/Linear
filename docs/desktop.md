# 桌面式控件与应用能力

这些 API 都针对 `GOOS=js GOARCH=wasm`，不需要应用编写 HTML、CSS 或 JavaScript。

## Clipboard

```go
ui.Clipboard.WriteText("Hello", func(err error) {
    // nil 表示成功
})
ui.Clipboard.ReadText(func(text string) {
    label.SetText(text)
}, func(err error) {
    fmt.Println(err)
})
```

`Supported()` 检测文本剪贴板 API；写入回调及读取失败回调可省略。应从点击等用户手势直接调用；浏览器可能要求安全上下文、焦点和剪贴板权限。不会自动读取剪贴板或使用不可靠的旧式 execCommand 降级。

## Notification

`Notification` 是系统通知，与页面内 `Toast` 不同。先明确请求权限，再显示：

```go
ui.Notification.RequestPermission(func(p ui.NotificationPermission, err error) {
    if err == nil && p == ui.NotificationGranted {
        handle, err := ui.Notification.Show("Saved", ui.NotificationOptions{
            Body: "Your changes have been saved",
        })
        _ = handle
        _ = err
    }
})
```

`Permission()` 返回 `NotificationDefault` / `NotificationGranted` / `NotificationDenied`；`Supported()` 检测 API。`Show(title, options...)` 不会隐式询问权限，返回可 `Close()` 的句柄及错误。部分移动浏览器只支持 Service Worker 通知，本封装会报告错误，不提供后台推送。

## Shortcut / Command

```go
shortcut := ui.Shortcut(ui.CtrlKey("k"), func() {
    fmt.Println("Open search")
})
// 页面销毁时：shortcut.Close()

save := ui.Command("Save").
    Icon(ui.IconCheck).
    Shortcut(ui.CtrlKey("s")).
    AllowShortcutInText(true).
    OnExecute(func() { fmt.Println("Save") })

ui.Button("").Command(save)
ui.MenuBar(ui.MenuGroup{Label: "File", Items: []ui.MenuItem{save.MenuItem()}})
ui.SplitButton("Save", save.MenuItem()).Command(save)

save.SetEnabled(false)
save.SetEnabled(true)
```

键组合可直接使用 `KeyChord{Key: "s", Ctrl: true, Shift: true}`。完全匹配修饰键；最近注册且有效的快捷键优先，默认忽略文字编辑、输入法组合、重复按键和已经被处理的事件。`AllowInText` / `AllowRepeat` 可以显式启用；浏览器保留的系统快捷键无法保证拦截。

`Command` 统一持有执行回调、文字、图标、快捷键和启用状态，`SetEnabled` / `SetText` / `Icon` 更新绑定的按钮和菜单。按钮仍可单独禁用。`Execute()` 仅在启用且存在回调时执行，返回是否已执行。`Command.Close()` 禁用并释放快捷键；页面范围的命令和快捷键需要显式 Close。通过 Widget 销毁路径移除的视图会解除命令绑定。

## 组件

| 组件 | 主要调用 |
|---|---|
| `MenuBar(groups ...MenuGroup)` | `SetMenus(...)`，普通 MenuItem 或 Command |
| `ToolBar(items ...Component)` | LayoutWidget；Add、Gap、Align、SetChildren 等 |
| `StatusBar(items ...Component)` | LayoutWidget；用于状态文字，可放在 Column 底部 |
| `SplitButton(label string, items ...MenuItem)` | OnClick、Command、SetItems、Variant、Icon、Size、SetEnabled、Open、Close |
| `ColorPicker(label string)` | SetValue(Color)、SetRGB(uint32)、Value() Color、RGB()、OnInput、OnChange、SetEnabled |
| `NumberSlider(label string)` | Range、Step、DragPixels、SetValue、Value、OnChange、SetEnabled |
| `PropertyGrid(items ...PropertyItem)` | SetItems、Add、Clear、LabelWidth |
| `Timeline(items ...TimelineItem)` | SetItems、Add、Clear |
| `Calendar()` | SetValue、Value、SetMonth、Month、DateRange、WeekStart、OnChange、OnMonthChanged、NextMonth、PreviousMonth |
| `Carousel(items ...Component)` | SetItems、Add、Clear、SetIndex、Index、Count、Loop、Next、Previous、OnChange |

### 属性编辑器与数字拖动

```go
ui.PropertyGrid(
    ui.PropertyItem{Name: "Color", Editor: ui.ColorPicker("").SetValue(ui.RGB(0x00add8))},
    ui.PropertyItem{Name: "Width", Editor: ui.NumberSlider("px").Range(0, 500).Step(1).SetValue(120)},
    ui.PropertyItem{Name: "Name", Editor: ui.Input("").SetValue("Rectangle")},
)
```

PropertyGrid 不使用反射，也不自动绑定业务数据；应用自行选择 editor 并读取/设置其值。NumberSlider 拖动左侧标签或直接输入数值，范围和步长由应用设置；`SetValue` 不触发回调，交互变更触发 `OnChange`。ColorPicker 支持原生颜色选择器及十六进制 RGB 编辑，当前不支持 Alpha；`OnInput` 用于颜色实时变化，`OnChange` 用于提交。

### 活动时间轴、日历与轮播

```go
ui.Timeline(
    ui.TimelineItem{Title: "Created", Time: "09:00", Tone: ui.Info},
    ui.TimelineItem{Title: "Saved", Time: "10:00", Icon: ui.IconCheck, Tone: ui.Success},
)

ui.Calendar().WeekStart(time.Monday).OnChange(func(date time.Time) {
    fmt.Println(date.Format("2006-01-02"))
})

ui.Carousel(ui.Box(ui.Text("A")), ui.Box(ui.Text("B"))).Loop(true)
```

Calendar 为单日期选择的月份视图，返回本地民用日期（本地午夜）；零值代表未选择，`DateRange` 的零值代表无界。`SetValue` / `SetMonth` 不发送交互回调，月份导航和用户选日可通知应用。Timeline 是按输入顺序展示的活动/里程碑时间轴，不是动画编辑时间轴。Carousel 可放任意 Component，切换时隐藏而非销毁页面，`SetIndex` 为静默设置，Next/Previous 及交互选择触发 OnChange；不自动播放。

## 完整示例

```bash
go run ./cmd/linear serve ./examples/desktop
```

[Desktop workspace](../examples/desktop/main.go) 展示所有组件、共享命令、剪贴板、系统通知和快捷键。
