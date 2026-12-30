package ui

import (
	"fmt"

	"math"
	"strconv"
	"strings"
)

// ChartKind selects the chart geometry.
type ChartKind string

const (
	ChartLine    ChartKind = "line"
	ChartArea    ChartKind = "area"
	ChartBar     ChartKind = "bar"
	ChartScatter ChartKind = "scatter"
	ChartPie     ChartKind = "pie"
	ChartDonut   ChartKind = "donut"
)

// ChartPoint contains a numeric scatter-plot coordinate.
type ChartPoint struct{ X, Y float64 }

// ChartSeries uses Values for categorical charts and Points for scatter plots.
// NaN and Inf values are treated as missing. Color optionally overrides the theme
// with a hexadecimal RGB color (#RGB or #RRGGBB).
type ChartSeries struct {
	Name, Color string
	Values      []float64
	Points      []ChartPoint
}

// ChartSlice represents one nonnegative contribution to a pie or donut.
type ChartSlice struct {
	Label string
	Value float64
	Color string
}

// ChartProps configures a native SVG chart. Width and Height describe
// its logical SVG viewport, not CSS pixels.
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

type chartTick struct {
	Pos         float64
	Label, Full string
}
type chartPath struct {
	D, Color string
	Area     bool
}
type chartDot struct {
	X, Y, R        float64
	Color, Tooltip string
}
type chartBarRect struct {
	X, Y, W, H     float64
	Color, Tooltip string
}
type chartSector struct{ D, Color, Tooltip string }
type chartLegend struct{ Name, Color, Detail string }
type chartModel struct {
	Kind                           ChartKind
	Width, Height                  int
	Title, Description             string
	Empty                          bool
	Left, Right, Top, Bottom, Zero float64
	ShowZero                       bool
	XTicks, YTicks                 []chartTick
	Paths                          []chartPath
	Dots                           []chartDot
	Bars                           []chartBarRect
	Sectors                        []chartSector
	Legends                        []chartLegend
	CenterX, CenterY               float64
	CenterText                     string
	Headers                        []string
	Rows                           [][]string
}
type chartDomain struct {
	Low, High, Step float64
	Ticks           []float64
}

func chartNumber(v float64) string {
	if !chartFinite(v) {
		return "—"
	}
	if v == 0 {
		return "0"
	}
	return strconv.FormatFloat(v, 'g', 7, 64)
}
func chartExact(v float64) string {
	if !chartFinite(v) {
		return "—"
	}
	if v == 0 {
		return "0"
	}
	return strconv.FormatFloat(v, 'g', -1, 64)
}
func chartCoord(v float64) string {
	if !chartFinite(v) {
		return "0"
	}
	if math.Abs(v) < 0.00005 {
		return "0"
	}
	return strconv.FormatFloat(v, 'f', 3, 64)
}
func chartFinite(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }
func chartKind(k ChartKind) ChartKind {
	switch k {
	case ChartLine, ChartArea, ChartBar, ChartScatter, ChartPie, ChartDonut:
		return k
	}
	return ChartLine
}
func chartPalette(color string, i int) string {
	if (len(color) == 4 || len(color) == 7) && color[0] == '#' {
		valid := true
		for _, c := range color[1:] {
			if !strings.ContainsRune("0123456789abcdefABCDEF", c) {
				valid = false
				break
			}
		}
		if valid {
			return color
		}
	}
	return fmt.Sprintf("var(--lu-chart-%d)", i%8+1)
}
func chartSeriesName(s ChartSeries, i int) string {
	return fallback(s.Name, fmt.Sprintf("Series %d", i+1))
}
func chartLabel(labels []string, i int) string {
	if i < len(labels) && labels[i] != "" {
		return labels[i]
	}
	return strconv.Itoa(i + 1)
}
func chartTruncate(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n-1]) + "…"
}
func chartWithUnit(s, unit string) string {
	if unit == "" || s == "—" {
		return s
	}
	return s + unit
}
func chartValue(v float64, unit string) string     { return chartWithUnit(chartExact(v), unit) }
func chartTickValue(v float64, unit string) string { return chartWithUnit(chartNumber(v), unit) }
func chartPointText(name, label string, y float64, unit string) string {
	return name + " · " + label + ": " + chartValue(y, unit)
}
func chartViewport(p ChartProps) (int, int) {
	w, h := p.Width, p.Height
	if w <= 0 {
		w = 560
	}
	if h <= 0 {
		h = 250
	}
	return clamp(w, 320, 1600), clamp(h, 180, 900)
}

