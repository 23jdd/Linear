# API 签名参考

本页由模块根目录的 Go 源码自动生成；运行 `go run ./cmd/docgen` 更新，`go run ./cmd/docgen -check` 检查是否一致。实际行为、示例和限制见 [组件手册](components.md)。

仅列出导出声明。Widget 的私有状态和 Component 的私有接口方法有意省略；Component 是封闭接口，不是任意空接口，应用可以通过嵌入已有组件进行扩展。底层 dom 类型别名不要求应用导入 dom。除少数纯数据类型外，控件面向 js/wasm。

## animation_wasm.go

源文件：[animation_wasm.go](../animation_wasm.go)

```go
type Easing = dom.Easing

var (
	EaseLinear = dom.EaseLinear
	EaseIn     = dom.EaseIn
	EaseOut    = dom.EaseOut
	EaseInOut  = dom.EaseInOut
)

func CubicBezier(x1, y1, x2, y2 float64) Easing

type TransitionProperty uint8

const (
	TransitionAll TransitionProperty = iota
	TransitionOpacity
	TransitionBackground
	TransitionTextColor
	TransitionWidth
	TransitionHeight
	TransitionTranslate
	TransitionRotate
	TransitionScale
	TransitionRadius
	TransitionClipPath
	TransitionTransform
	TransitionShadow
)

type TransitionRule struct {
	Property        TransitionProperty
	Duration, Delay time.Duration
	Easing          Easing
}

func (w *Widget[T]) Transition(duration time.Duration, properties ...TransitionProperty) T

func (w *Widget[T]) TransitionWith(rules ...TransitionRule) T

func (w *Widget[T]) ClearTransition() T

func (w *Widget[T]) Translate(x, y float64) T

func (w *Widget[T]) Rotate(degrees float64) T

func (w *Widget[T]) Scale(value float64) T

type Keyframe struct {
	// contains filtered or unexported fields
}

func Frame() Keyframe

func (k Keyframe) Offset(value float64) Keyframe

func (k Keyframe) Opacity(value float64) Keyframe

func (k Keyframe) Translate(x, y float64) Keyframe

func (k Keyframe) Rotate(degrees float64) Keyframe

func (k Keyframe) Scale(value float64) Keyframe

func (k Keyframe) Background(value Color) Keyframe

func (k Keyframe) Color(value Color) Keyframe

func (k Keyframe) Width(value Dimension) Keyframe

func (k Keyframe) Height(value Dimension) Keyframe

func (k Keyframe) Radius(px float64) Keyframe

type AnimationFill uint8

const (
	FillNone AnimationFill = iota
	FillForwards
	FillBackwards
	FillBoth
)

type AnimationDirection uint8

const (
	AnimationNormal AnimationDirection = iota
	AnimationReverse
	AnimationAlternate
	AnimationAlternateReverse
)

type AnimationOptions struct {
	Duration, Delay time.Duration
	Easing          Easing
	Iterations      float64
	Fill            AnimationFill
	Direction       AnimationDirection
}

type Animation struct {
	// contains filtered or unexported fields
}

func (w *Widget[T]) Animate(options AnimationOptions, frames ...Keyframe) *Animation

func (a *Animation) Play() *Animation

func (a *Animation) Pause() *Animation

func (a *Animation) Reverse() *Animation

func (a *Animation) Cancel()

func (a *Animation) Finish()

func (a *Animation) State() string

func (a *Animation) Seek(value time.Duration) *Animation
```

## app_wasm.go

源文件：[app_wasm.go](../app_wasm.go)

```go
func CurrentTitle() string

func SetIcon(source string)

func SetIconBytes(format ImageFormat, data []byte)

func CurrentIcon() string
```

## appearance_wasm.go

源文件：[appearance_wasm.go](../appearance_wasm.go)

```go
type Gradient struct {
	// contains filtered or unexported fields
}

type ColorStop = dom.ColorStop

func Stop(color Color) ColorStop

func StopAt(color Color, position DefiniteLength) ColorStop

func LinearGradient(degrees float64, stops ...ColorStop) Gradient

func RadialGradient(stops ...ColorStop) Gradient

func RadialGradientAt(x, y DefiniteLength, stops ...ColorStop) Gradient

func (w *Widget[T]) BackgroundGradient(value Gradient) T

func (w *Widget[T]) ClearGradient() T

type BoxShadow = dom.BoxShadow

func (w *Widget[T]) Shadow(shadows ...BoxShadow) T

func (w *Widget[T]) ClearShadow() T

type WidgetStyle struct {
	// contains filtered or unexported fields
}

func Style() WidgetStyle

func (s WidgetStyle) Background(value Color) WidgetStyle

func (s WidgetStyle) BackgroundGradient(value Gradient) WidgetStyle

func (s WidgetStyle) Color(value Color) WidgetStyle

func (s WidgetStyle) BorderColor(value Color) WidgetStyle

func (s WidgetStyle) Radius(px float64) WidgetStyle

func (s WidgetStyle) Opacity(value float64) WidgetStyle

func (s WidgetStyle) Scale(value float64) WidgetStyle

func (s WidgetStyle) Translate(x, y float64) WidgetStyle

func (s WidgetStyle) Rotate(degrees float64) WidgetStyle

func (s WidgetStyle) Shadow(shadows ...BoxShadow) WidgetStyle

func (w *Widget[T]) HoverStyle(style WidgetStyle) T

func (w *Widget[T]) PressedStyle(style WidgetStyle) T

func (w *Widget[T]) ClearHoverStyle() T

func (w *Widget[T]) ClearPressedStyle() T
```

## basic_wasm.go

源文件：[basic_wasm.go](../basic_wasm.go)

```go
type TextWidget struct{ *Widget[*TextWidget] }

func Text(value string) *TextWidget

func Label(value string) *TextWidget

func Heading(value string) *TextWidget

func (w *TextWidget) SetText(value string) *TextWidget

func (w *TextWidget) Text() string

func (w *TextWidget) Muted() *TextWidget

func (w *TextWidget) For(id string) *TextWidget

type ButtonWidget struct {
	*Widget[*ButtonWidget]
	// contains filtered or unexported fields
}

func Button(text string) *ButtonWidget

func IconButton(name IconValue, label string) *ButtonWidget

func (w *ButtonWidget) SetText(text string) *ButtonWidget

func (w *ButtonWidget) Text() string

func (w *ButtonWidget) Variant(v Variant) *ButtonWidget

func (w *ButtonWidget) Size(v Size) *ButtonWidget

func (w *ButtonWidget) Icon(v IconValue) *ButtonWidget

func (w *ButtonWidget) IconSource(source string) *ButtonWidget

func (w *ButtonWidget) IconBytes(format ImageFormat, data []byte) *ButtonWidget

func (w *ButtonWidget) SetEnabled(v bool) *ButtonWidget

func (w *ButtonWidget) SetLoading(v bool) *ButtonWidget

func (w *ButtonWidget) Submit() *ButtonWidget

func (w *ButtonWidget) Click() *ButtonWidget

type IconWidget struct{ *Widget[*IconWidget] }

func Icon(name IconValue) *IconWidget

func IconSource(source string) IconValue

func IconBytes(format ImageFormat, data []byte) IconValue

type BadgeWidget struct {
	*Widget[*BadgeWidget]
	// contains filtered or unexported fields
}

func Badge(value string) *BadgeWidget

func (w *BadgeWidget) SetText(s string) *BadgeWidget

func (w *BadgeWidget) Tone(t Tone) *BadgeWidget

func (w *BadgeWidget) Dot(v bool) *BadgeWidget

type AvatarWidget struct {
	*Widget[*AvatarWidget]
	// contains filtered or unexported fields
}

func Avatar(name string) *AvatarWidget

func (w *AvatarWidget) SetName(s string) *AvatarWidget

func (w *AvatarWidget) SetImage(url string) *AvatarWidget

func (w *AvatarWidget) Size(v Size) *AvatarWidget

func (w *AvatarWidget) Tone(t Tone) *AvatarWidget

type PlainWidget struct{ *Widget[*PlainWidget] }

func Separator() *PlainWidget

func Skeleton() *PlainWidget

func Kbd(value string) *PlainWidget

func Tooltip(text string, content Component) *PlainWidget

func ThemeToggle() *ButtonWidget

type ProgressWidget struct {
	*Widget[*ProgressWidget]
	// contains filtered or unexported fields
}

func Progress(value int) *ProgressWidget

func (w *ProgressWidget) SetValue(v int) *ProgressWidget

func (w *ProgressWidget) Value() int

func (w *ProgressWidget) Label(s string) *ProgressWidget

func (w *ProgressWidget) Tone(t Tone) *ProgressWidget

type AlertWidget struct {
	*Widget[*AlertWidget]
	// contains filtered or unexported fields
}

func Alert(title, message string) *AlertWidget

func (w *AlertWidget) SetTitle(t string) *AlertWidget

func (w *AlertWidget) SetText(t string) *AlertWidget

func (w *AlertWidget) Tone(t Tone) *AlertWidget

type EmptyWidget struct {
	*Widget[*EmptyWidget]
	// contains filtered or unexported fields
}

func EmptyState(title, description string) *EmptyWidget

func (w *EmptyWidget) SetTitle(v string) *EmptyWidget

func (w *EmptyWidget) SetDescription(v string) *EmptyWidget

func (w *EmptyWidget) Icon(v IconValue) *EmptyWidget

func (w *EmptyWidget) Actions(c ...Component) *EmptyWidget
```

