# 表单与输入控件

[返回组件手册](components.md) · [通用事件](widget.md#事件)

## FieldWidget

| 构造函数 | 用途 |
|---|---|
| Input(label string) | 单行文本输入 |
| Textbox(label string) | Input 的别名 |
| Textarea(label string) | 多行文本输入 |
| NumberInput(label string) | 数字输入 |
| DatePicker(label string) | 浏览器原生日期输入 |

五种构造均返回 FieldWidget。label 为空字符串时隐藏字段标题。

```go
preview := ui.Text("")
name := ui.Input("Name").Placeholder("Enter your name").
    Name("name").Required(true).OnInput(func(value string) {
        preview.SetText(value)
    })
name.SetValue("Alex")
```

| 方法 | 参数 / 返回值 |
|---|---|
| SetValue(string)、Value() string | 输入值 |
| SetLabel(string) | 修改字段标题 |
| Name(string) | Form 提交字段名称 |
| ID(string) | 内部输入控件 ID，同时更新关联 label/hint |
| Placeholder(string) | 占位提示 |
| Type(InputType) | TextInput、Password、Email、Search、Tel、URL |
| Required(bool)、ReadOnly(bool)、SetEnabled(bool) | 表单校验、只读、禁用 |
| Hint(string)、SetError(string) | 辅助说明、错误状态；空错误信息用于清除 |
| Focus() | 聚焦内部输入框 |
| OnInput(func(string)) | 用户输入过程中更新 |
| OnChange(func(string)) | 浏览器 change 事件（文本通常提交或失焦） |
| OnKeyDown(func(KeyEvent)) | 内部输入框键盘事件 |

SetValue 不模拟用户输入事件。如果需要更新其他组件，应在设置之后调用同一个业务更新函数。
Type 主要适用于 Input；NumberInput / DatePicker 使用其内置原生类型，不应该再覆盖类型。

### NumberInput

```go
quantity := ui.NumberInput("Quantity").
    Range(1, 100).Step(1).SetNumber(5)

number, err := quantity.Number()
if err != nil {
    quantity.SetError("Enter a valid number")
} else {
    quantity.SetError("")
    fmt.Println(number)
}
```

Range(minimum, maximum float64)、Step(float64)、SetNumber(float64)、Number() (float64,error)。
Range/Step 设置浏览器的数字约束，不取代表单提交时的业务验证；非法/空值通过 Number 返回解析错误。

### DatePicker / Textarea

```go
ui.DatePicker("Due date").
    DateRange("2026-01-01", "2027-12-31").
    SetValue("2026-12-30")

ui.Textarea("Description").Rows(4).Placeholder("Add details")
```

日期值采用 YYYY-MM-DD 字符串，空字符串表示无值。具体日期选择器和日历弹层外观由浏览器控制。
Textarea 的 Rows(int) 用于初始行数，通用 Height 可额外设置高度。

## Select / Combobox

```go
options := []ui.Option{
    {Value:"dev", Label:"Engineering"},
    {Value:"design", Label:"Design"},
    {Value:"ops", Label:"Operations", Disabled:true},
}

team := ui.Select("Team", options...).SetValue("dev").
    OnChange(func(value string) { fmt.Println(value) })

search := ui.Combobox("Find a team", options...).
    Placeholder("Choose or type").OnInput(func(value string) {
        fmt.Println(value)
    })
```

Option 字段：Value string、Label string、Disabled bool。
Select 使用原生下拉选择，Combobox（别名 ComboBox）使用原生带建议列表的文本框，
允许输入非列表值，不是限制值必须在选项中的选择器。

| 方法 | 说明 |
|---|---|
| SetOptions(...Option) | 替换选项 |
| SetValue(string)、Value() string | 设置/读取提交值 |
| Name(string) | Form 字段名称 |
| Placeholder(string) | 主要用于 Combobox，原生 Select 不提供普通输入框占位符 |
| SetEnabled(bool)、Required(bool) | 禁用与校验 |
| OnChange(func(string))、OnInput(func(string)) | 浏览器 change/input 事件 |

更新选项后不要假设原值一定有效；必要时显式 SetValue。

## Checkbox / Radio / Switch

全部返回 ChoiceWidget；CheckBox 是 Checkbox 的别名。

```go
enabled := ui.Switch("Notifications").
    SetChecked(true).
    Description("Receive new issue notifications").
    OnChange(func(checked bool) { fmt.Println(checked) })

check := ui.Checkbox("Include completed").Name("completed").SetValue("yes")

radioA := ui.Radio("Small").Name("size").SetValue("s").SetChecked(true)
radioB := ui.Radio("Large").Name("size").SetValue("l")
```

| 方法 | 说明 |
|---|---|
| SetText(string)、Description(string) | 标题与辅助说明 |
| Name(string) | Form 名称；Radio 使用相同 Name 互斥 |
| SetValue(string)、Value() string | 表单提交值，不是复选状态 |
| SetChecked(bool)、IsChecked() bool | 实际选中状态 |
| SetEnabled(bool)、Required(bool) | 禁用/必填 |
| OnChange(func(bool)) | 用户改变选中状态后的回调 |

Radio 组中选中另一个 Radio 时，浏览器会取消之前的选项。若需要一个统一的值和回调，请使用 RadioGroup。
程序调用 SetChecked 不会主动派发 change 事件。FormData 通常只包含选中的 Checkbox/Radio 值。

## RadioGroup

```go
group := ui.RadioGroup("Priority",
    ui.Option{Value:"low", Label:"Low"},
    ui.Option{Value:"high", Label:"High"},
).Name("priority").SetValue("high").
    OnChange(func(v string) { fmt.Println(v) })
```

SetOptions(...Option)、Name(string)、SetValue(string)、Value() string、OnChange(func(string))。
默认内部组名称唯一；Name 可用于表单提交或指定互斥组。没有选中项时 Value 返回空字符串。

## Slider

```go
progress := ui.Progress(50)
slider := ui.Slider("Volume").Range(0, 100).Step(5).SetValue(50).
    OnChange(func(v float64) { progress.SetValue(int(v)) })
```

滑块的文字颜色和原生控件强调色可以分别设置：

```go
ui.Slider("R").Range(0, 255).
    Color(ui.RGB(0xff0000)).AccentColor(ui.RGB(0xff0000))
```

`Color(Color)` 设置标签和当前数值的文字颜色；`AccentColor(Color)` 设置原生滑块强调色（具体外观由浏览器决定）。`ClearColor()` 和 `ClearAccentColor()` 分别恢复主题默认颜色。

默认范围 0–100，步长 1，初始值 50。Range(lo, hi float64)、Step(float64)、
SetValue(float64)、Value() float64、Name(string)、SetEnabled(bool)、OnChange(func(float64))。
OnChange 监听 input 事件，因此拖动时连续回调；SetValue 限制在当前范围内并刷新数值文字。

## FileUpload

```go
status := ui.Text("")
picker := ui.FileUpload("Attachments").
    Accept(".png", ".jpg", "application/pdf").
    Multiple(true).Name("attachments").
    OnChange(func(files []ui.File) {
        status.SetText(fmt.Sprintf("%d files selected", len(files)))
        if len(files) > 0 {
            files[0].Read(func(data []byte, err error) {
                if err != nil {
                    status.SetText(err.Error())
                    return
                }
                status.SetText(fmt.Sprintf("Read %d bytes", len(data)))
            })
        }
    })
```

File 包含 Name、Type 两个字符串和 Size int64（字节数）。Read(func([]byte,error)) 异步读取整个文件内容。
FileUpload 专用方法：Accept(...string)、Multiple(bool)、Name(string)、Required(bool)、
SetEnabled(bool)、Clear()、Files() []File、OnChange(func([]File))。
Accept 是浏览器文件选择过滤提示，不等于安全校验；用户仍应检查所选文件的类型与大小。
FileUpload 只选择文件而不自动上传网络，读取大文件会消耗对应 WASM 内存。

## OpenFileDialog / OpenDirectoryDialog

不需要在界面创建 FileUpload 控件。直接在按钮事件中打开系统文件对话框：

```go
ui.Button("Open files").OnClick(func() {
    ui.OpenFileDialog(ui.FileDialogOptions{
        Multiple: true,
        Accept: []string{".png", ".jpg", "application/pdf"},
        OnCancel: func() { ui.Toast("Canceled") },
        OnError: func(err error) { ui.Toast(err.Error()) },
    }, func(files []ui.File) {
        for _, file := range files {
            fmt.Println(file.Name, file.Size)
        }
    })
})

ui.Button("Open folder").OnClick(func() {
    ui.OpenDirectoryDialog(ui.DirectoryDialogOptions{}, func(dir ui.Directory) {
        fmt.Println(dir.Name)
        for _, file := range dir.Files {
            fmt.Println(file.RelativePath)
        }
    })
})
```

- `FileDialogOptions`：`Multiple`（默认 false）、`Accept`、可选的 `OnCancel` 和 `OnError`。
- `DirectoryDialogOptions`：可选的 `OnCancel` 和 `OnError`。
- 文件读取继续使用 `File.Read(func([]byte, error))`；选择文件不会自动上传或读取全部内容。
- `Directory.Name` 为根目录名称，`Directory.Files` 为递归文件列表；`File.RelativePath` 不包含根目录名称，例如 `docs/readme.txt`。空子目录不返回。
- 优先使用 `showOpenFilePicker` / `showDirectoryPicker`，API 不可用时使用临时隐藏的 `input[type=file]` / `webkitdirectory`。目录降级模式无法识别空目录；原生 API 被拒绝或取消时不会再次弹窗。
- 必须直接在用户点击等操作的回调中调用；原生选择器需要浏览器安全上下文及用户激活。选择成功才调用结果回调。

## OnDropFiles

```go
ui.Box(ui.Text("Drop files here")).
    HeightPx(100).
    OnDropFiles(func(files []ui.File) {
        fmt.Println(len(files))
    })
```

所有 Widget 均支持 `OnDropFiles(func([]File))`。它接收系统拖入的文件，阻止浏览器默认打开文件，并忽略非文件拖动。传入 `nil` 解除监听；拖入目录不递归展开。

## Form

```go
form := ui.Form(
    ui.Input("Name").Name("name").Required(true),
    ui.Input("Email").Name("email").Type(ui.Email).Required(true),
    ui.Checkbox("Subscribe").Name("subscribe").SetValue("yes"),
    ui.Button("Submit").Submit(),
).OnSubmit(func(values ui.FormValues) {
    fmt.Println(values.Get("name"), values.Get("email"))
    ui.Toast("Saved")
})
```

Form 会阻止浏览器默认页面提交；只在通过原生表单约束时触发提交事件，
应用在回调中执行额外校验、HTTP 请求或存储。

FormValues：

```go
type FormValues struct {
    Values map[string][]string
    Files  map[string][]File
}
```

Get(name string) string 返回该名称的首个文字值；重名字段全部值从 Values 读取，文件从 Files 获取。
Form 专用方法：Add(...Component)、SetChildren(...Component)、Values() FormValues、
OnSubmit(func(FormValues))、Reset()。Reset 调用浏览器原生表单重置，不自动派发各字段的 OnChange；
为确保业务初始值一致，也可显式调用各组件 setter。