// Nice ticks use a standard 1/2/2.5/5 step sequence. Ratios are evaluated
// relative to the larger endpoint to avoid overflow on wide domains.
func chartNiceDomain(low, high float64, includeZero bool) chartDomain {
	if !chartFinite(low) || !chartFinite(high) {
		return chartDomain{0, 1, .25, []float64{0, .25, .5, .75, 1}}
	}
	if includeZero {
		low = min(low, 0)
		high = max(high, 0)
	}
	if low == high {
		pad := math.Abs(low) * .1
		if pad == 0 || !chartFinite(pad) {
			pad = 1
		}
		low, high = low-pad, high+pad
		if !chartFinite(low) {
			low = -math.MaxFloat64
		}
		if !chartFinite(high) {
			high = math.MaxFloat64
		}
		if includeZero && low < 0 && high > 0 {
			low = 0
		}
	}
	span := high - low
	// Support very large/small ranges without invalid SVG coordinates.
	if !chartFinite(span) || span <= 0 {
		return chartFallbackDomain(low, high)
	}
	rough := span / 4
	if rough <= 0 {
		return chartFallbackDomain(low, high)
	}
	exp := math.Pow(10, math.Floor(math.Log10(rough)))
	if exp <= 0 || !chartFinite(exp) {
		return chartFallbackDomain(low, high)
	}
	step := exp * 10
	for _, f := range []float64{1, 2, 2.5, 5, 10} {
		candidate := exp * f
		if candidate >= rough {
			step = candidate
			break
		}
	}
	if !chartFinite(step) || step <= 0 {
		return chartFallbackDomain(low, high)
	}
	lower, upper := math.Floor(low/step)*step, math.Ceil(high/step)*step
	if !chartFinite(lower) || !chartFinite(upper) || lower >= upper {
		return chartFallbackDomain(low, high)
	}
	count := int(math.Round((upper - lower) / step))
	if count < 1 || count > 12 {
		return chartFallbackDomain(low, high)
	}
	ticks := make([]float64, 0, count+1)
	for i := 0; i <= count; i++ {
		v := lower + float64(i)*step
		if math.Abs(v) < step*1e-9 {
			v = 0
		}
		ticks = append(ticks, v)
	}
	return chartDomain{lower, upper, step, ticks}
}
func chartFallbackDomain(low, high float64) chartDomain {
	if low == high {
		if low > 0 {
			low = 0
		} else if low < 0 {
			high = 0
		} else {
			high = 1
		}
	}
	ticks := []float64{low}
	for i := 1; i < 4; i++ {
		f := float64(i) / 4
		ticks = append(ticks, low*(1-f)+high*f)
	}
	ticks = append(ticks, high)
	return chartDomain{Low: low, High: high, Ticks: ticks}
}
func (d chartDomain) ratio(v float64) float64 {
	scale := max(math.Abs(d.Low), math.Abs(d.High))
	if scale == 0 {
		return .5
	}
	den := d.High/scale - d.Low/scale
	if den == 0 || !chartFinite(den) {
		return .5
	}
	return min(1, max(0, (v/scale-d.Low/scale)/den))
}
func (m chartModel) chartX(d chartDomain, v float64) float64 {
	return m.Left + d.ratio(v)*(m.Right-m.Left)
}
func (m chartModel) chartY(d chartDomain, v float64) float64 {
	return m.Bottom - d.ratio(v)*(m.Bottom-m.Top)
}
func chartCategoryX(m chartModel, index, n int, band bool) float64 {
	width := m.Right - m.Left
	if band {
		return m.Left + (float64(index)+.5)*width/float64(max(n, 1))
	}
	if n <= 1 {
		return m.Left + width/2
	}
	return m.Left + float64(index)*width/float64(n-1)
}
func chartMove(x, y float64) string    { return "M" + chartCoord(x) + " " + chartCoord(y) }
func chartLineTo(x, y float64) string  { return "L" + chartCoord(x) + " " + chartCoord(y) }
func chartViewBox(m chartModel) string { return fmt.Sprintf("0 0 %d %d", m.Width, m.Height) }
func chartAnchor(index, n int) string {
	if index == 0 && n > 1 {
		return "start"
	}
	if index == n-1 && n > 1 {
		return "end"
	}
	return "middle"
}