## box_wasm.go

源文件：[box_wasm.go](../box_wasm.go)

```go
type BoxWidget struct {
	*Widget[*BoxWidget]
	// contains filtered or unexported fields
}

func Box(items ...Component) *BoxWidget

func (w *BoxWidget) Add(items ...Component) *BoxWidget

func (w *BoxWidget) SetChildren(items ...Component) *BoxWidget

func (w *BoxWidget) Clear() *BoxWidget

func (w *BoxWidget) Clip(enabled bool) *BoxWidget

func (w *BoxWidget) IsClipped() bool

func (w *BoxWidget) Border(width float64, color Color) *BoxWidget

func (w *BoxWidget) BorderWidth(px float64) *BoxWidget

func (w *BoxWidget) BorderColor(value Color) *BoxWidget

func (w *BoxWidget) BorderDashed() *BoxWidget

func (w *BoxWidget) BorderSolid() *BoxWidget

func (w *BoxWidget) BorderDotted() *BoxWidget

func (w *BoxWidget) BorderCollapse() *BoxWidget

func (w *BoxWidget) BorderSeparate() *BoxWidget

func (w *BoxWidget) BorderLeft(px float64) *BoxWidget

func (w *BoxWidget) BorderRight(px float64) *BoxWidget

func (w *BoxWidget) BorderBottom(px float64) *BoxWidget

func (w *BoxWidget) BorderTop(px float64) *BoxWidget

func (w *BoxWidget) BorderLeftColor(value Color) *BoxWidget

func (w *BoxWidget) BorderRightColor(value Color) *BoxWidget

func (w *BoxWidget) BorderBottomColor(value Color) *BoxWidget

func (w *BoxWidget) BorderTopColor(value Color) *BoxWidget
```

## calendar_wasm.go

源文件：[calendar_wasm.go](../calendar_wasm.go)

```go
type CalendarWidget struct {
	*Widget[*CalendarWidget]
	// contains filtered or unexported fields
}

func Calendar() *CalendarWidget

func (w *CalendarWidget) SetValue(date time.Time) *CalendarWidget

func (w *CalendarWidget) Value() time.Time

func (w *CalendarWidget) SetMonth(date time.Time) *CalendarWidget

func (w *CalendarWidget) Month() time.Time

func (w *CalendarWidget) WeekStart(day time.Weekday) *CalendarWidget

func (w *CalendarWidget) DateRange(minimum, maximum time.Time) *CalendarWidget

func (w *CalendarWidget) OnChange(fn func(time.Time)) *CalendarWidget

func (w *CalendarWidget) OnMonthChanged(fn func(time.Time)) *CalendarWidget

func (w *CalendarWidget) PreviousMonth() *CalendarWidget

func (w *CalendarWidget) NextMonth() *CalendarWidget
```

## canvas_wasm.go

源文件：[canvas_wasm.go](../canvas_wasm.go)

```go
type CanvasWidget struct {
	*Widget[*CanvasWidget]
	// contains filtered or unexported fields
}

func Canvas(width, height int) *CanvasWidget

func (w *CanvasWidget) Resize(width, height int) *CanvasWidget

func (w *CanvasWidget) CanvasSize() (int, int)

func (w *CanvasWidget) Draw(fn func(*Painter)) *CanvasWidget

func (w *CanvasWidget) Clear() *CanvasWidget

func (w *CanvasWidget) CanvasPoint(viewportX, viewportY float64) (float64, float64)

type LineCap uint8

const (
	CapButt LineCap = iota
	CapRound
	CapSquare
)

type LineJoin uint8

const (
	JoinMiter LineJoin = iota
	JoinRound
	JoinBevel
)

type CanvasBaseline uint8

const (
	BaselineAlphabetic CanvasBaseline = iota
	BaselineTop
	BaselineMiddle
	BaselineBottom
)

type Painter struct {
	// contains filtered or unexported fields
}

func (p *Painter) FillColor(c Color) *Painter

func (p *Painter) StrokeColor(c Color) *Painter

func (p *Painter) LineWidth(v float64) *Painter

func (p *Painter) Opacity(v float64) *Painter

func (p *Painter) LineCap(v LineCap) *Painter

func (p *Painter) LineJoin(v LineJoin) *Painter

func (p *Painter) Clear() *Painter

func (p *Painter) ClearRect(x, y, w, h float64) *Painter

func (p *Painter) FillRect(x, y, w, h float64) *Painter

func (p *Painter) StrokeRect(x, y, w, h float64) *Painter

func (p *Painter) BeginPath() *Painter

func (p *Painter) ClosePath() *Painter

func (p *Painter) MoveTo(x, y float64) *Painter

func (p *Painter) LineTo(x, y float64) *Painter

func (p *Painter) QuadTo(cx, cy, x, y float64) *Painter

func (p *Painter) CubicTo(cx1, cy1, cx2, cy2, x, y float64) *Painter

func (p *Painter) Arc(x, y, r, start, end float64, counterclockwise bool) *Painter

func (p *Painter) Rect(x, y, w, h float64) *Painter

func (p *Painter) RoundRect(x, y, w, h, r float64) *Painter

func (p *Painter) Circle(x, y, r float64) *Painter

func (p *Painter) Fill() *Painter

func (p *Painter) Stroke() *Painter

func (p *Painter) Clip() *Painter

func (p *Painter) Save() *Painter

func (p *Painter) Restore() *Painter

func (p *Painter) Translate(x, y float64) *Painter

func (p *Painter) Rotate(radians float64) *Painter

func (p *Painter) Scale(x, y float64) *Painter

func (p *Painter) ResetTransform() *Painter

func (p *Painter) Font(size float64, weight FontWeight, family string) *Painter

func (p *Painter) TextAlign(v TextAlignment) *Painter

func (p *Painter) Baseline(v CanvasBaseline) *Painter

func (p *Painter) FillText(text string, x, y float64) *Painter

func (p *Painter) StrokeText(text string, x, y float64) *Painter

func (p *Painter) MeasureText(text string) float64

func (p *Painter) DrawImage(image *ImageWidget, x, y, w, h float64) *Painter
```

## carousel_wasm.go

源文件：[carousel_wasm.go](../carousel_wasm.go)

```go
type CarouselWidget struct {
	*Widget[*CarouselWidget]
	// contains filtered or unexported fields
}

func Carousel(items ...Component) *CarouselWidget

func (w *CarouselWidget) SetItems(items ...Component) *CarouselWidget

func (w *CarouselWidget) SetIndex(i int) *CarouselWidget

func (w *CarouselWidget) Index() int

func (w *CarouselWidget) Count() int

func (w *CarouselWidget) Loop(v bool) *CarouselWidget

func (w *CarouselWidget) Next() *CarouselWidget

func (w *CarouselWidget) Previous() *CarouselWidget

func (w *CarouselWidget) OnChange(fn func(int)) *CarouselWidget

func (w *CarouselWidget) Add(items ...Component) *CarouselWidget

func (w *CarouselWidget) Clear() *CarouselWidget
```

## chart.go

源文件：[chart.go](../chart.go)

```go
type ChartKind string

const (
	ChartLine    ChartKind = "line"
	ChartArea    ChartKind = "area"
	ChartBar     ChartKind = "bar"
	ChartScatter ChartKind = "scatter"
	ChartPie     ChartKind = "pie"
	ChartDonut   ChartKind = "donut"
)

type ChartPoint struct{ X, Y float64 }

type ChartSeries struct {
	Name, Color string
	Values      []float64
	Points      []ChartPoint
}

type ChartSlice struct {
	Label string
	Value float64
	Color string
}

type ChartProps struct {
	Kind                           ChartKind
	Title, Description             string
	Labels                         []string
	Series                         []ChartSeries
	Slices                         []ChartSlice
	Width, Height                  int
	Unit, XUnit, XLabel, YLabel    string
	HideLegend, HideGrid, ShowData bool
}
```

## chart_wasm.go

源文件：[chart_wasm.go](../chart_wasm.go)

```go
type ChartWidget struct {
	*Widget[*ChartWidget]
	// contains filtered or unexported fields
}

func Chart(kind ChartKind) *ChartWidget

func (w *ChartWidget) SetData(p ChartProps) *ChartWidget

func (w *ChartWidget) SetKind(v ChartKind) *ChartWidget

func (w *ChartWidget) SetTitle(v string) *ChartWidget

func (w *ChartWidget) SetDescription(v string) *ChartWidget

func (w *ChartWidget) SetLabels(v ...string) *ChartWidget

func (w *ChartWidget) SetSeries(v ...ChartSeries) *ChartWidget

func (w *ChartWidget) SetSlices(v ...ChartSlice) *ChartWidget

func (w *ChartWidget) Viewport(width, height int) *ChartWidget

func (w *ChartWidget) Axes(x, y string) *ChartWidget

func (w *ChartWidget) Units(x, y string) *ChartWidget

func (w *ChartWidget) ShowLegend(v bool) *ChartWidget

func (w *ChartWidget) ShowGrid(v bool) *ChartWidget

func (w *ChartWidget) ShowData(v bool) *ChartWidget

func (w *ChartWidget) MarkCount() int

func (w *ChartWidget) SetSeriesValue(series, index int, value float64) *ChartWidget

func (w *ChartWidget) ViewportSize() string
```

## clip_wasm.go

源文件：[clip_wasm.go](../clip_wasm.go)

