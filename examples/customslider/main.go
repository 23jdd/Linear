//go:build js && wasm

package main

import (
	"fmt"
	"math"
	"strconv"

	ui "github.com/23jdd/Linear"
)

const (
	sliderHeight = 32.0
	trackHeight  = 6.0
	thumbSize    = 18.0
)

// CustomSlider is a reusable slider constructed entirely from Box widgets.
// Its value is ordinary Go state. Only the fill and thumb are updated on input.
type CustomSlider struct {
	*ui.BoxWidget

	track, fill, thumb *ui.BoxWidget
	minimum, maximum   int
	value              int
	onChange           func(int)
}

func NewCustomSlider(minimum, maximum int, accent ui.Color) *CustomSlider {
	if maximum <= minimum {
		panic("custom slider: maximum must be greater than minimum")
	}
	trackY := (sliderHeight - trackHeight) / 2
	thumbY := (sliderHeight - thumbSize) / 2
	radius := thumbSize / 2
	track := ui.Box().HeightPx(trackHeight).Radius(trackHeight/2).
		Background(ui.RGB(0x363944)).At(radius, trackY)
	fill := ui.Box().HeightPx(trackHeight).Radius(trackHeight/2).
		Background(accent).At(radius, trackY)
	thumb := ui.Box().WidthPx(thumbSize).HeightPx(thumbSize).Radius(radius).
		Background(ui.RGB(0xFFFFFF)).Border(2, accent).At(0, thumbY)
	root := ui.Box(track, fill, thumb).
		FillWidth().MinWidth(ui.Px(thumbSize)).HeightPx(sliderHeight).
		PointerCursor(true).Focusable(true).TouchGestures(false)
	s := &CustomSlider{
		BoxWidget: root,
		track:     track,
		fill:      fill,
		thumb:     thumb,
		minimum:   minimum,
		maximum:   maximum,
		value:     minimum,
	}
	root.OnSizeChanged(func(size ui.LayoutSize) { s.render(size.Width) })
	s.render(0) // Initial construction precedes browser layout.

	dragging := false
	pointerID := 0
	root.OnPointerDown(func(e ui.PointerEvent) {
		if !e.Primary || e.Button != ui.MouseLeft {
			return
		}
		e.PreventDefault()
		dragging, pointerID = true, e.ID
		root.Focus().CapturePointer(e.ID)
		s.moveTo(e)
	}).OnPointerMove(func(e ui.PointerEvent) {
		if dragging && e.ID == pointerID {
			s.moveTo(e)
		}
	}).OnPointerUp(func(e ui.PointerEvent) {
		if dragging && e.ID == pointerID {
			dragging = false
			s.moveTo(e)
			root.ReleasePointer(e.ID)
		}
	}).OnPointerCancel(func(e ui.PointerEvent) {
		if dragging && e.ID == pointerID {
			dragging = false
			root.ReleasePointer(e.ID)
		}
	}).OnKeyDown(func(e ui.KeyEvent) {
		var next int
		switch e.Key {
		case ui.KeyArrowLeft, ui.KeyArrowDown:
			next = s.value - 1
		case ui.KeyArrowRight, ui.KeyArrowUp:
			next = s.value + 1
		case ui.KeyHome:
			next = s.minimum
		case ui.KeyEnd:
			next = s.maximum
		default:
			return
		}
		e.PreventDefault()
		s.setFromUser(next)
	})
	return s
}

func (s *CustomSlider) render(width float64) {
	travel := max(0, width-thumbSize)
	fraction := float64(s.value-s.minimum) / float64(s.maximum-s.minimum)
	x := travel * fraction
	s.track.WidthPx(travel)
	s.fill.WidthPx(x)
	// The thumb's center follows the end of the filled track.
	s.thumb.At(x, (sliderHeight-thumbSize)/2)
}

func (s *CustomSlider) moveTo(e ui.PointerEvent) {
	width, visual := s.ActualWidth(), s.Bounds().Width
	travel := width - thumbSize
	if travel <= 0 || visual <= 0 {
		return
	}
	// LocalX uses viewport CSS pixels; map it to untransformed layout pixels.
	x := e.LocalX * width / visual
	fraction := min(max((x-thumbSize/2)/travel, 0), 1)
	s.setFromUser(s.minimum + int(math.Round(fraction*float64(s.maximum-s.minimum))))
}

func (s *CustomSlider) SetValue(value int) *CustomSlider {
	s.value = min(max(value, s.minimum), s.maximum)
	s.render(s.ActualWidth())
	return s
}

func (s *CustomSlider) Value() int { return s.value }

func (s *CustomSlider) OnChange(fn func(int)) *CustomSlider {
	s.onChange = fn
	return s
}

func (s *CustomSlider) setFromUser(value int) {
	value = min(max(value, s.minimum), s.maximum)
	if value == s.value {
		return
	}
	s.SetValue(value)
	if s.onChange != nil {
		s.onChange(s.value)
	}
}

func main() {
	ui.SetTitle("Custom RGB Slider")
	ui.SetTheme(ui.Dark)
	r := NewCustomSlider(0, 255, ui.RGB(0xEF4444)).SetValue(99)
	g := NewCustomSlider(0, 255, ui.RGB(0x22C55E)).SetValue(102)
	b := NewCustomSlider(0, 255, ui.RGB(0x3B82F6)).SetValue(241)
	preview := ui.Box().FillWidth().HeightPx(128).Radius(12)
	hex := ui.Heading("")
	refresh := func() {
		color := uint32(r.Value())<<16 | uint32(g.Value())<<8 | uint32(b.Value())
		preview.Background(ui.RGB(color))
		hex.SetText(fmt.Sprintf("#%06X", color))
	}
	channel := func(name string, color ui.Color, slider *CustomSlider) ui.Component {
		value := ui.Text(strconv.Itoa(slider.Value())).Color(color)
		slider.OnChange(func(v int) {
			value.SetText(strconv.Itoa(v))
			refresh()
		})
		return ui.Column(
			ui.Row(ui.Text(name).Color(color).Bold(), ui.Spacer(), value).Align(ui.AlignCenter),
			slider,
		).Gap(3)
	}
	refresh()
	ui.Run(ui.Container(
		ui.Card("RGB Color Picker", ui.Column(
			preview,
			hex,
			channel("R", ui.RGB(0xEF4444), r),
			channel("G", ui.RGB(0x22C55E), g),
			channel("B", ui.RGB(0x3B82F6), b),
		).Gap(12)),
	).MaxWidth(ui.Px(440)).Padding(24))
}
