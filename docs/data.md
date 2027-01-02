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

支持自定义组件单元格、列排序、多选、固定行高虚拟滚动、列宽调整与单元格编辑。

```go
grid := ui.DataGrid(
    ui.DataColumn{Label: "名称", Sortable: true},
    ui.DataColumn{Label: "分数", Sortable: true, Numeric: true},
    ui.DataColumn{Label: "状态"},
).Selectable(true).
    VirtualScroll(36, 320).
    Overscan(4).
    ResizableColumns(true).
    SetColumnWidth(0, 180).
    SetColumnWidth(1, 100).
    EditableColumns(0, 1)

rows := make([]ui.DataRow, 10000)
for i := range rows {
    rows[i] = ui.DataRow{ID: fmt.Sprint(i), Cells: []ui.DataCell{
        {Value: fmt.Sprintf("Item %d", i)},
        {Value: fmt.Sprint(i)},
        {Value: "Ready"},
    }}
}
grid.SetRows(rows...)
grid.OnCellEdit(func(e ui.CellEditEvent) {
    fmt.Println(e.RowID, e.Column, e.OldValue, e.Value)
}).OnColumnResize(func(column int, width float64) {
    fmt.Println(column, width)
})
grid.OnSelectionChange(func(ids []string) {
    fmt.Println(ids)
}).OnSort(func(column int, ascending bool) {
    fmt.Println(column, ascending)
})
grid.Sort(1, false)
grid.SetSelected("1")
grid.ScrollTo(5000)
```

| 数据结构 | 字段 |
|---|---|
| DataColumn | Label: string；Sortable, Numeric: bool |
| DataRow | ID: string；Cells: []DataCell；Selected, Disabled: bool |
| DataCell | Value: string；Content: Component |
| CellEditEvent | RowID: string；Column: int；OldValue, Value: string |

每行使用唯一稳定 ID；即使提供 Content，也应设置 Value 供排序使用。Numeric 使用数字比较，非数字值单独排序。自定义组件只负责自身显示。

| 方法 | 说明 |
|---|---|
| `Selectable(bool)` | 是否显示多选控件 |
| `SetRows(...DataRow)` / `Count()` | 替换 / 获取总行数 |
| `Sort(index int, ascending bool)` | 按可排序列稳定排序（从 0 开始） |
| `Selected() []string` / `SetSelected(ids ...string)` | 获取 / 设置全表选中项 ID |
| `OnSelectionChange(func([]string))` / `OnSort(func(int, bool))` | 用户选择 / 排序事件 |
| `VirtualScroll(rowHeight, viewportHeight float64)` | 启用固定行高虚拟滚动，单位 px，行高至少 24px |
| `Virtual(bool)` | 启用 / 关闭虚拟化 |
| `HeightPx(float64)` / `Overscan(int)` | 设置视口高度 / 可见范围外预渲染行数 |
| `RenderedRange()` / `RenderedCount()` | 当前渲染半开区间 / 行数 |
| `RefreshViewport()` / `ScrollTo(index int)` | 重新计算视口 / 滚动到排序后的显示行 |
| `ResizableColumns(bool)` | 表头拖动列宽；聚焦分隔线后可使用左右方向键 |
| `SetColumnWidth(column int, width float64)` / `ColumnWidth(column int) float64` | 设置 / 获取列宽，范围 48–16384px |
| `OnColumnResize(func(int, float64))` | 用户拖动或按键调整列宽 |
| `Editable(bool)` / `EditableColumns(...int)` | 启用所有 / 指定纯文本列编辑 |
| `Cell(rowID string, column int) (string, bool)` / `SetCell(rowID string, column int, value string)` | 通过稳定 ID 读取 / 更新单元格 |
| `OnCellEdit(func(CellEditEvent))` | 用户提交修改，包含旧值和新值 |

- 双击或按 Enter 开始编辑，Enter 或失焦提交，Escape 取消；IME 组合期间不会用 Enter 提交。编辑中的行离开虚拟窗口、排序或替换数据时取消未提交的编辑。
- 编辑排序列会更新排序位置。程序主动调用 SetCell、SetSelected、Sort 或 SetColumnWidth 不触发用户事件。
- 虚拟化只渲染可见行和预渲染行，选中项和文本保存在 Go 模型中。用户传入的自定义组件仍保留实例及内部状态；这类单元格不自动编辑。
- 列宽调整启用后按固定像素宽度布局，超过视口时横向滚动。虚拟化不包含服务端分页或可变行高；需要分页时可结合 Pagination。
- 完整示例：`go run ./cmd/linear serve ./examples/desktop`。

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