```go
type ClipShape struct {
	// contains filtered or unexported fields
}

type ClipPoint = dom.ClipPoint

func CircleClip(radius, x, y DefiniteLength) ClipShape

func EllipseClip(rx, ry, x, y DefiniteLength) ClipShape

func InsetClip(top, right, bottom, left DefiniteLength) ClipShape

func PolygonClip(points ...ClipPoint) ClipShape

func (w *Widget[T]) ClipPath(shape ClipShape) T

func (w *Widget[T]) ClearClipPath() T
```

## clipboard_wasm.go

源文件：[clipboard_wasm.go](../clipboard_wasm.go)

```go
var Clipboard ClipboardService

type ClipboardService struct{}

func (ClipboardService) Supported() bool

func (ClipboardService) WriteText(text string, done ...func(error))

func (ClipboardService) ReadText(success func(string), failure ...func(error))
```

## command_wasm.go

源文件：[command_wasm.go](../command_wasm.go)

```go
type KeyChord struct {
	Key                    string
	Ctrl, Shift, Alt, Meta bool
}

func CtrlKey(key string) KeyChord

func (k KeyChord) String() string

type ShortcutBinding struct {
	// contains filtered or unexported fields
}

func Shortcut(chord KeyChord, fn func()) *ShortcutBinding

func (b *ShortcutBinding) SetEnabled(v bool) *ShortcutBinding

func (b *ShortcutBinding) AllowInText(v bool) *ShortcutBinding

func (b *ShortcutBinding) AllowRepeat(v bool) *ShortcutBinding

func (b *ShortcutBinding) Close()

type ActionCommand struct {
	// contains filtered or unexported fields
}

func Command(label string) *ActionCommand

func (c *ActionCommand) SetText(label string) *ActionCommand

func (c *ActionCommand) Text() string

func (c *ActionCommand) Icon(icon IconValue) *ActionCommand

func (c *ActionCommand) OnExecute(fn func()) *ActionCommand

func (c *ActionCommand) SetEnabled(v bool) *ActionCommand

func (c *ActionCommand) Enabled() bool

func (c *ActionCommand) Shortcut(chord KeyChord) *ActionCommand

func (c *ActionCommand) AllowShortcutInText(v bool) *ActionCommand

func (c *ActionCommand) Execute() bool

func (c *ActionCommand) MenuItem() MenuItem

func (c *ActionCommand) Close()

func (w *ButtonWidget) Command(c *ActionCommand) *ButtonWidget
```

## core_wasm.go

源文件：[core_wasm.go](../core_wasm.go)

```go
type Component interface {
	// contains filtered or unexported methods
}

type Dimension = dom.Dimension

type Length = dom.Length

type DefiniteLength = dom.DefiniteLength

type Color = dom.Color

type Percentage = dom.Percentage

func Px(v float64) Length

func Rem(v float64) Length

func Vh(v float64) Length

func Vw(v float64) Length

func Percent(v float64) Percentage

func Auto() Dimension

func RGB(v uint32) Color

func RGBA(v uint32) Color

type KeyEvent struct {
	Key, Code              string
	Ctrl, Shift, Alt, Meta bool
	Repeat, Composing      bool
	// contains filtered or unexported fields
}

type MouseEvent struct {
	X, Y                   float64
	Button                 int
	LocalX, LocalY         float64
	Buttons                int
	Ctrl, Shift, Alt, Meta bool
	// contains filtered or unexported fields
}

type Widget[T any] struct {
	// contains filtered or unexported fields
}

func (w *Widget[T]) ID(value string) T

func (w *Widget[T]) SetVisible(value bool) T

func (w *Widget[T]) IsVisible() bool

func (w *Widget[T]) Width(value Dimension) T

func (w *Widget[T]) Height(value Dimension) T

func (w *Widget[T]) WidthPx(value float64) T

func (w *Widget[T]) HeightPx(value float64) T

func (w *Widget[T]) MinWidth(value DefiniteLength) T

func (w *Widget[T]) MaxWidth(value DefiniteLength) T

func (w *Widget[T]) MinHeight(value DefiniteLength) T

func (w *Widget[T]) MaxHeight(value DefiniteLength) T

func (w *Widget[T]) FillWidth() T

func (w *Widget[T]) FillHeight() T

func (w *Widget[T]) Padding(px float64) T

func (w *Widget[T]) Margin(px float64) T

func (w *Widget[T]) Grow(value float64) T

func (w *Widget[T]) Shrink(value float64) T

func (w *Widget[T]) Basis(value Dimension) T

func (w *Widget[T]) Background(value Color) T

func (w *Widget[T]) Color(value Color) T

func (w *Widget[T]) FontSize(px float64) T

func (w *Widget[T]) Bold() T

func (w *Widget[T]) Radius(px float64) T

func (w *Widget[T]) PaddingLeft(px float64) T

func (w *Widget[T]) PaddingRight(px float64) T

func (w *Widget[T]) PaddingBottom(px float64) T

func (w *Widget[T]) PaddingTop(px float64) T

func (w *Widget[T]) MarginLeft(px float64) T

func (w *Widget[T]) MarginRight(px float64) T

func (w *Widget[T]) MarginBottom(px float64) T

func (w *Widget[T]) MarginTop(px float64) T

func (w *Widget[T]) At(x, y float64) T

func (w *Widget[T]) InFlow() T

func (w *Widget[T]) ZIndex(value int) T

func (w *Widget[T]) Opacity(value float64) T

func (w *Widget[T]) PointerCursor(enabled bool) T

func (w *Widget[T]) AlignSelf(a Alignment) T

func (w *Widget[T]) Focus() T

func (w *Widget[T]) Remove()

func (w *Widget[T]) Detach() T

func (w *Widget[T]) Dispose()

func (w *Widget[T]) OnClick(fn func()) T

func (w *Widget[T]) OnDoubleClick(fn func()) T

func (w *Widget[T]) OnKeyDown(fn func(KeyEvent)) T

func (w *Widget[T]) OnMouseDown(fn func(MouseEvent)) T

func (w *Widget[T]) OnMouseUp(fn func(MouseEvent)) T

func (w *Widget[T]) OnMouseEnter(fn func()) T

func (w *Widget[T]) OnMouseLeave(fn func()) T

func SetTheme(value Theme)

func CurrentTheme() Theme

func ToggleTheme()

func SetTitle(title string)

func Mount(root Component)

func Run(root Component)
```

## data_wasm.go

源文件：[data_wasm.go](../data_wasm.go)

```go
type TableWidget struct {
	*Widget[*TableWidget]
	// contains filtered or unexported fields
}

func Table(headers ...string) *TableWidget

func (w *TableWidget) SetHeaders(headers ...string) *TableWidget

func (w *TableWidget) SetRows(rows ...[]string) *TableWidget

func (w *TableWidget) AddRow(cells ...string) *TableWidget

func (w *TableWidget) Caption(s string) *TableWidget

type ListItem struct {
	Title, Description string
	Icon               IconValue
	Active             bool
	OnClick            func()
	Trailing           Component
}

type ListWidget struct{ *Widget[*ListWidget] }

func List(items ...ListItem) *ListWidget

func (w *ListWidget) SetItems(items ...ListItem) *ListWidget

type TreeNode struct {
	Label            string
	Icon             IconValue
	Expanded, Active bool
	Children         []TreeNode
	OnClick          func()
}

type TreeWidget struct{ *Widget[*TreeWidget] }

func Tree(nodes ...TreeNode) *TreeWidget

func (w *TreeWidget) SetNodes(nodes ...TreeNode) *TreeWidget

type AccordionItem struct {
	Title   string
	Content Component
	Open    bool
}

type AccordionWidget struct {
	*Widget[*AccordionWidget]
	// contains filtered or unexported fields
}

func Accordion(items ...AccordionItem) *AccordionWidget

func (w *AccordionWidget) SetItems(items ...AccordionItem) *AccordionWidget

func (w *AccordionWidget) Exclusive(v bool) *AccordionWidget

func (w *AccordionWidget) SetOpen(index int, v bool) *AccordionWidget

type Tab struct {
	Label    string
	Content  Component
	Disabled bool
}

type TabsWidget struct {
	*Widget[*TabsWidget]
	// contains filtered or unexported fields
}

func Tabs(tabs ...Tab) *TabsWidget

func (w *TabsWidget) SetTabs(tabs ...Tab) *TabsWidget

func (w *TabsWidget) SetActive(i int) *TabsWidget

func (w *TabsWidget) Active() int

func (w *TabsWidget) OnChange(fn func(int)) *TabsWidget

type Crumb struct {
	Label   string
	OnClick func()
}

type BreadcrumbWidget struct{ *Widget[*BreadcrumbWidget] }

func Breadcrumb(items ...Crumb) *BreadcrumbWidget

func (w *BreadcrumbWidget) SetItems(items ...Crumb) *BreadcrumbWidget

type PaginationWidget struct {
	*Widget[*PaginationWidget]
	// contains filtered or unexported fields
}

func Pagination(total int) *PaginationWidget

func (w *PaginationWidget) SetPage(v int) *PaginationWidget

func (w *PaginationWidget) Page() int

func (w *PaginationWidget) SetTotal(v int) *PaginationWidget

func (w *PaginationWidget) OnChange(fn func(int)) *PaginationWidget
```

## datagrid_wasm.go

源文件：[datagrid_wasm.go](../datagrid_wasm.go)

