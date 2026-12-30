# 通用 Widget API

[返回组件手册](components.md) · [完整签名](api.md)

所有内置可视控件拥有类型安全的 `Widget[T]` 基类。样式和事件注册返回具体控件类型 T，而不是通用 DOM 对象。

```go
button := ui.Button("Save").
    WidthPx(120).HeightPx(36).
    Radius(6).Padding(8).
    Variant(ui.Secondary).
    OnClick(func() { ui.Toast("Saved") })
```

## 尺寸与布局属性

| 方法 | 参数 / 说明 |
|---|---|
| Width、Height | Dimension：Px、Rem、Percent、Auto |
| WidthPx、HeightPx | float64，CSS 像素 |
| MinWidth、MaxWidth、MinHeight、MaxHeight | DefiniteLength，不接受 Auto |
| FillWidth、FillHeight | 设置相应尺寸为 Percent(100) |
| Padding、Margin | float64，四边统一像素值 |
| Grow、Shrink | float64，Flex 剩余空间分配和收缩权重 |
| Basis | Dimension，Flex 初始主轴尺寸 |
| AlignSelf | AlignStart、AlignCenter、AlignEnd、AlignStretch |
| At(x, y) | float64，绝对定位；偏移相对最近的定位祖先 |
| InFlow | 恢复普通布局，保留自身相对定位 |
| ZIndex | int，层叠顺序 |

```go
ui.Button("OK").Width(ui.Rem(8))
ui.Box().Width(ui.Percent(50)).HeightPx(80)
ui.Row(ui.Box().WidthPx(200).Shrink(0), ui.Box().Grow(1))
```

百分比使用 0–100 表示百分数（Percent(50) 为 50%），高度 100% 需要祖先具有确定高度。
Px、Rem、Percent 可以用于长度类型；Auto 只用于支持自动尺寸的 Dimension。
At 会使控件脱离正常布局；Box 默认是定位容器。ZIndex 遵循浏览器层叠上下文规则。

## 通用视觉样式

