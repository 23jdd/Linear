# 数据与导航组件

所有组件均继承 [Widget](widget.md) 的通用属性。集合更新采用显式 setter，不需要重新运行整棵 UI 树。

## Table

简单的纯文本表格，适合静态数据和小型结果集。

```go
table := ui.Table("名称", "状态", "大小").
    Caption("文件列表").
    SetRows([]string{"main.go", "Ready", "12 KB"},
            []string{"go.mod", "Ready", "1 KB"})
table.AddRow("README.md", "Updated", "4 KB")
```

| 方法 | 说明 |
|---|---|
| `Table(headers ...string)` | 创建列标题 |
| `SetHeaders(headers ...string)` | 替换列标题 |
| `SetRows(rows ...[]string)` | 替换所有数据行 |
| `AddRow(cells ...string)` | 追加一行 |
| `Caption(text string)` | 设置表格说明 |

需要自定义单元格、排序或选择时使用 DataGrid。

## DataGrid

支持自定义组件单元格、列排序及多选。

```go
grid := ui.DataGrid(
    ui.DataColumn{Label: "任务", Sortable: true},
    ui.DataColumn{Label: "进度", Sortable: true, Numeric: true},
    ui.DataColumn{Label: "状态"},
).Selectable(true)

grid.SetRows(
    ui.DataRow{ID: "1", Cells: []ui.DataCell{
        {Value: "Build"}, {Value: "80"},
        {Value: "Running", Content: ui.Badge("Running")},
    }},
    ui.DataRow{ID: "2", Cells: []ui.DataCell{
        {Value: "Test"}, {Value: "100"}, {Value: "Done"},
    }},
)
grid.OnSelectionChange(func(ids []string) {
    fmt.Println(ids)
}).OnSort(func(column int, ascending bool) {
    fmt.Println(column, ascending)
})
grid.Sort(1, false)
grid.SetSelected("1")
```

| 配置类型 | 字段 |
|---|---|
| DataColumn | Label: string；Sortable, Numeric: bool |
| DataRow | ID: string；Cells: []DataCell；Selected, Disabled: bool |
| DataCell | Value: string；Content: Component |

每行使用唯一且稳定的 ID。即使提供 Content，也应设置 Value 供排序使用。Numeric 列进行数值比较。

| 方法 | 说明 |
|---|---|
| `Selectable(bool)` | 是否显示多选控件 |
| `SetRows(...DataRow)` | 替换数据行 |
| `Sort(index int, ascending bool)` | 对允许排序的列排序（从 0 开始） |
| `Selected() []string` | 返回选中的行 ID |
| `SetSelected(ids ...string)` | 程序设置选中行 |
| `OnSelectionChange(func([]string))` | 用户改变选择 |
| `OnSort(func(int, bool))` | 用户改变排序 |

DataGrid 并不自动分页、请求服务端数据或虚拟化；可结合 Pagination，自行按页更新 SetRows。

## List

```go
list := ui.List(
    ui.ListItem{Title: "项目 A", Description: "进行中", Active: true,
        Trailing: ui.Badge("3")},
    ui.ListItem{Title: "项目 B", OnClick: func() {
        ui.Toast("打开项目 B")
    }},
)
list.SetItems(ui.ListItem{Title: "新项目"})
```