```go
type DataColumn struct {
	Label             string
	Sortable, Numeric bool
}

type DataCell struct {
	Value   string
	Content Component
}

type DataRow struct {
	ID                 string
	Cells              []DataCell
	Selected, Disabled bool
}

type CellEditEvent struct {
	RowID           string
	Column          int
	OldValue, Value string
}

type DataGridWidget struct {
	*Widget[*DataGridWidget]
	// contains filtered or unexported fields
}

func DataGrid(columns ...DataColumn) *DataGridWidget

func (w *DataGridWidget) Selectable(v bool) *DataGridWidget

func (w *DataGridWidget) VirtualScroll(rowHeight, viewportHeight float64) *DataGridWidget

func (w *DataGridWidget) Virtual(v bool) *DataGridWidget

func (w *DataGridWidget) HeightPx(height float64) *DataGridWidget

func (w *DataGridWidget) Overscan(rows int) *DataGridWidget

func (w *DataGridWidget) RenderedRange() (first, end int)

func (w *DataGridWidget) RenderedCount() int

func (w *DataGridWidget) Count() int

func (w *DataGridWidget) RefreshViewport() *DataGridWidget

func (w *DataGridWidget) ScrollTo(index int) *DataGridWidget

func (w *DataGridWidget) SetRows(rows ...DataRow) *DataGridWidget

func (w *DataGridWidget) Sort(index int, ascending bool) *DataGridWidget

func (w *DataGridWidget) Selected() []string

func (w *DataGridWidget) SetSelected(ids ...string) *DataGridWidget

func (w *DataGridWidget) OnSelectionChange(fn func([]string)) *DataGridWidget

func (w *DataGridWidget) OnSort(fn func(int, bool)) *DataGridWidget

func (w *DataGridWidget) ResizableColumns(v bool) *DataGridWidget

func (w *DataGridWidget) SetColumnWidth(column int, width float64) *DataGridWidget

func (w *DataGridWidget) ColumnWidth(column int) float64

func (w *DataGridWidget) OnColumnResize(fn func(int, float64)) *DataGridWidget

func (w *DataGridWidget) Editable(v bool) *DataGridWidget

func (w *DataGridWidget) EditableColumns(columns ...int) *DataGridWidget

func (w *DataGridWidget) SetCell(rowID string, column int, value string) *DataGridWidget

func (w *DataGridWidget) Cell(rowID string, column int) (string, bool)

func (w *DataGridWidget) OnCellEdit(fn func(CellEditEvent)) *DataGridWidget
```

## desktop_controls_wasm.go

源文件：[desktop_controls_wasm.go](../desktop_controls_wasm.go)

```go
type ColorPickerWidget struct {
	*Widget[*ColorPickerWidget]
	// contains filtered or unexported fields
}

func ColorPicker(label string) *ColorPickerWidget

func (w *ColorPickerWidget) SetValue(value Color) *ColorPickerWidget

func (w *ColorPickerWidget) SetRGB(value uint32) *ColorPickerWidget

func (w *ColorPickerWidget) Value() Color

func (w *ColorPickerWidget) RGB() uint32

func (w *ColorPickerWidget) OnInput(fn func(Color)) *ColorPickerWidget

func (w *ColorPickerWidget) OnChange(fn func(Color)) *ColorPickerWidget

func (w *ColorPickerWidget) SetEnabled(v bool) *ColorPickerWidget

type NumberSliderWidget struct {
	*Widget[*NumberSliderWidget]
	// contains filtered or unexported fields
}

func NumberSlider(label string) *NumberSliderWidget

func (w *NumberSliderWidget) Range(lo, hi float64) *NumberSliderWidget

func (w *NumberSliderWidget) Step(v float64) *NumberSliderWidget

func (w *NumberSliderWidget) DragPixels(v float64) *NumberSliderWidget

func (w *NumberSliderWidget) SetValue(v float64) *NumberSliderWidget

func (w *NumberSliderWidget) Value() float64

func (w *NumberSliderWidget) OnChange(fn func(float64)) *NumberSliderWidget

func (w *NumberSliderWidget) SetEnabled(v bool) *NumberSliderWidget
```

## desktop_wasm.go

源文件：[desktop_wasm.go](../desktop_wasm.go)

```go
type MenuGroup struct {
	Label string
	Items []MenuItem
}

type MenuBarWidget struct{ *Widget[*MenuBarWidget] }

func MenuBar(groups ...MenuGroup) *MenuBarWidget

func (w *MenuBarWidget) SetMenus(groups ...MenuGroup) *MenuBarWidget

func ToolBar(items ...Component) *LayoutWidget

func StatusBar(items ...Component) *LayoutWidget

type SplitButtonWidget struct {
	*Widget[*SplitButtonWidget]
	// contains filtered or unexported fields
}

func SplitButton(label string, items ...MenuItem) *SplitButtonWidget

func (w *SplitButtonWidget) OnClick(fn func()) *SplitButtonWidget

func (w *SplitButtonWidget) Command(c *ActionCommand) *SplitButtonWidget

func (w *SplitButtonWidget) SetText(label string) *SplitButtonWidget

func (w *SplitButtonWidget) Icon(icon IconValue) *SplitButtonWidget

func (w *SplitButtonWidget) SetItems(items ...MenuItem) *SplitButtonWidget

func (w *SplitButtonWidget) Variant(v Variant) *SplitButtonWidget

func (w *SplitButtonWidget) Size(v Size) *SplitButtonWidget

func (w *SplitButtonWidget) SetEnabled(v bool) *SplitButtonWidget

func (w *SplitButtonWidget) Open() *SplitButtonWidget

func (w *SplitButtonWidget) Close() *SplitButtonWidget

type PropertyItem struct {
	Name   string
	Editor Component
}

type PropertyGridWidget struct {
	*Widget[*PropertyGridWidget]
	// contains filtered or unexported fields
}

func PropertyGrid(items ...PropertyItem) *PropertyGridWidget

func (w *PropertyGridWidget) SetItems(items ...PropertyItem) *PropertyGridWidget

func (w *PropertyGridWidget) Add(items ...PropertyItem) *PropertyGridWidget

func (w *PropertyGridWidget) Clear() *PropertyGridWidget

func (w *PropertyGridWidget) LabelWidth(px float64) *PropertyGridWidget

type TimelineItem struct {
	Title, Time, Description string
	Icon                     IconValue
	Tone                     Tone
}

type TimelineWidget struct {
	*Widget[*TimelineWidget]
	// contains filtered or unexported fields
}

func Timeline(items ...TimelineItem) *TimelineWidget

func (w *TimelineWidget) SetItems(items ...TimelineItem) *TimelineWidget

func (w *TimelineWidget) Add(items ...TimelineItem) *TimelineWidget

func (w *TimelineWidget) Clear() *TimelineWidget
```

## dock_wasm.go

源文件：[dock_wasm.go](../dock_wasm.go)

```go
type DockRegion string

const (
	DockLeft   DockRegion = "left"
	DockRight  DockRegion = "right"
	DockTop    DockRegion = "top"
	DockBottom DockRegion = "bottom"
	DockCenter DockRegion = "center"
)

type DockPanelWidget struct {
	*Widget[*DockPanelWidget]
	// contains filtered or unexported fields
}

func DockPanel(title string, content Component) *DockPanelWidget

func (p *DockPanelWidget) Key(id string) *DockPanelWidget

func (p *DockPanelWidget) Closable(v bool) *DockPanelWidget

func (p *DockPanelWidget) PanelKey() string

type DockPanelState struct {
	ID     string     `json:"id"`
	Region DockRegion `json:"region"`
	Closed bool       `json:"closed"`
}

type DockLayoutState struct {
	Panels []DockPanelState       `json:"panels"`
	Active map[DockRegion]string  `json:"active"`
	Sizes  map[DockRegion]float64 `json:"sizes"`
}

type DockLayoutWidget struct {
	*Widget[*DockLayoutWidget]
	// contains filtered or unexported fields
}

func DockLayout() *DockLayoutWidget

func (w *DockLayoutWidget) Left(items ...Component) *DockLayoutWidget

func (w *DockLayoutWidget) Right(items ...Component) *DockLayoutWidget

func (w *DockLayoutWidget) Top(items ...Component) *DockLayoutWidget

func (w *DockLayoutWidget) Bottom(items ...Component) *DockLayoutWidget

func (w *DockLayoutWidget) Center(items ...Component) *DockLayoutWidget

func (w *DockLayoutWidget) Select(id string) *DockLayoutWidget

func (w *DockLayoutWidget) Active(region DockRegion) string

func (w *DockLayoutWidget) MovePanel(id string, region DockRegion) *DockLayoutWidget

func (w *DockLayoutWidget) ClosePanel(id string) *DockLayoutWidget

func (w *DockLayoutWidget) OpenPanel(id string) *DockLayoutWidget

func (w *DockLayoutWidget) PanelRegion(id string) (region DockRegion, open bool)

func (w *DockLayoutWidget) SetRegionSize(region DockRegion, pixels float64) *DockLayoutWidget

func (w *DockLayoutWidget) RegionSize(region DockRegion) float64

func (w *DockLayoutWidget) OnLayoutChange(fn func(DockLayoutState)) *DockLayoutWidget

func (w *DockLayoutWidget) SaveLayout() DockLayoutState

func (w *DockLayoutWidget) RestoreLayout(state DockLayoutState) *DockLayoutWidget
```

## edit_wasm.go

源文件：[edit_wasm.go](../edit_wasm.go)

