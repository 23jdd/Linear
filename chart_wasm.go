//go:build js && wasm

package ui

import (
	"github.com/23jdd/dom"
	"strconv"
)

type ChartWidget struct {
	*Widget[*ChartWidget]
	props ChartProps
}

func Chart(kind ChartKind) *ChartWidget {
	w := &ChartWidget{props: ChartProps{Kind: kind}}
	w.Widget = widget(dom.Create("figure").Class("lu-chart"), w)
	w.draw()
	return w
}
func cloneChart(p ChartProps) ChartProps {
	p.Labels = append([]string(nil), p.Labels...)
	p.Series = append([]ChartSeries(nil), p.Series...)
	for i := range p.Series {
		p.Series[i].Values = append([]float64(nil), p.Series[i].Values...)
		p.Series[i].Points = append([]ChartPoint(nil), p.Series[i].Points...)
	}
	p.Slices = append([]ChartSlice(nil), p.Slices...)
	return p
}
func (w *ChartWidget) SetData(p ChartProps) *ChartWidget { w.props = cloneChart(p); w.draw(); return w }
func (w *ChartWidget) SetKind(v ChartKind) *ChartWidget  { w.props.Kind = v; w.draw(); return w }
func (w *ChartWidget) SetTitle(v string) *ChartWidget    { w.props.Title = v; w.draw(); return w }
func (w *ChartWidget) SetDescription(v string) *ChartWidget {
	w.props.Description = v
	w.draw()
	return w
}
func (w *ChartWidget) SetLabels(v ...string) *ChartWidget {
	w.props.Labels = append([]string(nil), v...)
	w.draw()
	return w
}
func (w *ChartWidget) SetSeries(v ...ChartSeries) *ChartWidget {
	w.props.Series = cloneChart(ChartProps{Series: v}).Series
	w.draw()
	return w
}
func (w *ChartWidget) SetSlices(v ...ChartSlice) *ChartWidget {
	w.props.Slices = append([]ChartSlice(nil), v...)
	w.draw()
	return w
}
func (w *ChartWidget) Viewport(width, height int) *ChartWidget {
	w.props.Width = width
	w.props.Height = height
	w.draw()
	return w
}
func (w *ChartWidget) Axes(x, y string) *ChartWidget {
	w.props.XLabel = x
	w.props.YLabel = y
	w.draw()
	return w
}
func (w *ChartWidget) Units(x, y string) *ChartWidget {
	w.props.XUnit = x
	w.props.Unit = y
	w.draw()
	return w
}
func (w *ChartWidget) ShowLegend(v bool) *ChartWidget { w.props.HideLegend = !v; w.draw(); return w }
func (w *ChartWidget) ShowGrid(v bool) *ChartWidget   { w.props.HideGrid = !v; w.draw(); return w }
func (w *ChartWidget) ShowData(v bool) *ChartWidget   { w.props.ShowData = v; w.draw(); return w }
func svgNode(tag string) dom.Element                  { return dom.CreateNS("http://www.w3.org/2000/svg", tag) }
func chartSVGText(x, y float64, s, class string) dom.Element {
	return svgNode("text").Class(class).Attr("x", chartCoord(x)).Attr("y", chartCoord(y)).Text(s)
}
func markTitle(el dom.Element, t string) dom.Element {
	return el.Attr("tabindex", "0").Attr("aria-label", t).Children(svgNode("title").Text(t))
}
func (w *ChartWidget) draw() {
	p := w.props
	m := buildChart(p)
	clearComponentChildren(w.node).Attr("data-lu-chart", string(m.Kind))
	if p.Title != "" || p.Description != "" {
		c := dom.Create("figcaption").Class("lu-chart-caption")
		if p.Title != "" {
			c.Children(dom.Strong().Text(p.Title))
		}
		if p.Description != "" {
			c.Children(dom.P().Text(p.Description))
		}
		w.node.Children(c)
	}
	if m.Empty {
		w.node.Children(div("lu-chart-empty").Attr("role", "status").Text("No data to display"))
		return
	}
	svg := dom.Svg().Class("lu-chart-svg").Attr("viewBox", chartViewBox(m)).Attr("role", "img").Attr("aria-label", m.Title).Children(svgNode("title").Text(m.Title))
	if m.Description != "" {
		svg.Children(svgNode("desc").Text(m.Description))
	}
	if m.Kind == ChartPie || m.Kind == ChartDonut {
		for _, sector := range m.Sectors {
			svg.Children(markTitle(dom.Path().Class("lu-chart-sector").Attr("d", sector.D).Attr("fill", sector.Color).Attr("fill-rule", "evenodd").Attr("data-chart-mark", "sector"), sector.Tooltip))
		}
		if m.Kind == ChartDonut && m.CenterText != "" {
			svg.Children(chartSVGText(m.CenterX, m.CenterY-10, "Total", "lu-chart-center-label").Attr("text-anchor", "middle"), chartSVGText(m.CenterX, m.CenterY+13, m.CenterText, "lu-chart-center-value").Attr("text-anchor", "middle"))
		}
	} else {
		for _, tick := range m.YTicks {
			if !p.HideGrid {
				svg.Children(svgNode("line").Class("lu-chart-grid").Attr("x1", chartCoord(m.Left)).Attr("x2", chartCoord(m.Right)).Attr("y1", chartCoord(tick.Pos)).Attr("y2", chartCoord(tick.Pos)))
			}
			svg.Children(chartSVGText(m.Left-9, tick.Pos, tick.Label, "lu-chart-tick").Attr("text-anchor", "end").Attr("dominant-baseline", "middle"))
		}
		if m.ShowZero {
			svg.Children(svgNode("line").Class("lu-chart-zero").Attr("x1", chartCoord(m.Left)).Attr("x2", chartCoord(m.Right)).Attr("y1", chartCoord(m.Zero)).Attr("y2", chartCoord(m.Zero)))
		}
		for i, tick := range m.XTicks {
			svg.Children(chartSVGText(tick.Pos, m.Bottom+19, tick.Label, "lu-chart-tick").Attr("text-anchor", chartTickAnchor(m.Kind, i, len(m.XTicks))).Children(svgNode("title").Text(tick.Full)))
		}
		if p.XLabel != "" {
			svg.Children(chartSVGText((m.Left+m.Right)/2, float64(m.Height)-3, p.XLabel, "lu-chart-axis-label").Attr("text-anchor", "middle"))
		}
		if p.YLabel != "" {
			svg.Children(chartSVGText(12, (m.Top+m.Bottom)/2, p.YLabel, "lu-chart-axis-label").Attr("text-anchor", "middle").Attr("transform", chartYLabelTransform(m)))
		}
		for _, path := range m.Paths {
			if path.Area {
				svg.Children(dom.Path().Class("lu-chart-area").Attr("d", path.D).Attr("fill", path.Color).Attr("data-chart-mark", "area"))
			}
		}
		for _, path := range m.Paths {
			if !path.Area {
				svg.Children(dom.Path().Class("lu-chart-line").Attr("d", path.D).Attr("stroke", path.Color).Attr("fill", "none").Attr("data-chart-mark", "line"))
			}
		}
		for _, bar := range m.Bars {
			svg.Children(markTitle(svgNode("rect").Class("lu-chart-bar").Attr("x", chartCoord(bar.X)).Attr("y", chartCoord(bar.Y)).Attr("width", chartCoord(bar.W)).Attr("height", chartCoord(bar.H)).Attr("rx", "2").Attr("fill", bar.Color).Attr("data-chart-mark", "bar"), bar.Tooltip))
		}
		for _, dot := range m.Dots {
			svg.Children(markTitle(svgNode("circle").Class("lu-chart-dot").Attr("cx", chartCoord(dot.X)).Attr("cy", chartCoord(dot.Y)).Attr("r", chartCoord(dot.R)).Attr("fill", dot.Color).Attr("data-chart-mark", "point"), dot.Tooltip))
		}
	}
	w.node.Children(svg)
	if !p.HideLegend && len(m.Legends) > 0 {
		legend := div("lu-chart-legend")
		for _, item := range m.Legends {
			row := div("lu-chart-legend-item").Children(span("lu-chart-legend-marker").UnsafeCSS("background", item.Color), span().Text(item.Name))
			if item.Detail != "" {
				row.Children(span("lu-chart-legend-detail").Text(item.Detail))
			}
			legend.Children(row)
		}
		w.node.Children(legend)
	}
	if p.ShowData && len(m.Rows) > 0 {
		w.node.Children(dom.Details().Class("lu-chart-data").Children(dom.Summary().Text("View data"), Table(m.Headers...).SetRows(m.Rows...).Caption(m.Title).element()))
	}
}
func (w *ChartWidget) MarkCount() int { return len(w.node.QueryAll("[data-chart-mark]")) }
func (w *ChartWidget) SetSeriesValue(series, index int, value float64) *ChartWidget {
	if series >= 0 && series < len(w.props.Series) && index >= 0 && index < len(w.props.Series[series].Values) {
		w.props.Series[series].Values[index] = value
		w.draw()
	}
	return w
}

// Keep the logical SVG rendering size independently configurable from CSS Width/Height.
func (w *ChartWidget) ViewportSize() string {
	a, b := chartViewport(w.props)
	return strconv.Itoa(a) + "x" + strconv.Itoa(b)
}