| 方法 | 参数 / 说明 |
|---|---|
| Background、Color | Color：背景与前景文字色 |
| Radius | float64，圆角像素 |
| Opacity | float64，0 到 1 |
| PointerCursor | bool，切换手型光标 |
| SetVisible | bool，隐藏后不占布局空间 |
| IsVisible | bool，读取控件自身 hidden 状态（不检查祖先是否隐藏） |
| ID | string，指定元素 ID；保留唯一性 |
| ClipPath、ClearClipPath | 形状裁剪与清除，见 [图形](graphics.md) |
| Scrollbar、ScrollbarWidth、ScrollbarRadius、ScrollbarColors、ScrollbarHoverColor、ResetScrollbar | 见 [滚动条](scrollbar.md) |
| FontSize、Bold、FontFamily 等 | 见 [文字样式](basic.md#文字样式) |

颜色构造：RGB(0xRRGGBB)、RGBA(0xRRGGBBAA)。例如 RGBA(0x6366F180) 是带透明度的紫色。
不要把 CSS 颜色字符串传给 Color 类型。

## 事件

事件在 Go WASM 中直接触发回调。大多数 On 方法可传 nil 移除先前在同一注册入口上绑定的回调；注册新函数通常替换旧函数，而不是累积。
OnClick 与 OnClickEvent、OnDoubleClick 与 OnDoubleClickEvent 分别属于同一事件的简洁/详细入口，因此二者的注册相互覆盖。

| 方法 | 回调 |
|---|---|
| OnClick、OnDoubleClick | func() |
| OnClickEvent、OnDoubleClickEvent | func(MouseEvent) |
| OnMouseDown、OnMouseUp、OnMouseMove、OnContextMenu | func(MouseEvent) |
| OnMouseEnter、OnMouseLeave | func() |
| OnKeyDown、OnKeyUp | func(KeyEvent) |
| OnPointerDown、OnPointerMove、OnPointerUp、OnPointerCancel、OnPointerEnter、OnPointerLeave | func(PointerEvent) |
| OnWheel | func(WheelEvent) |
| OnFocus、OnBlur | func() |

### 焦点与键盘

```go
box := ui.Box(ui.Text("Click or press Tab")).
    WidthPx(180).HeightPx(60).
    Focusable(true).
    OnKeyDown(func(e ui.KeyEvent) {
        if e.Key == ui.KeyEnter {
            e.PreventDefault()
            ui.Toast("Enter")
        }
    })
```

Focusable(true) 允许点击/Tab 等浏览器默认行为获取焦点，不主动获取焦点。
Focusable(false) 移出 Tab 导航（tabindex=-1），仍允许程序 Focus()。
TabIndex(int) 设置顺序；通常使用 0 或 -1。
Focus() / Blur() 主动获取/释放焦点，应在组件连接到文档后使用。
OnFocus / OnBlur 基于可冒泡的焦点事件，子控件获得或失去焦点也可能触发父级监听。
Input 等原生交互控件通常无需额外设置 Focusable；FieldWidget.Focus() 聚焦内部输入框。

KeyEvent 字段：

| 字段 | 类型与含义 |
|---|---|
| Key、Code | string，按键值和物理按键编码 |
| Ctrl、Shift、Alt、Meta | bool，修饰键 |
| Repeat | bool，是否为持续按压后的重复事件 |
| Composing | bool，是否处于输入法组合输入 |

常用键常量：KeyEnter、KeyEscape、KeyTab、KeySpace、KeyBackspace、KeyDelete、
KeyArrowUp、KeyArrowDown、KeyArrowLeft、KeyArrowRight、KeyHome、KeyEnd、KeyPageUp、KeyPageDown。
也可以直接比较 e.Key 的字符串，如 "a"。

### 鼠标、Pointer 与滚轮

```go
surface := ui.Box().WidthPx(200).HeightPx(100).
    OnMouseMove(func(e ui.MouseEvent) {
        fmt.Println(e.LocalX, e.LocalY, e.LeftPressed())
    })
surface.OnPointerDown(func(e ui.PointerEvent) {
    surface.CapturePointer(e.ID)
}).OnPointerUp(func(e ui.PointerEvent) {
    surface.ReleasePointer(e.ID)
})
```

| 事件 | 字段 |
|---|---|
| MouseEvent | X、Y（视口 CSS 像素）；LocalX、LocalY（相对当前监听控件的边界矩形）；Button；Buttons；Ctrl、Shift、Alt、Meta |
| PointerEvent | 嵌入 MouseEvent；ID、Kind、Pressure、Primary |
| WheelEvent | 嵌入 MouseEvent；DeltaX、DeltaY、DeltaZ、Mode |

MouseLeft=0、MouseMiddle=1、MouseRight=2；Buttons 是按键位掩码，可用
LeftPressed()、MiddlePressed()、RightPressed()。PointerKind 包括 PointerMouse、PointerTouch、PointerPen。
WheelMode 包括 WheelPixels、WheelLines、WheelPages，不应总把滚轮增量当作像素。
CapturePointer/ReleasePointer 用于进行中的指针操作；TouchGestures(false) 禁止该控件原生触摸手势。
PreventDefault() 及 StopPropagation() 应只在对应同步回调内调用。

## 动画与变换

```go
box := ui.Box().WidthPx(80).HeightPx(80).
    Transition(200*time.Millisecond, ui.TransitionOpacity, ui.TransitionTranslate)

box.Opacity(0.5).Translate(100, 0)
```

Translate 为像素偏移，Rotate 为角度（degree），Scale 为缩放倍数。它们独立设置，不改变正常布局尺寸。
Transition(duration, properties...) 可不指定属性（all）；TransitionWith(rules ...TransitionRule)
可指定 Property、Duration、Delay、Easing。ClearTransition() 取消过渡规则。
支持 TransitionAll、TransitionOpacity、TransitionBackground、TransitionTextColor、
TransitionWidth、TransitionHeight、TransitionTranslate、TransitionRotate、TransitionScale、
TransitionRadius、TransitionClipPath、TransitionTransform。

```go
animation := box.Animate(ui.AnimationOptions{
    Duration: 600*time.Millisecond,
    Easing: ui.EaseInOut,
}, ui.Frame().Scale(1), ui.Frame().Scale(1.2), ui.Frame().Scale(1))

animation.Pause().Seek(200*time.Millisecond).Play()
```

Frame 生成不可变 Keyframe，可链式设置 Offset、Opacity、Translate、Rotate、Scale、
Background、Color、Width、Height、Radius。AnimationOptions 字段：
Duration、Delay、Easing、Iterations（默认一次）、Fill、Direction。
FillNone（默认）、FillForwards、FillBackwards、FillBoth；
AnimationNormal、AnimationReverse、AnimationAlternate、AnimationAlternateReverse。
缓动：EaseLinear、EaseIn、EaseOut、EaseInOut、CubicBezier。
动画句柄支持 Play、Pause、Reverse、Seek、State、Cancel、Finish。
动画由浏览器执行，不需要持续的 Go 渲染循环。默认无保留效果，结束后恢复基本样式。

## 生命周期与更新

| 方法 | 行为 |
|---|---|
| Detach() | 暂时移出父容器，保留事件监听，可重新 Add |
| Remove() | 从文档移除并释放子树监听 |
| Dispose() | 释放该子树的底层监听和相关资源，不主动移除节点 |
| SetChildren(...)（容器） | 替换子树，复用被传入的现有节点，释放被移除节点 |
| Clear()（容器） | 移除并释放所有子组件 |

```go
label := ui.Text("Initial")
panel := ui.Column(label)
label.SetText("Changed")
label.Detach()
panel.Add(label)     // 可以复用
panel.Clear()       // 被清除的组件不再视为活跃控件
```

不要重复在不同容器中使用同一组件实例并期望出现两个副本。需要副本时重新调用构造函数。
移除或销毁后不应继续使用旧组件；需保留状态时使用 Detach 或把业务数据保存到普通 Go struct 中。
Go 回调不得同步阻塞浏览器事件线程，异步操作完成后再显式更新仍然有效的组件。


## 外观与几何测量

渐变背景、阴影、HoverStyle、PressedStyle、Bounds、ActualSize 与 OnSizeChanged 参阅 [外观与实际尺寸](appearance.md)。