```go
type InputEvent struct {
	Text                         string
	UpdateStart, UpdateEnd       int
	SelectionStart, SelectionEnd int
	IsComposing                  bool
}

type TextFormat struct {
	RangeStart, RangeEnd               int
	UnderlineStyle, UnderlineThickness string
}

type CharacterBoundsEvent struct{ RangeStart, RangeEnd int }

func EditContextSupported() bool

func (w *BoxWidget) Edit() *BoxWidget

func (w *BoxWidget) StopEdit() *BoxWidget

func (w *BoxWidget) OnInput(fn func(InputEvent)) *BoxWidget

func (w *BoxWidget) OnCompositionStart(fn func()) *BoxWidget

func (w *BoxWidget) OnCompositionEnd(fn func()) *BoxWidget

func (w *BoxWidget) OnTextFormatUpdate(fn func([]TextFormat)) *BoxWidget

func (w *BoxWidget) OnCharacterBoundsUpdate(fn func(CharacterBoundsEvent)) *BoxWidget

func (w *BoxWidget) Focus() *BoxWidget

func (w *BoxWidget) Blur() *BoxWidget

func (w *BoxWidget) UpdateText(start, end int, text string) *BoxWidget

func (w *BoxWidget) UpdateSelection(start, end int) *BoxWidget

func (w *BoxWidget) UpdateControlBounds(rect Rect) *BoxWidget

func (w *BoxWidget) UpdateSelectionBounds(rect Rect) *BoxWidget

func (w *BoxWidget) UpdateCharacterBounds(start int, rects []Rect) *BoxWidget
```

## file_dialog_wasm.go

源文件：[file_dialog_wasm.go](../file_dialog_wasm.go)

```go
type FileDialogOptions struct {
	Multiple bool
	Accept   []string
	OnCancel func()
	OnError  func(error)
}

type DirectoryDialogOptions struct {
	OnCancel func()
	OnError  func(error)
}

type Directory struct {
	Name  string
	Files []File
}

func (e pickerFailure) Error() string

func OpenFileDialog(options FileDialogOptions, selected func([]File))

func OpenDirectoryDialog(options DirectoryDialogOptions, selected func(Directory))

func (w *Widget[T]) OnDropFiles(fn func([]File)) T
```

## forms_wasm.go

源文件：[forms_wasm.go](../forms_wasm.go)

```go
type FieldWidget struct {
	*Widget[*FieldWidget]
	// contains filtered or unexported fields
}

func Input(label string) *FieldWidget

func Textbox(label string) *FieldWidget

func Textarea(label string) *FieldWidget

func DatePicker(label string) *FieldWidget

func NumberInput(label string) *FieldWidget

func (w *FieldWidget) SetValue(s string) *FieldWidget

func (w *FieldWidget) Value() string

func (w *FieldWidget) SetNumber(v float64) *FieldWidget

func (w *FieldWidget) Number() (float64, error)

func (w *FieldWidget) SetLabel(s string) *FieldWidget

func (w *FieldWidget) Name(s string) *FieldWidget

func (w *FieldWidget) ID(s string) *FieldWidget

func (w *FieldWidget) Type(t InputType) *FieldWidget

func (w *FieldWidget) Placeholder(s string) *FieldWidget

func (w *FieldWidget) Required(v bool) *FieldWidget

func (w *FieldWidget) ReadOnly(v bool) *FieldWidget

func (w *FieldWidget) SetEnabled(v bool) *FieldWidget

func (w *FieldWidget) Rows(n int) *FieldWidget

func (w *FieldWidget) Range(minimum, maximum float64) *FieldWidget

func (w *FieldWidget) Step(v float64) *FieldWidget

func (w *FieldWidget) DateRange(minimum, maximum string) *FieldWidget

func (w *FieldWidget) Hint(s string) *FieldWidget

func (w *FieldWidget) SetError(s string) *FieldWidget

func (w *FieldWidget) Focus() *FieldWidget

func (w *FieldWidget) OnInput(fn func(string)) *FieldWidget

func (w *FieldWidget) OnChange(fn func(string)) *FieldWidget

func (w *FieldWidget) OnKeyDown(fn func(KeyEvent)) *FieldWidget

type Option struct {
	Value, Label string
	Disabled     bool
}

type SelectWidget struct {
	*Widget[*SelectWidget]
	// contains filtered or unexported fields
}

func Select(label string, options ...Option) *SelectWidget

func Combobox(label string, options ...Option) *SelectWidget

func ComboBox(label string, options ...Option) *SelectWidget

func (w *SelectWidget) SetOptions(options ...Option) *SelectWidget

func (w *SelectWidget) SetValue(v string) *SelectWidget

func (w *SelectWidget) Value() string

func (w *SelectWidget) Name(v string) *SelectWidget

func (w *SelectWidget) Placeholder(v string) *SelectWidget

func (w *SelectWidget) SetEnabled(v bool) *SelectWidget

func (w *SelectWidget) Required(v bool) *SelectWidget

func (w *SelectWidget) OnChange(fn func(string)) *SelectWidget

func (w *SelectWidget) OnInput(fn func(string)) *SelectWidget

type ChoiceWidget struct {
	*Widget[*ChoiceWidget]
	// contains filtered or unexported fields
}

func Checkbox(label string) *ChoiceWidget

func CheckBox(label string) *ChoiceWidget

func Radio(label string) *ChoiceWidget

func Switch(label string) *ChoiceWidget

func (w *ChoiceWidget) SetText(s string) *ChoiceWidget

func (w *ChoiceWidget) Description(s string) *ChoiceWidget

func (w *ChoiceWidget) Name(s string) *ChoiceWidget

func (w *ChoiceWidget) SetValue(s string) *ChoiceWidget

func (w *ChoiceWidget) Value() string

func (w *ChoiceWidget) SetChecked(v bool) *ChoiceWidget

func (w *ChoiceWidget) IsChecked() bool

func (w *ChoiceWidget) SetEnabled(v bool) *ChoiceWidget

func (w *ChoiceWidget) Required(v bool) *ChoiceWidget

func (w *ChoiceWidget) OnChange(fn func(bool)) *ChoiceWidget

type RadioGroupWidget struct {
	*Widget[*RadioGroupWidget]
	// contains filtered or unexported fields
}

func RadioGroup(label string, options ...Option) *RadioGroupWidget

func (w *RadioGroupWidget) SetOptions(options ...Option) *RadioGroupWidget

func (w *RadioGroupWidget) Name(s string) *RadioGroupWidget

func (w *RadioGroupWidget) SetValue(s string) *RadioGroupWidget

func (w *RadioGroupWidget) Value() string

func (w *RadioGroupWidget) OnChange(fn func(string)) *RadioGroupWidget

type SliderWidget struct {
	*Widget[*SliderWidget]
	// contains filtered or unexported fields
}

func Slider(label string) *SliderWidget

func (w *SliderWidget) Color(value Color) *SliderWidget

func (w *SliderWidget) ClearColor() *SliderWidget

func (w *SliderWidget) AccentColor(value Color) *SliderWidget

func (w *SliderWidget) ClearAccentColor() *SliderWidget

func (w *SliderWidget) Range(lo, hi float64) *SliderWidget

func (w *SliderWidget) Step(v float64) *SliderWidget

func (w *SliderWidget) SetValue(v float64) *SliderWidget

func (w *SliderWidget) Value() float64

func (w *SliderWidget) Name(s string) *SliderWidget

func (w *SliderWidget) SetEnabled(v bool) *SliderWidget

func (w *SliderWidget) OnChange(fn func(float64)) *SliderWidget

type File struct {
	Name, Type string
	Size       int64

	RelativePath string
	// contains filtered or unexported fields
}

func (f File) JSValue() js.Value

func (f File) Read(fn func([]byte, error))

type FileWidget struct {
	*Widget[*FileWidget]
	// contains filtered or unexported fields
}

func FileUpload(label string) *FileWidget

func (w *FileWidget) Accept(types ...string) *FileWidget

func (w *FileWidget) Multiple(v bool) *FileWidget

func (w *FileWidget) Name(s string) *FileWidget

func (w *FileWidget) Required(v bool) *FileWidget

func (w *FileWidget) SetEnabled(v bool) *FileWidget

func (w *FileWidget) Clear() *FileWidget

func (w *FileWidget) Files() []File

func (w *FileWidget) OnChange(fn func([]File)) *FileWidget

type FormValues struct {
	Values map[string][]string
	Files  map[string][]File
}

func (v FormValues) Get(name string) string

type FormWidget struct{ *Widget[*FormWidget] }

func Form(items ...Component) *FormWidget

func (w *FormWidget) Add(items ...Component) *FormWidget

func (w *FormWidget) SetChildren(items ...Component) *FormWidget

func (w *FormWidget) Values() FormValues

func (w *FormWidget) OnSubmit(fn func(FormValues)) *FormWidget

func (w *FormWidget) Reset() *FormWidget
```

## geometry_wasm.go

源文件：[geometry_wasm.go](../geometry_wasm.go)

```go
type Rect struct {
	X, Y          float64
	Width, Height float64
}

type LayoutSize struct{ Width, Height float64 }

func (w *Widget[T]) Bounds() Rect

func (w *Widget[T]) ActualSize() LayoutSize

func (w *Widget[T]) ActualWidth() float64

func (w *Widget[T]) ActualHeight() float64

func (w *Widget[T]) OnSizeChanged(fn func(LayoutSize)) T
```