func buildChart(p ChartProps) chartModel {
	kind := chartKind(p.Kind)
	w, h := chartViewport(p)
	m := chartModel{Kind: kind, Width: w, Height: h, Title: fallback(p.Title, string(kind)+" chart"), Description: p.Description}
	if kind == ChartPie || kind == ChartDonut {
		return buildPie(p, m)
	}
	n := len(p.Labels)
	low, high := math.Inf(1), math.Inf(-1)
	minX, maxX := math.Inf(1), math.Inf(-1)
	for _, series := range p.Series {
		if kind == ChartScatter {
			for _, point := range series.Points {
				if chartFinite(point.X) && chartFinite(point.Y) {
					low = min(low, point.Y)
					high = max(high, point.Y)
					minX = min(minX, point.X)
					maxX = max(maxX, point.X)
				}
			}
		} else {
			n = max(n, len(series.Values))
			for _, v := range series.Values {
				if chartFinite(v) {
					low = min(low, v)
					high = max(high, v)
				}
			}
		}
	}
	if !chartFinite(low) || !chartFinite(high) {
		m.Empty = true
		return m
	}
	yDomain := chartNiceDomain(low, high, kind == ChartArea || kind == ChartBar)
	xDomain := chartNiceDomain(minX, maxX, false)
	m.Left, m.Top, m.Right, m.Bottom = 56, 19, float64(w)-21, float64(h)-37
	if p.XLabel != "" {
		m.Bottom -= 15
	}
	maxYChars := 0
	for _, tick := range yDomain.Ticks {
		maxYChars = max(maxYChars, len([]rune(chartTickValue(tick, p.Unit))))
	}
	m.Left = max(m.Left, min(float64(w)*.28, float64(maxYChars)*7+11))
	if p.YLabel != "" {
		m.Left += 16
	}
	if m.Left >= m.Right-30 {
		m.Left = m.Right - 30
	}
	for _, tick := range yDomain.Ticks {
		text := chartTickValue(tick, p.Unit)
		m.YTicks = append(m.YTicks, chartTick{m.chartY(yDomain, tick), text, text})
	}
	m.Zero = m.chartY(yDomain, 0)
	m.ShowZero = yDomain.Low < 0 && yDomain.High > 0
	if kind == ChartScatter {
		for _, tick := range xDomain.Ticks {
			text := chartTickValue(tick, p.XUnit)
			m.XTicks = append(m.XTicks, chartTick{m.chartX(xDomain, tick), text, text})
		}
	} else {
		// Budget tick labels by viewport width and always retain the final category.
		budget := max(2, int((m.Right-m.Left)/72))
		stride := max(1, (n-1+budget-2)/(budget-1))
		for i := 0; i < n; i++ {
			if i%stride != 0 && i != n-1 {
				continue
			}
			if i != n-1 && n-1-i < stride && i != 0 {
				continue
			}
			label := chartLabel(p.Labels, i)
			limit := 12
			if n == 1 {
				limit = 24
			}
			m.XTicks = append(m.XTicks, chartTick{chartCategoryX(m, i, n, kind == ChartBar), chartTruncate(label, limit), label})
		}
	}
	if p.ShowData {
		if kind == ChartScatter {
			m.Headers = []string{"Series", "X" + p.XUnit, "Y" + p.Unit}
		} else {
			m.Headers = []string{"Category"}
			for i, s := range p.Series {
				m.Headers = append(m.Headers, chartSeriesName(s, i))
			}
			for i := 0; i < n; i++ {
				row := []string{chartLabel(p.Labels, i)}
				for _, s := range p.Series {
					value := "—"
					if i < len(s.Values) {
						value = chartValue(s.Values[i], p.Unit)
					}
					row = append(row, value)
				}
				m.Rows = append(m.Rows, row)
			}
		}
	}
	for si, series := range p.Series {
		color, name := chartPalette(series.Color, si), chartSeriesName(series, si)
		m.Legends = append(m.Legends, chartLegend{Name: name, Color: color})
		if kind == ChartScatter {
			for _, point := range series.Points {
				if !chartFinite(point.X) || !chartFinite(point.Y) {
					continue
				}
				tooltip := name + " · X: " + chartValue(point.X, p.XUnit) + ", Y: " + chartValue(point.Y, p.Unit)
				m.Dots = append(m.Dots, chartDot{m.chartX(xDomain, point.X), m.chartY(yDomain, point.Y), 4, color, tooltip})
				if p.ShowData {
					m.Rows = append(m.Rows, []string{name, chartValue(point.X, p.XUnit), chartValue(point.Y, p.Unit)})
				}
			}
			continue
		}
		if kind == ChartBar {
			band := (m.Right - m.Left) / float64(max(n, 1))
			group := min(band*.78, 60)
			slot := group / float64(max(len(p.Series), 1))
			actual := max(.1, slot*.89)
			for i, v := range series.Values {
				if !chartFinite(v) {
					continue
				}
				cx := chartCategoryX(m, i, n, true)
				x := cx - group/2 + float64(si)*slot + (slot-actual)/2
				y := m.chartY(yDomain, v)
				// Keep zero values visible as a one-unit baseline marker.
				m.Bars = append(m.Bars, chartBarRect{x, min(y, m.Zero), actual, math.Abs(y - m.Zero), color, chartPointText(name, chartLabel(p.Labels, i), v, p.Unit)})
			}
			continue
		}
		// A missing value splits the path and area instead of bridging the gap.
		var line, area strings.Builder
		startX, lastX := 0.0, 0.0
		inRun := false
		finish := func() {
			if inRun && kind == ChartArea {
				area.WriteString(chartLineTo(lastX, m.Zero))
				area.WriteString(chartLineTo(startX, m.Zero))
				area.WriteString("Z")
			}
			inRun = false
		}
		for i, v := range series.Values {
			if !chartFinite(v) {
				finish()
				continue
			}
			x, y := chartCategoryX(m, i, n, false), m.chartY(yDomain, v)
			if !inRun {
				line.WriteString(chartMove(x, y))
				area.WriteString(chartMove(x, y))
				startX = x
				inRun = true
			} else {
				line.WriteString(chartLineTo(x, y))
				area.WriteString(chartLineTo(x, y))
			}
			lastX = x
			m.Dots = append(m.Dots, chartDot{x, y, 3.25, color, chartPointText(name, chartLabel(p.Labels, i), v, p.Unit)})
		}
		finish()
		if kind == ChartArea && area.Len() > 0 {
			m.Paths = append(m.Paths, chartPath{area.String(), color, true})
		}
		if line.Len() > 0 {
			m.Paths = append(m.Paths, chartPath{line.String(), color, false})
		}
	}
	return m
}

