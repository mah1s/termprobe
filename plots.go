package main

import (
	"image"
	"sort"
	"strconv"
	"strings"

	ui "github.com/gizak/termui/v3"
	"github.com/gizak/termui/v3/widgets"
)

const (
	defaultPlotType = "line"

	// columns of each bar and of the gap after it, a bar has to fit the value below it
	barWidth = maxNumberLength
	barGap   = 1

	// longest text returned by shortNumber
	maxNumberLength = 4

	// columns taken up by the border and the y axis labels of line and scatter plots
	plotSideColumns = 8
)

type plotType struct {
	draw func(Graphs, image.Rectangle) ui.Drawable

	// smallest size that is readable, and that termui can draw
	minSize image.Point
}

// plotTypes has each type of plot allowed in the config
var plotTypes = map[string]plotType{
	// 2 points and 2 rows for the line
	"line":    {newLinePlot, image.Pt(plotSideColumns+2, 6)},
	"scatter": {newScatterPlot, image.Pt(plotSideColumns+2, 6)},
	// 3 bars
	"bar": {newBarChart, image.Pt(2+3*barWidth+2*barGap, 6)},
	// a legend with 3 characters for each text, and a row for each slice
	"pie": {newPieChart, image.Pt(2+2*(2+3+1+percentWidth), 2+len(pieColors)+1)},
}

// plotTypeNames returns the allowed types as text, for error messages
func plotTypeNames() string {
	names := make([]string, 0, len(plotTypes))
	for name := range plotTypes {
		names = append(names, name)
	}
	sort.Strings(names)
	return strings.Join(names, ", ")
}

// newLinePlot shows the latest values over time as a line
func newLinePlot(graph Graphs, rect image.Rectangle) ui.Drawable {
	// termui needs at least two values to draw a line, so start from 0
	values := append([]float64{0, 0}, graph.Values...)

	p := newAxesPlot(graph, rect, values)
	p.PlotType = widgets.LineChart
	return p
}

// newScatterPlot shows the latest values over time as points
func newScatterPlot(graph Graphs, rect image.Rectangle) ui.Drawable {
	p := newAxesPlot(graph, rect, graph.Values)
	p.PlotType = widgets.ScatterPlot
	p.Marker = widgets.MarkerDot
	return p
}

// newAxesPlot returns what line and scatter plots have in common
func newAxesPlot(graph Graphs, rect image.Rectangle, values []float64) *widgets.Plot {
	p := widgets.NewPlot()
	p.Title = graph.Title
	p.Data = [][]float64{lastValues(values, rect.Dx()-plotSideColumns)}
	p.SetRect(rect.Min.X, rect.Min.Y, rect.Max.X, rect.Max.Y)
	p.TitleStyle.Fg = ui.ColorGreen
	p.AxesColor = ui.ColorWhite
	p.LineColors[0] = ui.ColorRed
	return p
}

// newBarChart shows the latest values over time as bars, with each value below its bar
func newBarChart(graph Graphs, rect image.Rectangle) ui.Drawable {
	b := widgets.NewBarChart()
	b.Title = graph.Title
	b.SetRect(rect.Min.X, rect.Min.Y, rect.Max.X, rect.Max.Y)
	b.TitleStyle.Fg = ui.ColorGreen
	b.BarWidth = barWidth
	b.BarGap = barGap
	// one color for all, otherwise bars would change color as they move
	b.BarColors = []ui.Color{ui.ColorRed}
	b.LabelStyles = []ui.Style{ui.NewStyle(ui.ColorWhite)}

	// the last bar does not need a gap after it
	b.Data = lastValues(graph.Values, (b.Inner.Dx()+barGap)/(barWidth+barGap))
	for _, value := range b.Data {
		b.Labels = append(b.Labels, shortNumber(value))
		if value > b.MaxVal {
			b.MaxVal = value
		}
	}
	// termui would divide by 0 if all values are 0
	if b.MaxVal == 0 {
		b.MaxVal = 1
	}
	// termui does not fit numbers inside bars to their width, labels are used instead
	b.NumFormatter = func(float64) string { return "" }
	return b
}

// shortNumber formats a value in up to maxNumberLength characters, such as 87.5, 1234, 12k or 1.2M
func shortNumber(value float64) string {
	if value > 0 && value < 0.005 {
		return "<.01"
	}
	for _, unit := range []string{"", "k", "M", "G", "T"} {
		for decimals := 2; decimals >= 0; decimals-- {
			number := strconv.FormatFloat(value, 'f', decimals, 64)
			if decimals > 0 {
				number = strings.TrimRight(strings.TrimRight(number, "0"), ".")
			}
			if len(number+unit) <= maxNumberLength {
				return number + unit
			}
		}
		value /= 1000
	}
	return "huge"
}