## image_wasm.go

源文件：[image_wasm.go](../image_wasm.go)

```go
type ImageFit = dom.ObjectFitMode

const (
	FitCover     = dom.ObjectCover
	FitContain   = dom.ObjectContain
	FitFill      = dom.ObjectFill
	FitNone      = dom.ObjectNone
	FitScaleDown = dom.ObjectScaleDown
)

type ImageFormat uint8

const (
	ImagePNG ImageFormat = iota
	ImageJPEG
	ImageGIF
	ImageWebP
	ImageSVG
	ImageICO
)

type ImageInfo struct{ Width, Height int }

type ImageWidget struct{ *Widget[*ImageWidget] }

func Image(source string) *ImageWidget

func ImageBytes(format ImageFormat, data []byte) *ImageWidget

func (w *ImageWidget) SetSource(source string) *ImageWidget

func (w *ImageWidget) Source() string

func (w *ImageWidget) SetBytes(format ImageFormat, data []byte) *ImageWidget

func (w *ImageWidget) Alt(text string) *ImageWidget

func (w *ImageWidget) Fit(fit ImageFit) *ImageWidget

func (w *ImageWidget) ObjectPosition(x, y DefiniteLength) *ImageWidget

func (w *ImageWidget) Lazy(value bool) *ImageWidget

func (w *ImageWidget) NaturalSize() ImageInfo

func (w *ImageWidget) IsLoaded() bool

func (w *ImageWidget) OnLoad(fn func(ImageInfo)) *ImageWidget

func (w *ImageWidget) OnError(fn func()) *ImageWidget
```

## input_wasm.go

源文件：[input_wasm.go](../input_wasm.go)

```go
const (
	KeyEnter      = "Enter"
	KeyEscape     = "Escape"
	KeyTab        = "Tab"
	KeySpace      = " "
	KeyBackspace  = "Backspace"
	KeyDelete     = "Delete"
	KeyArrowUp    = "ArrowUp"
	KeyArrowDown  = "ArrowDown"
	KeyArrowLeft  = "ArrowLeft"
	KeyArrowRight = "ArrowRight"
	KeyHome       = "Home"
	KeyEnd        = "End"
	KeyPageUp     = "PageUp"
	KeyPageDown   = "PageDown"
	MouseLeft     = 0
	MouseMiddle   = 1
	MouseRight    = 2
)

func (e KeyEvent) PreventDefault()

func (e KeyEvent) StopPropagation()

func (e MouseEvent) PreventDefault()

func (e MouseEvent) StopPropagation()

func (e MouseEvent) LeftPressed() bool

func (e MouseEvent) RightPressed() bool

func (e MouseEvent) MiddlePressed() bool

type PointerKind string

const (
	PointerMouse PointerKind = "mouse"
	PointerTouch PointerKind = "touch"
	PointerPen   PointerKind = "pen"
)

type PointerEvent struct {
	MouseEvent
	ID       int
	Kind     PointerKind
	Pressure float64
	Primary  bool
}

type WheelMode uint8

const (
	WheelPixels WheelMode = iota
	WheelLines
	WheelPages
)

type WheelEvent struct {
	MouseEvent
	DeltaX, DeltaY, DeltaZ float64
	Mode                   WheelMode
}

func (w *Widget[T]) TabIndex(value int) T

func (w *Widget[T]) Focusable(enabled bool) T

func (w *Widget[T]) Blur() T

func (w *Widget[T]) OnKeyUp(fn func(KeyEvent)) T

func (w *Widget[T]) OnMouseMove(fn func(MouseEvent)) T

func (w *Widget[T]) OnClickEvent(fn func(MouseEvent)) T

func (w *Widget[T]) OnDoubleClickEvent(fn func(MouseEvent)) T

func (w *Widget[T]) OnContextMenu(fn func(MouseEvent)) T

func (w *Widget[T]) OnWheel(fn func(WheelEvent)) T

func (w *Widget[T]) OnPointerDown(fn func(PointerEvent)) T

func (w *Widget[T]) OnPointerMove(fn func(PointerEvent)) T

func (w *Widget[T]) OnPointerUp(fn func(PointerEvent)) T

func (w *Widget[T]) OnPointerCancel(fn func(PointerEvent)) T

func (w *Widget[T]) OnPointerEnter(fn func(PointerEvent)) T

func (w *Widget[T]) OnPointerLeave(fn func(PointerEvent)) T

func (w *Widget[T]) CapturePointer(id int) T

func (w *Widget[T]) ReleasePointer(id int) T

func (w *Widget[T]) TouchGestures(enabled bool) T

func (w *Widget[T]) OnFocus(fn func()) T

func (w *Widget[T]) OnBlur(fn func()) T
```

## interaction_wasm.go

源文件：[interaction_wasm.go](../interaction_wasm.go)

```go
type MenuItem struct {
	Label            string
	Icon             IconValue
	Disabled, Danger bool
	OnClick          func()

	Command *ActionCommand
}

type MenuWidget struct {
	*Widget[*MenuWidget]
	// contains filtered or unexported fields
}

func Dropdown(label string, items ...MenuItem) *MenuWidget

func (w *MenuWidget) SetItems(items ...MenuItem) *MenuWidget

func (w *MenuWidget) SetText(s string) *MenuWidget

func (w *MenuWidget) AlignEnd(v bool) *MenuWidget

func (w *MenuWidget) Open() *MenuWidget

func (w *MenuWidget) Close() *MenuWidget

type PopoverWidget struct {
	*Widget[*PopoverWidget]
	// contains filtered or unexported fields
}

func Popover(label string, content ...Component) *PopoverWidget

func (w *PopoverWidget) SetChildren(items ...Component) *PopoverWidget

func (w *PopoverWidget) AlignEnd(v bool) *PopoverWidget

func (w *PopoverWidget) Open() *PopoverWidget

func (w *PopoverWidget) Close() *PopoverWidget

type DialogWidget struct {
	*Widget[*DialogWidget]
	// contains filtered or unexported fields
}

func Dialog(title string, content ...Component) *DialogWidget

func Drawer(title string, content ...Component) *DialogWidget

func (w *DialogWidget) SetTitle(s string) *DialogWidget

func (w *DialogWidget) SetDescription(s string) *DialogWidget

func (w *DialogWidget) SetChildren(items ...Component) *DialogWidget

func (w *DialogWidget) Add(items ...Component) *DialogWidget

func (w *DialogWidget) Left(v bool) *DialogWidget

func (w *DialogWidget) Confirm(label string, fn func()) *DialogWidget

func (w *DialogWidget) Open() *DialogWidget

func (w *DialogWidget) Close() *DialogWidget

func (w *DialogWidget) IsOpen() bool

func (w *DialogWidget) OnClose(fn func()) *DialogWidget

func Toast(message string)

func ToastRegion() *PlainWidget

func ShowToast(message string, duration time.Duration)

type ContextMenuWidget struct {
	*Widget[*ContextMenuWidget]
	// contains filtered or unexported fields
}

func ContextMenu(content Component, items ...MenuItem) *ContextMenuWidget

func (w *ContextMenuWidget) SetItems(items ...MenuItem) *ContextMenuWidget

func (w *ContextMenuWidget) SetContent(content Component) *ContextMenuWidget

func (w *ContextMenuWidget) Close() *ContextMenuWidget

type CommandItem struct {
	Label, Description, Keywords string
	Icon                         IconValue
	Disabled                     bool
	OnClick                      func()
}

type CommandPaletteWidget struct {
	*Widget[*CommandPaletteWidget]
	// contains filtered or unexported fields
}

func CommandPalette(items ...CommandItem) *CommandPaletteWidget

func (w *CommandPaletteWidget) SetItems(items ...CommandItem) *CommandPaletteWidget

func (w *CommandPaletteWidget) Shortcut(v bool) *CommandPaletteWidget

func (w *CommandPaletteWidget) Open() *CommandPaletteWidget

func (w *CommandPaletteWidget) Close() *CommandPaletteWidget

type ResizableWidget struct {
	*Widget[*ResizableWidget]
	// contains filtered or unexported fields
}

func Resizable(first, second Component) *ResizableWidget

func (w *ResizableWidget) Direction(d Direction) *ResizableWidget

func (w *ResizableWidget) Bounds(lo, hi float64) *ResizableWidget

func (w *ResizableWidget) SetValue(v float64) *ResizableWidget

func (w *ResizableWidget) Value() float64

func (w *ResizableWidget) OnResize(fn func(float64)) *ResizableWidget
```

## layout_wasm.go

源文件：[layout_wasm.go](../layout_wasm.go)

