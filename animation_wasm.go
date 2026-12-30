//go:build js && wasm

package ui

import (
	"github.com/23jdd/dom"
	"strconv"
	"strings"
	"syscall/js"
	"time"
)

type Easing = dom.Easing

var (
	EaseLinear = dom.EaseLinear
	EaseIn     = dom.EaseIn
	EaseOut    = dom.EaseOut
	EaseInOut  = dom.EaseInOut
)

func CubicBezier(x1, y1, x2, y2 float64) Easing { return dom.CubicBezier(x1, y1, x2, y2) }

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

func (p TransitionProperty) css() string {
	names := [...]string{"all", "opacity", "background-color", "color", "width", "height", "translate", "rotate", "scale", "border-radius", "clip-path", "transform", "box-shadow"}
	if int(p) >= len(names) {
		panic("ui: invalid transition property")
	}
	return names[p]
}

type TransitionRule struct {
	Property        TransitionProperty
	Duration, Delay time.Duration
	Easing          Easing
}

func millis(d time.Duration) string {
	return strconv.FormatFloat(float64(d)/float64(time.Millisecond), 'f', -1, 64) + "ms"
}
func (w *Widget[T]) Transition(duration time.Duration, properties ...TransitionProperty) T {
	if len(properties) == 0 {
		properties = []TransitionProperty{TransitionAll}
	}
	rules := make([]TransitionRule, 0, len(properties))
	for _, p := range properties {
		rules = append(rules, TransitionRule{Property: p, Duration: duration, Easing: EaseInOut})
	}
	return w.TransitionWith(rules...)
}
func (w *Widget[T]) TransitionWith(rules ...TransitionRule) T {
	if len(rules) == 0 {
		w.node.TransitionNone()
		return w.self
	}
	parts := make([]string, 0, len(rules))
	for _, r := range rules {
		parts = append(parts, r.Property.css()+" "+millis(max(0, r.Duration))+" "+r.Easing.String()+" "+millis(r.Delay))
	}
	w.node.UnsafeCSS("transition", strings.Join(parts, ", "))
	return w.self
}
func (w *Widget[T]) ClearTransition() T       { w.node.TransitionNone(); return w.self }
func (w *Widget[T]) Translate(x, y float64) T { w.node.Translate(Px(x), Px(y)); return w.self }

// Widget rotation is expressed in degrees.
func (w *Widget[T]) Rotate(degrees float64) T { w.node.Rotate(dom.Deg(degrees)); return w.self }
func (w *Widget[T]) Scale(value float64) T    { w.node.Scale(value); return w.self }

// Keyframe is an immutable, type-safe description of one animation frame.
type Keyframe struct{ values map[string]any }

func Frame() Keyframe { return Keyframe{} }
func (k Keyframe) with(property string, value any) Keyframe {
	m := make(map[string]any, len(k.values)+1)
	for p, v := range k.values {
		m[p] = v
	}
	m[property] = value
	return Keyframe{m}
}
func (k Keyframe) Offset(value float64) Keyframe  { return k.with("offset", min(max(value, 0), 1)) }
func (k Keyframe) Opacity(value float64) Keyframe { return k.with("opacity", min(max(value, 0), 1)) }
func (k Keyframe) Translate(x, y float64) Keyframe {
	return k.with("translate", Px(x).String()+" "+Px(y).String())
}
func (k Keyframe) Rotate(degrees float64) Keyframe {
	return k.with("rotate", dom.Deg(degrees).String())
}
func (k Keyframe) Scale(value float64) Keyframe {
	return k.with("scale", strconv.FormatFloat(value, 'f', -1, 64))
}
func (k Keyframe) Background(value Color) Keyframe { return k.with("backgroundColor", value.String()) }
func (k Keyframe) Color(value Color) Keyframe      { return k.with("color", value.String()) }
func (k Keyframe) Width(value Dimension) Keyframe  { return k.with("width", value.String()) }
func (k Keyframe) Height(value Dimension) Keyframe { return k.with("height", value.String()) }
func (k Keyframe) Radius(px float64) Keyframe      { return k.with("borderRadius", Px(max(0, px)).String()) }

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

// Animation is a handle to a native browser animation. No Go callback or
// per-frame render loop is allocated. Cancel stops the animation immediately.
type Animation struct{ value js.Value }

func (w *Widget[T]) Animate(options AnimationOptions, frames ...Keyframe) *Animation {
	if len(frames) == 0 {
		panic("ui: animation requires at least one keyframe")
	}
	values := make([]any, 0, len(frames))
	for _, f := range frames {
		if f.values == nil {
			values = append(values, map[string]any{})
		} else {
			values = append(values, f.values)
		}
	}
	fills := [...]string{"none", "forwards", "backwards", "both"}
	directions := [...]string{"normal", "reverse", "alternate", "alternate-reverse"}
	if int(options.Fill) >= len(fills) || int(options.Direction) >= len(directions) {
		panic("ui: invalid animation options")
	}
	iterations := options.Iterations
	if iterations <= 0 {
		iterations = 1
	}
	opt := map[string]any{"duration": float64(max(0, options.Duration)) / float64(time.Millisecond), "delay": float64(options.Delay) / float64(time.Millisecond), "easing": options.Easing.String(), "iterations": iterations, "fill": fills[options.Fill], "direction": directions[options.Direction]}
	return &Animation{w.node.JSValue().Call("animate", values, opt)}
}
func (a *Animation) Play() *Animation    { a.value.Call("play"); return a }
func (a *Animation) Pause() *Animation   { a.value.Call("pause"); return a }
func (a *Animation) Reverse() *Animation { a.value.Call("reverse"); return a }
func (a *Animation) Cancel()             { a.value.Call("cancel") }
func (a *Animation) Finish()             { a.value.Call("finish") }
func (a *Animation) State() string       { return a.value.Get("playState").String() }
func (a *Animation) Seek(value time.Duration) *Animation {
	a.value.Set("currentTime", float64(value)/float64(time.Millisecond))
	return a
}
