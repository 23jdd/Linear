//go:build js && wasm

package main

import (
	"strconv"

	ui "github.com/23jdd/Linear"
)

// Meter is a custom component. It embeds a Box and retains references to its
// own children, so only the affected child is changed when the value changes.
type Meter struct {
	*ui.BoxWidget
	fill  *ui.BoxWidget
	label *ui.TextWidget
	value int
}

func NewMeter() *Meter {
	fill := ui.Box().Height(ui.Percent(100)).Background(ui.RGB(0x6366F1)).At(0, 0)
	label := ui.Text("0%").Color(ui.RGB(0xFFFFFF)).Bold().At(12, 9)
	return &Meter{
		BoxWidget: ui.Box(fill, label).
			HeightPx(38).
			FillWidth().
			Background(ui.RGB(0x272A34)).
			Border(1, ui.RGB(0x4A4D60)).
			Radius(8).
			Clip(true),
		fill: fill, label: label,
	}
}

func (m *Meter) SetValue(v int) *Meter {
	m.value = min(max(v, 0), 100)
	m.fill.Width(ui.Percent(float64(m.value)))
	m.label.SetText(strconv.Itoa(m.value) + "%")
	return m
}

func main() {
	ui.SetTitle("Linear - Custom widgets")
	meter := NewMeter().SetValue(42)
	overflowing := ui.Box(
		ui.Box().WidthPx(108).HeightPx(108).Radius(54).
			Background(ui.RGB(0x6366F1)).At(72, -10),
		ui.Text("Box").Bold().At(12, 12),
	).WidthPx(150).HeightPx(88).Radius(14).
		Border(1, ui.RGB(0x80849B)).Clip(true)
	shapes := []ui.ClipShape{
		{},
		ui.CircleClip(ui.Percent(48), ui.Percent(50), ui.Percent(50)),
		ui.EllipseClip(ui.Percent(48), ui.Percent(36), ui.Percent(50), ui.Percent(50)),
		ui.PolygonClip(
			ui.ClipPoint{X: ui.Percent(50), Y: ui.Percent(0)},
			ui.ClipPoint{X: ui.Percent(100), Y: ui.Percent(100)},
			ui.ClipPoint{X: ui.Percent(0), Y: ui.Percent(100)},
		),
		ui.InsetClip(ui.Px(10), ui.Px(24), ui.Px(10), ui.Px(24)),
	}
	shaped := ui.Box(ui.Text("Clip path").Color(ui.RGB(0xFFFFFF)).At(38, 46)).
		WidthPx(150).HeightPx(108).Background(ui.RGB(0x6366F1)).ClipPath(shapes[1])
	shapeOptions := []ui.Option{
		{Value: "0", Label: "None"},
		{Value: "1", Label: "Circle"},
		{Value: "2", Label: "Ellipse"},
		{Value: "3", Label: "Triangle"},
		{Value: "4", Label: "Inset"},
	}
	ui.Run(ui.Container(
		ui.Card("Custom meter",
			ui.Column(
				meter,
				ui.Slider("Value").Range(0, 100).SetValue(42).OnChange(func(v float64) {
					meter.SetValue(int(v))
				}),
			).Gap(12),
		),
		ui.Card("Rounded clipping",
			ui.Column(overflowing, ui.Switch("Clip").SetChecked(true).OnChange(func(v bool) {
				overflowing.Clip(v)
			})).Gap(12),
		),
		ui.Card("Clip path",
			ui.Column(shaped, ui.Select("Shape", shapeOptions...).SetValue("1").OnChange(func(v string) {
				if i, err := strconv.Atoi(v); err == nil && i >= 0 && i < len(shapes) {
					shaped.ClipPath(shapes[i])
				}
			})).Gap(12),
		),
	).MaxWidth(ui.Px(480)).Padding(24))
}
