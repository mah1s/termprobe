package main

import (
	"image"
	"strings"
	"testing"

	ui "github.com/gizak/termui/v3"
)

// draw returns the text that a type of plot draws, one string for each row
func draw(plotType string, values []float64, rect image.Rectangle) []string {
	return drawGraph(plotType, Graphs{Title: "T", Values: values}, rect)
}

func drawGraph(plotType string, graph Graphs, rect image.Rectangle) []string {
	drawable := plotTypes[plotType].draw(graph, rect)
	buf := ui.NewBuffer(drawable.GetRect())
	drawable.Draw(buf)

	var rows []string
	for y := rect.Min.Y; y < rect.Max.Y; y++ {
		row := ""
		for x := rect.Min.X; x < rect.Max.X; x++ {
			if cell := buf.GetCell(image.Pt(x, y)); cell.Rune == 0 {
				row += " "
			} else {
				row += string(cell.Rune)
			}
		}
		rows = append(rows, row)
	}
	return rows
}

// termui can panic or hang on unusual data and sizes, so every type should be able to draw these
func TestPlotTypesDrawUnusualData(t *testing.T) {
	many := make([]float64, maxValues)
	for i := range many {
		many[i] = float64(i)
	}
	data := map[string][]float64{
		"none": nil, "one": {5}, "zero": {0}, "zeros": {0, 0, 0}, "tiny": {1e-300, 0}, "huge": {1e300, 1}, "many": many,
	}

	for plotType := range plotTypes {
		smallest := image.Rectangle{Max: plotTypes[plotType].minSize}
		rects := []image.Rectangle{smallest, image.Rect(5, 3, 85, 27)}
		for name, values := range data {
			for _, rect := range rects {
				t.Run(plotType+"/"+name, func(t *testing.T) {
					if title := draw(plotType, values, rect)[0]; !strings.Contains(title, "T") {
						t.Errorf("first row = %q, want the title", title)
					}
				})
			}
		}
	}
}

func TestScatterDrawsOnePointPerValue(t *testing.T) {
	rows := strings.Join(draw("scatter", []float64{1, 5, 3}, image.Rect(0, 0, 40, 12)), "\n")
	if got := strings.Count(rows, "•"); got != 3 {
		t.Errorf("got %d points, want 3:\n%s", got, rows)
	}
}

func TestBarChartShowsLatestValuesThatFit(t *testing.T) {
	// 14 columns inside the border fit 3 bars of 4 columns with gaps between them
	rows := draw("bar", []float64{11, 22, 33333, 87.5}, image.Rect(0, 0, 16, 10))
	if got, want := rows[8], "│ 22   33k 87.5│"; got != want {
		t.Errorf("labels = %q, want %q", got, want)
	}
}

func TestShortNumber(t *testing.T) {
	tests := map[float64]string{
		0: "0", 7: "7", 100: "100", 0.001: "<.01", 0.05: "0.05", 87.46: "87.5", 512.37: "512", 1234: "1234",
		12345: "12k", 999950: "1M", 1234567: "1.2M", 5e9: "5G", 2e12: "2T", 1e18: "huge",
	}
	for value, want := range tests {
		if got := shortNumber(value); got != want {
			t.Errorf("shortNumber(%v) = %q, want %q", value, got, want)
		}
	}
}

func TestBarChartHeights(t *testing.T) {
	rect := image.Rect(0, 0, 16, 11)
	chart := newBarChart(Graphs{Values: []float64{100, 50, 0}}, rect)
	buf := ui.NewBuffer(rect)
	chart.Draw(buf)

	// 9 rows inside the border, less one for the labels
	for i, want := range []int{8, 4, 0} {
		got := 0
		for y := 0; y < rect.Max.Y; y++ {
			if buf.GetCell(image.Pt(1+i*(barWidth+barGap), y)).Style.Bg == ui.ColorRed {
				got++
			}
		}
		if got != want {
			t.Errorf("bar %d is %d rows high, want %d", i+1, got, want)
		}
	}
}