```go
type LayoutWidget struct {
	*Widget[*LayoutWidget]
	// contains filtered or unexported fields
}

func Flex(items ...Component) *LayoutWidget

func Row(items ...Component) *LayoutWidget

func Stack(items ...Component) *LayoutWidget

func Column(items ...Component) *LayoutWidget

func Grid(columns int, items ...Component) *LayoutWidget

func Container(items ...Component) *LayoutWidget

func Scroll(items ...Component) *LayoutWidget

func Spacer() *LayoutWidget

func (w *LayoutWidget) Add(items ...Component) *LayoutWidget

func (w *LayoutWidget) SetChildren(items ...Component) *LayoutWidget

func (w *LayoutWidget) Clear() *LayoutWidget

func (w *LayoutWidget) Gap(px float64) *LayoutWidget

func (w *LayoutWidget) GapX(px float64) *LayoutWidget

func (w *LayoutWidget) GapY(px float64) *LayoutWidget

func (w *LayoutWidget) Columns(n int) *LayoutWidget

func (w *LayoutWidget) Wrap(v bool) *LayoutWidget

func (w *LayoutWidget) Direction(v Direction) *LayoutWidget

func (w *LayoutWidget) Align(v Alignment) *LayoutWidget

func (w *LayoutWidget) Justify(v Justification) *LayoutWidget

type CardWidget struct {
	*Widget[*CardWidget]
	// contains filtered or unexported fields
}

func Card(title string, items ...Component) *CardWidget

func (w *CardWidget) SetTitle(s string) *CardWidget

func (w *CardWidget) SetDescription(s string) *CardWidget

func (w *CardWidget) Add(items ...Component) *CardWidget

func (w *CardWidget) SetChildren(items ...Component) *CardWidget

func (w *CardWidget) Clear() *CardWidget

type HeaderWidget struct {
	*Widget[*HeaderWidget]
	// contains filtered or unexported fields
}

func Header(title string, actions ...Component) *HeaderWidget

func (w *HeaderWidget) SetTitle(s string) *HeaderWidget

func (w *HeaderWidget) SetDescription(s string) *HeaderWidget

func (w *HeaderWidget) SetActions(items ...Component) *HeaderWidget

type NavItem struct {
	Label            string
	Icon             IconValue
	Active, Disabled bool
	OnClick          func()
}

type SidebarWidget struct {
	*Widget[*SidebarWidget]
	// contains filtered or unexported fields
}

func Sidebar(title string, items ...NavItem) *SidebarWidget

func (w *SidebarWidget) SetTitle(v string) *SidebarWidget

func (w *SidebarWidget) SetFooter(items ...Component) *SidebarWidget

func (w *SidebarWidget) SetItems(items ...NavItem) *SidebarWidget

func (w *SidebarWidget) SetActive(i int) *SidebarWidget
```

## link_wasm.go

源文件：[link_wasm.go](../link_wasm.go)

```go
type LinkWidget struct{ *Widget[*LinkWidget] }

func Link(text, href string) *LinkWidget

func RouteLink(text, href string) *LinkWidget

func Open(href string)

func DownLoad(href string)

func (w *LinkWidget) SetHref(href string) *LinkWidget

func (w *LinkWidget) Href() string

func (w *LinkWidget) SetText(text string) *LinkWidget

func (w *LinkWidget) Text() string

func (w *LinkWidget) SetChildren(items ...Component) *LinkWidget

func (w *LinkWidget) NewTab(enabled bool) *LinkWidget

func (w *LinkWidget) Route(enabled bool) *LinkWidget
```

## media_wasm.go

源文件：[media_wasm.go](../media_wasm.go)

```go
type MediaPreload string

const (
	PreloadNone     MediaPreload = "none"
	PreloadMetadata MediaPreload = "metadata"
	PreloadAuto     MediaPreload = "auto"
)

type VideoFormat string

const (
	VideoMP4  VideoFormat = "video/mp4"
	VideoWebM VideoFormat = "video/webm"
	VideoOGG  VideoFormat = "video/ogg"
)

type AudioFormat string

const (
	AudioMP3  AudioFormat = "audio/mpeg"
	AudioWAV  AudioFormat = "audio/wav"
	AudioOGG  AudioFormat = "audio/ogg"
	AudioAAC  AudioFormat = "audio/aac"
	AudioM4A  AudioFormat = "audio/mp4"
	AudioWebM AudioFormat = "audio/webm"
	AudioFLAC AudioFormat = "audio/flac"
)

type MediaInfo struct {
	Duration      float64
	Width, Height int
}

type MediaError struct {
	Code    int
	Message string
}

func (e MediaError) Error() string

type MediaWidget[T any] struct {
	*Widget[T]
	// contains filtered or unexported fields
}

type VideoWidget struct{ *MediaWidget[*VideoWidget] }

type AudioWidget struct{ *MediaWidget[*AudioWidget] }

func Video(source string) *VideoWidget

func Audio(source string) *AudioWidget

func VideoBytes(format VideoFormat, data []byte) *VideoWidget

func AudioBytes(format AudioFormat, data []byte) *AudioWidget

func (w *VideoWidget) SetBytes(format VideoFormat, data []byte) *VideoWidget

func (w *AudioWidget) SetBytes(format AudioFormat, data []byte) *AudioWidget

func (w *MediaWidget[T]) SetFile(file File) error

func (w *MediaWidget[T]) Source() string

func (w *MediaWidget[T]) SetSource(source string) T

func (w *MediaWidget[T]) Controls(v bool) T

func (w *MediaWidget[T]) Autoplay(v bool) T

func (w *MediaWidget[T]) Loop(v bool) T

func (w *MediaWidget[T]) Muted(v bool) T

func (w *MediaWidget[T]) IsMuted() bool

func (w *MediaWidget[T]) Preload(value MediaPreload) T

func (w *MediaWidget[T]) SetVolume(value float64) T

func (w *MediaWidget[T]) Volume() float64

func (w *MediaWidget[T]) SetPlaybackRate(rate float64) T

func (w *MediaWidget[T]) PlaybackRate() float64

func (w *MediaWidget[T]) CurrentTime() float64

func (w *MediaWidget[T]) Duration() float64

func (w *MediaWidget[T]) IsPaused() bool

func (w *MediaWidget[T]) IsEnded() bool

func (w *MediaWidget[T]) IsPlaying() bool

func (w *MediaWidget[T]) Info() MediaInfo

func (w *MediaWidget[T]) Seek(seconds float64) T

func (w *MediaWidget[T]) Play(done ...func(error)) T

func (w *MediaWidget[T]) Pause() T

func (w *MediaWidget[T]) Stop() T

func (w *MediaWidget[T]) OnPlay(fn func()) T

func (w *MediaWidget[T]) OnPause(fn func()) T

func (w *MediaWidget[T]) OnEnded(fn func()) T

func (w *MediaWidget[T]) OnCanPlay(fn func()) T

func (w *MediaWidget[T]) OnWaiting(fn func()) T

func (w *MediaWidget[T]) OnSeeked(fn func()) T

func (w *MediaWidget[T]) OnLoadedMetadata(fn func(MediaInfo)) T

func (w *MediaWidget[T]) OnTimeUpdate(fn func(float64)) T

func (w *MediaWidget[T]) OnDurationChange(fn func(float64)) T

func (w *MediaWidget[T]) OnVolumeChange(fn func(float64, bool)) T

func (w *MediaWidget[T]) OnRateChange(fn func(float64)) T

func (w *MediaWidget[T]) OnError(fn func(error)) T

func (w *VideoWidget) Poster(source string) *VideoWidget

func (w *VideoWidget) Fit(fit ImageFit) *VideoWidget

func (w *VideoWidget) PlaysInline(v bool) *VideoWidget

func (w *VideoWidget) NaturalSize() ImageInfo

func (w *VideoWidget) SetScreenStream(stream *ScreenStream) *VideoWidget
```

## notification_wasm.go

源文件：[notification_wasm.go](../notification_wasm.go)

```go
var Notification NotificationService

type NotificationService struct{}

type NotificationPermission string

const (
	NotificationDefault NotificationPermission = "default"
	NotificationGranted NotificationPermission = "granted"
	NotificationDenied  NotificationPermission = "denied"
)

type NotificationOptions struct {
	Body, Icon, Tag string
	Silent          bool
}

type NotificationHandle struct {
	// contains filtered or unexported fields
}

func (NotificationService) Supported() bool

func (n NotificationService) Permission() NotificationPermission

func (n NotificationService) RequestPermission(fn func(NotificationPermission, error))

func (n NotificationService) Show(title string, options ...NotificationOptions) (*NotificationHandle, error)

func (h *NotificationHandle) Close() error
```

## print_wasm.go

源文件：[print_wasm.go](../print_wasm.go)

```go
func Print(components ...Component) error
```

## richtext_wasm.go

源文件：[richtext_wasm.go](../richtext_wasm.go)

```go
type Inline interface {
	Component
	// contains filtered or unexported methods
}

type SpanWidget struct{ *Widget[*SpanWidget] }

type LineBreakWidget struct{ *Widget[*LineBreakWidget] }

func LineBreak() *LineBreakWidget

func InlineImage(source string) *ImageWidget

func InlineImageBytes(format ImageFormat, data []byte) *ImageWidget

func Span(value string) *SpanWidget

func (w *SpanWidget) SetText(value string) *SpanWidget

func (w *SpanWidget) Text() string

func (w *SpanWidget) Bold(enabled bool) *SpanWidget

func (w *SpanWidget) Color(hex string) *SpanWidget

func (w *SpanWidget) ColorValue(value Color) *SpanWidget

func (w *SpanWidget) StrikeThrough(enabled bool) *SpanWidget

type RichTextWidget struct{ *Widget[*RichTextWidget] }

func RichText(items ...Inline) *RichTextWidget

func (w *RichTextWidget) SetSpans(items ...Inline) *RichTextWidget

func (w *RichTextWidget) Add(items ...Inline) *RichTextWidget

func (w *RichTextWidget) Clear() *RichTextWidget

func (w *RichTextWidget) SetText(value string) *RichTextWidget

func (w *RichTextWidget) Text() string

func (w *RichTextWidget) Selectable(enabled bool) *RichTextWidget

func (w *RichTextWidget) Ellipsis(enabled bool) *RichTextWidget

func (w *RichTextWidget) MaxLines(lines int) *RichTextWidget
```

