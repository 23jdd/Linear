# 交互组件

本章介绍覆盖层、菜单、对话框、通知和可调整面板。通用事件见 [Widget API](widget.md)。

## Dropdown

```go
menu := ui.Dropdown("操作",
    ui.MenuItem{Label: "复制", OnClick: func() { ui.Toast("已复制") }},
    ui.MenuItem{Label: "编辑", Disabled: true},
    ui.MenuItem{Label: "删除", Danger: true, OnClick: func() {
        ui.Toast("已删除")
    }},
).AlignEnd(true)
```

MenuItem 字段：Label (string)、Icon (IconValue)、Disabled、Danger (bool)、OnClick (func())。

| 方法 | 说明 |
|---|---|
| `Dropdown(label string, items ...MenuItem)` | 菜单按钮 |
| `SetItems(...MenuItem)` | 替换菜单项 |
| `SetText(string)` | 修改触发按钮文本 |
| `AlignEnd(bool)` | 菜单与触发器末端对齐 |
| `Open()` / `Close()` | 程序控制展开和关闭 |

点击有效菜单项时关闭菜单并调用对应回调。

## Popover

在触发按钮旁放置任意组件，而不是只接受菜单项。

```go
name := ui.Input("名称")
popover := ui.Popover("编辑",
    ui.Column(ui.Text("更新名称"), name).Gap(8).Padding(12),
).AlignEnd(true)
```

| 方法 | 说明 |
|---|---|
| `Popover(label string, content ...Component)` | 创建浮层 |
| `SetChildren(...Component)` | 替换浮层内容 |
| `AlignEnd(bool)` | 末端对齐 |
| `Open()` / `Close()` | 程序控制 |

## Dialog

模态对话框，可在创建后按需打开。

```go
name := ui.Input("项目名称")
dialog := ui.Dialog("新建项目", name).
    SetDescription("请输入项目名称").
    Confirm("创建", func() {
        ui.Toast("Created: " + name.Value())
    }).
    OnClose(func() { fmt.Println("closed") })

open := ui.Button("新建").OnClick(func() { dialog.Open() })
```

| 方法 | 说明 |
|---|---|
| `Dialog(title string, content ...Component)` | 创建对话框 |
| `SetTitle(string)` / `SetDescription(string)` | 标题 / 描述 |
| `SetChildren(...Component)` / `Add(...Component)` | 替换 / 追加内容 |
| `Confirm(label string, fn func())` | 确认按钮（空文本移除）；关闭后执行回调 |
| `Open()` / `Close()` | 打开 / 关闭 |
| `IsOpen() bool` | 是否已打开 |
| `OnClose(func())` | 关闭通知 |

Open 会在尚未挂载时将对话框挂载到页面。只需挂载触发按钮即可。重复打开同一实例时，内容状态仍存在。
需要验证输入、在错误时保持窗口打开，可以在内容中自行放置按钮并在验证成功后调用 Close。

## Drawer

侧边抽屉，和 Dialog 返回相同的 DialogWidget，使用相同的标题、内容、打开、关闭及 OnClose API。

```go
drawer := ui.Drawer("设置",
    ui.Column(ui.Text("通知"), ui.Switch("启用通知")).Gap(12),
).Left(true)
button := ui.Button("打开设置").OnClick(func() { drawer.Open() })
```

默认右侧打开；`Left(true)` 改为左侧。Confirm 为普通 Dialog 的确认按钮功能；抽屉内的自定义操作使用普通 Button。

## Toast / ToastRegion

```go
ui.Toast("保存成功")
ui.ShowToast("连接中...", 10*time.Second)
ui.ShowToast("需要手动关闭的消息", 0)
```

| 函数 | 说明 |
|---|---|
| `Toast(message string)` | 显示 5 秒通知 |
| `ShowToast(message string, duration time.Duration)` | 自定义显示时长，非正值不会自动关闭 |
| `ToastRegion() *PlainWidget` | 获取通知区域，可显式加入组件树 |

不需要预先创建或挂载 ToastRegion 才能显示通知。Toast 不返回单个可更新的通知对象。

## ContextMenu

为指定组件提供右键菜单。

```go
target := ui.Box(ui.Text("右键操作")).Padding(24)
context := ui.ContextMenu(target,
    ui.MenuItem{Label: "刷新", OnClick: func() { ui.Toast("刷新") }},
    ui.MenuItem{Label: "删除", Danger: true},
)
```

挂载 context 而非单独挂载 target。配置沿用 MenuItem。

| 方法 | 说明 |
|---|---|
| `ContextMenu(content Component, items ...MenuItem)` | 包装目标及菜单 |
| `SetItems(...MenuItem)` | 替换菜单项 |
| `SetContent(Component)` | 替换目标 |
| `Close()` | 关闭菜单 |

## CommandPalette

可搜索的命令列表，支持键盘导航和激活。

```go
palette := ui.CommandPalette(
    ui.CommandItem{Label: "打开设置", Description: "应用偏好",
        Keywords: "settings preferences", OnClick: func() {
            ui.Toast("Settings")
        }},
    ui.CommandItem{Label: "搜索文件", Keywords: "file search"},
).Shortcut(true)

ui.Run(ui.Column(
    ui.Button("命令面板").OnClick(func() { palette.Open() }),
    palette,
))
```

CommandItem 字段：Label、Description、Keywords (string)、Icon (IconValue)、Disabled (bool)、OnClick (func())。

| 方法 | 说明 |
|---|---|
| `CommandPalette(...CommandItem)` | 创建命令面板 |
| `SetItems(...CommandItem)` | 替换命令 |
| `Shortcut(bool)` | 启用或关闭 Ctrl/Cmd+K 快捷键 |
| `Open()` / `Close()` | 打开 / 关闭 |

快捷键要求将面板挂载到应用组件树；也可直接调用 Open 打开尚未挂载的面板。可用方向键导航，Enter 执行，Esc 关闭。

## Resizable

两个可拖动调整比例的面板，可用于侧栏、编辑器和详情区。

```go
split := ui.Resizable(
    ui.Box(ui.Text("文件")).Padding(16),
    ui.Box(ui.Text("编辑器")).Padding(16),
).Direction(ui.Horizontal).
    Bounds(15, 75).
    SetValue(30).
    HeightPx(400).
    OnResize(func(percent float64) { fmt.Println(percent) })
```

| 方法 | 说明 |
|---|---|
| `Resizable(first, second Component)` | 创建两个面板 |
| `Direction(Direction)` | Horizontal / Vertical |
| `Bounds(lo, hi float64)` | 第一个面板的最小、最大百分比 |
| `SetValue(float64)` / `Value() float64` | 设置 / 读取第一个面板占比，范围 0–100 |
| `OnResize(func(float64))` | 用户拖动或键盘调整时回调 |

默认水平排列、比例 50%、范围 15–85%。为 Resizable 提供足够的宽高。
