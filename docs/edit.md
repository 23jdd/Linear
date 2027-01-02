# 自定义文本输入（EditContext）

`Box().Edit()` 启用底层文本和 IME 输入。它不是编辑器控件，不会自动修改 Box 的可见文本；文本模型、绘制、光标、选择、键盘导航、撤销等都由应用管理。

```go
model := "Hello"
label := ui.Text(model)
box := ui.Box(label).Padding(12).Edit()
box.UpdateText(0, 0, model).UpdateSelection(len(model), len(model))
box.OnInput(func(e ui.InputEvent) {
    model = model[:e.UpdateStart] + e.Text + model[e.UpdateEnd:]
    label.SetText(model) // 应用自行更新视图
    // e.SelectionStart / e.SelectionEnd 是编辑后的选区。
})
```

点击 Box 或主动调用 `box.Focus()` 开始接收输入。`Edit()` 不会抢占焦点；重复调用不会新建输入上下文。`StopEdit()` 释放上下文和监听器，保留可见内容与 Go 回调；再次 `Edit()` 从空缓冲区开始。组件 `Remove()` / `Dispose()` 和父容器移除子树时释放编辑资源。

## 输入事件

```go
type InputEvent struct {
    Text                         string
    UpdateStart, UpdateEnd       int
    SelectionStart, SelectionEnd int
    IsComposing                  bool
}
```

`Text` 是实际替换文本（删除时是空字符串），`UpdateStart` 和 `UpdateEnd` 是旧文本中的半开区间，`SelectionStart` 和 `SelectionEnd` 是新文本中的选区。输入事件已在浏览器内部缓冲区生效，因此只更新自己的模型，**不要再次调用 `UpdateText` 重放该事件**。即便 IME 尚未提交，也要应用每次替换，而不是只在 `OnCompositionEnd` 时应用文字。

### 索引单位

所有公开索引都是 **Go UTF-8 字节偏移**，不是 rune 数量，也不是浏览器的 UTF-16 偏移。必须位于 Unicode 码点边界。内部自动转换浏览器索引，包括 Emoji 代理对。例如 `A中🙂` 的边界为 `0, 1, 4, 8`，替换 Emoji 使用 `[4,8)`。按码点提供字符边界；复杂字形/组合字符的布局由应用控制。传入无效索引或非 UTF-8 文本将 panic。文本缓冲区统一使用 LF，程序主动插入 CR/CRLF 文本前请先归一化。

## API

所有 Box 方法都返回 `*BoxWidget`，支持链式调用。

| 方法 | 说明 |
|---|---|
| `Edit()` / `StopEdit()` | 启用 / 停止底层输入 |
| `OnInput(func(InputEvent))` | 接收替换事件 |
| `OnCompositionStart(func())` | IME 开始组合 |
| `OnCompositionEnd(func())` | IME 结束组合 |
| `OnTextFormatUpdate(func([]TextFormat))` | 原生 IME 装饰范围更新 |
| `OnCharacterBoundsUpdate(func(CharacterBoundsEvent))` | 原生 IME 请求字符边界 |
| `UpdateText(start, end int, text string)` | 将应用主动进行的替换同步至浏览器，不触发 OnInput |
| `UpdateSelection(start, end int)` | 同步选区（折叠选区即光标） |
| `UpdateControlBounds(rect Rect)` | 控件的视口坐标边界 |
| `UpdateSelectionBounds(rect Rect)` | 光标或选区在视口中的矩形 |
| `UpdateCharacterBounds(start int, rects []Rect)` | 从指定字节偏移开始，每个 Unicode 码点提供一个矩形 |
| `ui.EditContextSupported() bool` | 浏览器是否公开原生 EditContext API |

传入 `nil` 可清除对应回调。没有启用编辑时，更新方法不执行操作。 `UpdateText` 用于初始化和应用主动编辑，例如清空按钮、撤销、程序插入等，同步后可显式调用 `UpdateSelection` 设置新的光标。

## IME 定位与自定义绘制

所有矩形均使用视口坐标（CSS 像素，而不是 Canvas 位图像素）。在布局、滚动或光标发生变化时，同步控件和光标边界；`box.Bounds()` 可获取控件实际位置。

```go
box.UpdateControlBounds(box.Bounds())
box.UpdateSelectionBounds(ui.Rect{X: caretX, Y: caretY, Width: 2, Height: 24})
box.OnCharacterBoundsUpdate(func(e ui.CharacterBoundsEvent) {
    // 由应用布局计算 [e.RangeStart, e.RangeEnd) 的字符矩形。
    box.UpdateCharacterBounds(e.RangeStart, characterRects)
})
box.OnTextFormatUpdate(func(formats []ui.TextFormat) {
    // 根据 RangeStart/RangeEnd、UnderlineStyle、UnderlineThickness 绘制装饰。
})
```

## 浏览器兼容

优先使用原生 EditContext，不创建 input、textarea 或 contenteditable。不支持或无法关联原生上下文时，框架内部使用不可见的 textarea 接收文本、IME、删除、选区替换和粘贴，并计算等价替换事件；应用无需操作 DOM。textarea 的位置尽量跟随光标；原生专有的文本格式及字符边界请求回调在降级模式不可用，候选窗口精确定位取决于浏览器和系统。应用应通过 `UpdateSelection` 管理光标，并自行实现键盘导航。

## 示例：Easy Editor

```bash
go run ./cmd/linear serve ./examples/editor
```

[完整示例](../examples/editor/main.go) 仅使用 Go、Box、Canvas 和事件回调，实现单行文本显示、光标、鼠标拖选、方向键、Home/End、Shift 选区、Ctrl/Cmd+A、IME 装饰、横向滚动和清空。光标与选区由示例绘制；文字输入、删除、粘贴由底层事件提供。示例的导航按 Unicode 码点进行，未实现完整的 grapheme、双向文本布局、撤销或多行编辑器。