## router_wasm.go

源文件：[router_wasm.go](../router_wasm.go)

```go
type Location struct {
	Href, Path, Search, Hash string
	Query                    url.Values
}

type RouteContext struct {
	Location
	Params map[string]string
}

type Route struct {
	Path string
	View func(RouteContext) Component
}

type RouterWidget struct {
	*Widget[*RouterWidget]
	// contains filtered or unexported fields
}

func CurrentLocation() Location

func Navigate(path string) error

func ReplaceLocation(path string) error

func Back()

func Forward()

func Router(routes ...Route) *RouterWidget

func (w *RouterWidget) SetRoutes(routes ...Route) *RouterWidget

func (w *RouterWidget) Navigate(path string) error

func (w *RouterWidget) Replace(path string) error

func (w *RouterWidget) Location() Location

func (w *RouterWidget) Close()
```

## screen_capture_wasm.go

源文件：[screen_capture_wasm.go](../screen_capture_wasm.go)

```go
func ScreenCaptureSupported() bool

type ScreenStream struct {
	// contains filtered or unexported fields
}

func ScreenCapture(fn func(*ScreenStream, error))

func (s *ScreenStream) Active() bool

func (s *ScreenStream) Stop()

func (s *ScreenStream) Snapshot(fn func([]byte, error))

func ScreenCapturePNG(fn func([]byte, error))
```

## scroll_wasm.go

源文件：[scroll_wasm.go](../scroll_wasm.go)

```go
type ScrollbarStyle uint8

const (
	ScrollbarThin ScrollbarStyle = iota
	ScrollbarRounded
	ScrollbarHover
	ScrollbarClassic
	ScrollbarHidden
	ScrollbarNative
)

func (w *Widget[T]) Scrollbar(style ScrollbarStyle) T

func (w *Widget[T]) ScrollbarWidth(px float64) T

func (w *Widget[T]) ScrollbarRadius(px float64) T

func (w *Widget[T]) ScrollbarColors(thumb, track Color) T

func (w *Widget[T]) ScrollbarHoverColor(color Color) T

func (w *Widget[T]) ResetScrollbar() T
```

## storage_wasm.go

源文件：[storage_wasm.go](../storage_wasm.go)

```go
var LocalStorage LocalStorageStore

type LocalStorageStore struct{}

func (LocalStorageStore) Set(key, value string) error

func (LocalStorageStore) Get(key string) (string, bool)

func (LocalStorageStore) Remove(key string) error

func (LocalStorageStore) Clear() error

func (LocalStorageStore) Keys() []string
```

## theme_wasm.go

源文件：[theme_wasm.go](../theme_wasm.go)

```go
type ThemePalette struct {
	Background, Surface, SurfaceRaised, Subtle     Color
	Border, BorderStrong, Text, Muted              Color
	Accent, AccentHover, AccentSoft, AccentInk     Color
	Primary, PrimaryHover, PrimaryText             Color
	Success, SuccessSoft, Warning, WarningSoft     Color
	Error, ErrorSoft, Info, InfoSoft, Focus        Color
	ScrollbarThumb, ScrollbarTrack, ScrollbarHover Color
	FontFamilies                                   []string

	Radius    float64
	RadiusSet bool
}

func SetThemePalette(p ThemePalette)

func ResetThemePalette()

func ThemeSelect() *SelectWidget
```

## typography_wasm.go

源文件：[typography_wasm.go](../typography_wasm.go)

```go
type FontWeight = dom.FontWeight

const (
	WeightThin       = dom.WeightThin
	WeightExtraLight = dom.WeightExtraLight
	WeightLight      = dom.WeightLight
	WeightNormal     = dom.WeightNormal
	WeightMedium     = dom.WeightMedium
	WeightSemibold   = dom.WeightSemibold
	WeightBold       = dom.WeightBold
	WeightExtraBold  = dom.WeightExtraBold
	WeightBlack      = dom.WeightBlack
)

type TextAlignment uint8

const (
	TextLeft TextAlignment = iota
	TextCenter
	TextRight
	TextJustify
)

type TextDecoration uint8

const (
	DecorationNone TextDecoration = iota
	DecorationUnderline
	DecorationOverline
	DecorationStrikeThrough
)

type TextWrap uint8

const (
	WrapNormal TextWrap = iota
	WrapNone
	WrapPreserve
	WrapAnywhere
)

type FontKind uint8

const (
	FontSans FontKind = iota
	FontSerif
	FontMono
)

func (w *Widget[T]) FontFamily(names ...string) T

func (w *Widget[T]) Font(kind FontKind) T

func (w *Widget[T]) FontWeight(value FontWeight) T

func (w *Widget[T]) Italic(enabled bool) T

func (w *Widget[T]) TextAlign(value TextAlignment) T

func (w *Widget[T]) LineHeight(multiplier float64) T

func (w *Widget[T]) LetterSpacing(px float64) T

func (w *Widget[T]) TextIndent(px float64) T

func (w *Widget[T]) Decoration(value TextDecoration) T

func (w *Widget[T]) Underline(enabled bool) T

func (w *Widget[T]) DecorationColor(color Color) T

func (w *Widget[T]) WrapText(mode TextWrap) T

func (w *TextWidget) SetMuted(enabled bool) *TextWidget

func (w *TextWidget) Ellipsis(enabled bool) *TextWidget

func (w *TextWidget) MaxLines(lines int) *TextWidget

func (w *TextWidget) Selectable(enabled bool) *TextWidget
```

## ui.go

源文件：[ui.go](../ui.go)

```go
type Variant string

const (
	Primary   Variant = "primary"
	Secondary Variant = "secondary"
	Ghost     Variant = "ghost"
	Danger    Variant = "danger"
	Outline   Variant = "outline"
)

type Size string

const (
	Small  Size = "sm"
	Medium Size = "md"
	Large  Size = "lg"
)

type Tone string

const (
	Neutral Tone = "neutral"
	Accent  Tone = "accent"
	Success Tone = "success"
	Warning Tone = "warning"
	Error   Tone = "error"
	Info    Tone = "info"
)

type Direction uint8

const (
	Horizontal Direction = iota
	Vertical
	HorizontalReverse
	VerticalReverse
)

type Alignment uint8

const (
	AlignStretch Alignment = iota
	AlignStart
	AlignCenter
	AlignEnd
	AlignBaseline
)

type Justification uint8

const (
	JustifyStart Justification = iota
	JustifyCenter
	JustifyEnd
	JustifyBetween
	JustifyAround
	JustifyEvenly
)

type Theme string

const (
	System       Theme = ""
	Light        Theme = "light"
	Dark         Theme = "dark"
	Graphite     Theme = "graphite"
	Midnight     Theme = "midnight"
	Ocean        Theme = "ocean"
	Forest       Theme = "forest"
	Plum         Theme = "plum"
	Sand         Theme = "sand"
	Rose         Theme = "rose"
	HighContrast Theme = "high-contrast"
)

func AvailableThemes() []Theme

func (t Theme) Name() string

type InputType string

const (
	TextInput InputType = "text"
	Password  InputType = "password"
	Email     InputType = "email"
	Search    InputType = "search"
	Tel       InputType = "tel"
	URL       InputType = "url"
)

type IconName string

type IconValue = IconName

const (
	IconPlus         IconName = "plus"
	IconCheck        IconName = "check"
	IconClose        IconName = "close"
	IconChevronDown  IconName = "chevron-down"
	IconChevronRight IconName = "chevron-right"
	IconChevronLeft  IconName = "chevron-left"
	IconSearch       IconName = "search"
	IconSettings     IconName = "settings"
	IconGrid         IconName = "grid"
	IconMoon         IconName = "moon"
	IconSun          IconName = "sun"
	IconBox          IconName = "box"
	IconEdit         IconName = "edit"
	IconTrash        IconName = "trash"
	IconArrowRight   IconName = "arrow-right"
	IconInfo         IconName = "info"
	IconWarning      IconName = "warning"
	IconMore         IconName = "more"
)
```

## virtual_wasm.go

源文件：[virtual_wasm.go](../virtual_wasm.go)

```go
type VirtualListWidget struct {
	*Widget[*VirtualListWidget]
	// contains filtered or unexported fields
}

func VirtualList(count int, rowHeight float64, factory func(int) Component) *VirtualListWidget

func (w *VirtualListWidget) HeightPx(value float64) *VirtualListWidget

func (w *VirtualListWidget) SetCount(count int) *VirtualListWidget

func (w *VirtualListWidget) SetRowHeight(height float64) *VirtualListWidget

func (w *VirtualListWidget) Overscan(rows int) *VirtualListWidget

func (w *VirtualListWidget) SetFactory(factory func(int) Component) *VirtualListWidget

func (w *VirtualListWidget) Count() int

func (w *VirtualListWidget) RenderedRange() (first, end int)

func (w *VirtualListWidget) RenderedCount() int

func (w *VirtualListWidget) Refresh() *VirtualListWidget

func (w *VirtualListWidget) RefreshViewport() *VirtualListWidget

func (w *VirtualListWidget) ScrollTo(index int) *VirtualListWidget
```

## window_wasm.go

源文件：[window_wasm.go](../window_wasm.go)

```go
func WindowSize() LayoutSize

func WindowWidth() float64

func WindowHeight() float64

func OnWindowResize(fn func(LayoutSize)) func()
```