ListItem 字段：Title、Description、Icon (IconValue)、Active、OnClick (func())、Trailing (Component)。Icon 支持内置图标、`IconSource` 和 `IconBytes`，见 [图标](basic.md#icon)。

`List(items ...ListItem)` 创建列表；`SetItems(items ...ListItem)` 替换列表。Active 由应用控制，不是自动选择状态。

## Tree

```go
tree := ui.Tree(ui.TreeNode{
    Label: "src", Expanded: true,
    Children: []ui.TreeNode{
        {Label: "main.go", Active: true, OnClick: func() {
            ui.Toast("main.go")
        }},
        {Label: "app.go"},
    },
})
```

TreeNode 字段：Label、Icon (IconValue)、Expanded、Active、Children ([]TreeNode)、OnClick (func())。

构造 `Tree(nodes ...TreeNode)`；通过 `SetNodes(nodes ...TreeNode)` 替换树。Children 可递归嵌套；Expanded 为初始展开状态。

## Accordion

```go
accordion := ui.Accordion(
    ui.AccordionItem{Title: "常规", Content: ui.Text("设置项"), Open: true},
    ui.AccordionItem{Title: "高级", Content: ui.Input("输入配置")},
).Exclusive(true)
accordion.SetOpen(1, true)
```

AccordionItem 具有 Title、Content (Component)、Open (bool)。

| 方法 | 说明 |
|---|---|
| `Accordion(...AccordionItem)` | 创建折叠面板 |
| `SetItems(...AccordionItem)` | 替换面板 |
| `Exclusive(bool)` | 互斥展开 |
| `SetOpen(index int, open bool)` | 程序控制某一项展开（从 0 开始） |

## Tabs

```go
tabs := ui.Tabs(
    ui.Tab{Label: "概览", Content: ui.Text("Overview")},
    ui.Tab{Label: "设置", Content: ui.Input("名称")},
    ui.Tab{Label: "高级", Content: ui.Text("Advanced"), Disabled: true},
).OnChange(func(index int) {
    fmt.Println(index)
})
tabs.SetActive(1)
```

Tab 字段：Label、Content (Component)、Disabled。

| 方法 | 说明 |
|---|---|
| `Tabs(...Tab)` | 创建标签页 |
| `SetTabs(...Tab)` | 替换标签页 |
| `SetActive(index int)` | 切换至指定标签（从 0 开始） |
| `Active() int` | 当前标签索引 |
| `OnChange(func(int))` | 用户切换标签 |

切换时保留原有面板组件及局部状态；不需要为每次切换重新创建内容。

## Breadcrumb

```go
crumb := ui.Breadcrumb(
    ui.Crumb{Label: "首页", OnClick: func() { _ = ui.Navigate("/") }},
    ui.Crumb{Label: "项目"},
)
```

Crumb 字段：Label、OnClick (func())。通过 `SetItems(...Crumb)` 替换路径。组件不自动与 Router 同步。

## Pagination

```go
pages := ui.Pagination(20).
    OnChange(func(page int) {
        fmt.Println("加载第", page, "页")
    })
pages.SetPage(3)
pages.SetTotal(30)
```

| 方法 | 说明 |
|---|---|
| `Pagination(total int)` | 总页数，不是数据项数量 |
| `SetPage(page int)` | 设置当前页（从 1 开始） |
| `Page() int` | 当前页 |
| `SetTotal(total int)` | 修改总页数 |
| `OnChange(func(int))` | 用户翻页 |

程序修改页数不会自动请求数据，应用应自行实现数据加载。

## VirtualList

固定行高的虚拟列表，只挂载可视范围及前后的预加载行。适合大量记录。

```go
list := ui.VirtualList(10000, 36, func(index int) ui.Component {
    return ui.Row(
        ui.Text(fmt.Sprintf("Item %d", index+1)),
        ui.Spacer(),
        ui.Badge("Ready"),
    ).Align(ui.AlignCenter).Padding(8).HeightPx(36)
}).HeightPx(360).Overscan(5).Scrollbar(ui.ScrollbarRounded)

jump := ui.Button("跳到第 5000 项").OnClick(func() {
    list.ScrollTo(4999)
})
ui.Run(ui.Column(jump, list).Gap(12))
```

| 方法 | 说明 |
|---|---|
| `VirtualList(count int, rowHeight float64, factory func(int) Component)` | 条目数、固定行高(px)、行构造函数 |
| `HeightPx(float64)` | 可滚动视口高度，默认 320px |
| `SetCount(int)` / `Count() int` | 修改 / 读取条目数 |
| `SetRowHeight(float64)` | 修改固定行高 |
| `Overscan(rows int)` | 可视范围外额外渲染的行数，默认 3 |
| `SetFactory(func(int) Component)` | 替换行构造函数 |
| `RenderedRange() (first, end int)` | 当前渲染的半开索引区间 |
| `RenderedCount() int` | 已挂载行数 |
| `Refresh()` | 数据改变时重新构造当前行 |
| `RefreshViewport()` | 视口大小改变时重新计算 |
| `ScrollTo(index int)` | 滚动到指定索引，挂载后调用 |

工厂每次应返回新的组件。滚出渲染范围的行会被释放，将持久数据（例如选中状态）保存在 Go 数据模型中，并在工厂创建行时恢复。修改数据后调用 Refresh；无需遍历全部条目。

当前不支持不等高行、自动数据请求或超出浏览器滚动高度限制的无限列表。滚动条参阅 [Scrollbar](scrollbar.md)。
