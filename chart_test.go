package ui

import (
	"math"
	"testing"
)

func TestChartGeometry(t *testing.T) {
	cases := []struct {
		name  string
		props ChartProps
		check func(chartModel) bool
	}{
		{"line", ChartProps{Kind: ChartLine, Series: []ChartSeries{{Values: []float64{1, 2, math.NaN(), 4, 5}}}}, func(m chartModel) bool { return !m.Empty && len(m.Dots) == 4 && len(m.Paths) >= 1 }},
		{"area", ChartProps{Kind: ChartArea, Series: []ChartSeries{{Values: []float64{1, 4, 2}}}}, func(m chartModel) bool { return !m.Empty && len(m.Paths) >= 1 }},
		{"bar", ChartProps{Kind: ChartBar, Series: []ChartSeries{{Values: []float64{-3, 5}}}}, func(m chartModel) bool { return !m.Empty && m.ShowZero && len(m.Bars) == 2 }},
		{"scatter", ChartProps{Kind: ChartScatter, Series: []ChartSeries{{Points: []ChartPoint{{1, 2}, {3, 5}}}}}, func(m chartModel) bool { return !m.Empty && len(m.Dots) == 2 }},
		{"pie", ChartProps{Kind: ChartPie, Slices: []ChartSlice{{Label: "all", Value: 10}}}, func(m chartModel) bool { return !m.Empty && len(m.Sectors) == 1 && m.Sectors[0].D != "" }},
		{"donut", ChartProps{Kind: ChartDonut, Slices: []ChartSlice{{Label: "A", Value: 5}, {Label: "B", Value: 10}}}, func(m chartModel) bool { return !m.Empty && len(m.Sectors) == 2 }},
		{"empty", ChartProps{Kind: ChartLine}, func(m chartModel) bool { return m.Empty }},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			if !tt.check(buildChart(tt.props)) {
				t.Fatal("unexpected chart geometry")
			}
		})
	}
}