func chartArc(cx, cy, r, angle float64) (float64, float64) {
	return cx + r*math.Cos(angle), cy + r*math.Sin(angle)
}
func chartArcCommand(r float64, large, sweep int, x, y float64) string {
	return fmt.Sprintf("A%s %s 0 %d %d %s %s", chartCoord(r), chartCoord(r), large, sweep, chartCoord(x), chartCoord(y))
}
func chartSectorPath(cx, cy, outer, inner, start, end float64) string {
	span := end - start
	sx, sy := chartArc(cx, cy, outer, start)
	ex, ey := chartArc(cx, cy, outer, end)
	d := chartMove(sx, sy)
	if span >= 2*math.Pi-1e-9 {
		midX, midY := chartArc(cx, cy, outer, start+math.Pi)
		d += chartArcCommand(outer, 0, 1, midX, midY) + chartArcCommand(outer, 0, 1, sx, sy)
		if inner > 0 {
			ix, iy := chartArc(cx, cy, inner, start)
			mx, my := chartArc(cx, cy, inner, start+math.Pi)
			d += chartLineTo(ix, iy) + chartArcCommand(inner, 0, 0, mx, my) + chartArcCommand(inner, 0, 0, ix, iy)
		}
		return d + "Z"
	}
	large := 0
	if span > math.Pi {
		large = 1
	}
	d += chartArcCommand(outer, large, 1, ex, ey)
	if inner <= 0 {
		return d + chartLineTo(cx, cy) + "Z"
	}
	ix, iy := chartArc(cx, cy, inner, end)
	isx, isy := chartArc(cx, cy, inner, start)
	return d + chartLineTo(ix, iy) + chartArcCommand(inner, large, 0, isx, isy) + "Z"
}
func buildPie(p ChartProps, m chartModel) chartModel {
	slices := p.Slices
	if len(slices) == 0 && len(p.Series) > 0 {
		slices = make([]ChartSlice, 0, len(p.Series[0].Values))
		for i, v := range p.Series[0].Values {
			slices = append(slices, ChartSlice{Label: chartLabel(p.Labels, i), Value: v})
		}
	}
	largest := 0.0
	for _, s := range slices {
		if chartFinite(s.Value) && s.Value > 0 {
			largest = max(largest, s.Value)
		}
	}
	if largest <= 0 {
		m.Empty = true
		return m
	}
	scaledTotal := 0.0
	for _, s := range slices {
		if chartFinite(s.Value) && s.Value > 0 {
			scaledTotal += s.Value / largest
		}
	}
	m.CenterX, m.CenterY = float64(m.Width)/2, float64(m.Height)/2
	outer := max(1, min(float64(m.Height), float64(m.Width))/2-14)
	inner := 0.0
	if m.Kind == ChartDonut {
		inner = outer * .64
		total := scaledTotal * largest
		if chartFinite(total) {
			m.CenterText = chartTickValue(total, p.Unit)
		}
	}
	if p.ShowData {
		m.Headers = []string{"Category", "Value", "Share"}
	}
	start := -math.Pi / 2
	for i, s := range slices {
		if !chartFinite(s.Value) || s.Value <= 0 {
			continue
		}
		proportion := (s.Value / largest) / scaledTotal
		end := start + proportion*2*math.Pi
		if end > start {
			color, label := chartPalette(s.Color, i), fallback(s.Label, fmt.Sprintf("Category %d", i+1))
			share := strconv.FormatFloat(proportion*100, 'f', 1, 64) + "%"
			detail := chartValue(s.Value, p.Unit) + " · " + share
			m.Sectors = append(m.Sectors, chartSector{chartSectorPath(m.CenterX, m.CenterY, outer, inner, start, end), color, label + ": " + detail})
			m.Legends = append(m.Legends, chartLegend{label, color, detail})
			if p.ShowData {
				m.Rows = append(m.Rows, []string{label, chartValue(s.Value, p.Unit), share})
			}
		}
		start = end
	}
	return m
}

// chartTickAnchor centers categorical band labels and aligns outer axis ticks.
func chartTickAnchor(k ChartKind, i, n int) string {
	if k == ChartBar {
		return "middle"
	}
	return chartAnchor(i, n)
}
func chartYLabelTransform(m chartModel) string {
	return "rotate(-90 12 " + chartCoord((m.Top+m.Bottom)/2) + ")"
}
