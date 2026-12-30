//go:build js && wasm

package ui_test

import (
	"strconv"
	"testing"

	ui "github.com/23jdd/Linear"
)

func TestImperativeCounter(t *testing.T) {
	count := 0
	label := ui.Label("0")
	button := ui.Button("Increase").WidthPx(120).Variant(ui.Secondary).OnClick(func() {
		count++
		label.SetText(strconv.Itoa(count))
	})
	ui.Mount(ui.Stack(label, button))
	button.Click().Click()
	if count != 2 || label.Text() != "2" {
		t.Fatalf("click did not update label: %d %q", count, label.Text())
	}
	button.SetEnabled(false).Click()
	if count != 2 {
		t.Fatal("disabled button triggered a callback")
	}
}

func TestDirectWidgetValues(t *testing.T) {
	field := ui.Input("Name").SetValue("Alex")
	choice := ui.Radio("A").SetChecked(true)
	progress := ui.Progress(0).SetValue(42)
	tabs := ui.Tabs(ui.Tab{Label: "A", Content: ui.Text("A")}, ui.Tab{Label: "B", Content: ui.Text("B")}).SetActive(1)
	chart := ui.Chart(ui.ChartBar).SetLabels("A", "B").SetSeries(ui.ChartSeries{Values: []float64{1, 2}})
	ui.Mount(ui.Stack(field, choice, progress, tabs, chart))
	if field.Value() != "Alex" || !choice.IsChecked() || progress.Value() != 42 || tabs.Active() != 1 || chart.MarkCount() != 2 {
		t.Fatal("direct widget changes did not persist")
	}
	chart.SetSeriesValue(0, 0, 22)
	if chart.MarkCount() != 2 {
		t.Fatal("updating chart data changed bar count")
	}
}

// An application can implement its own typed controls without any DOM imports.
type customCounter struct {
	*ui.BoxWidget
	label *ui.TextWidget
	value int
}

func (w *customCounter) SetValue(v int) {
	w.value = v
	w.label.SetText(strconv.Itoa(v))
}

var _ ui.Component = (*customCounter)(nil)

func TestCustomBoxWidget(t *testing.T) {
	label := ui.Text("0")
	w := &customCounter{
		BoxWidget: ui.Box(label).Radius(8).Clip(true),
		label:     label,
	}
	button := ui.Button("Increase").OnClick(func() { w.SetValue(w.value + 1) })
	ui.Mount(ui.Row(w, button))
	button.Click()
	if label.Text() != "1" || w.value != 1 {
		t.Fatal("custom widget did not update")
	}
}
