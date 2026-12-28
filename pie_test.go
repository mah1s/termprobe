package main

import (
	"fmt"
	"image"
	"reflect"
	"strings"
	"testing"

	ui "github.com/gizak/termui/v3"
)

// repeat returns a list with each text as often as its count
func repeat(counts map[string]int) []string {
	var texts []string
	for text, count := range counts {
		for i := 0; i < count; i++ {
			texts = append(texts, text)
		}
	}
	return texts
}

func TestPieSlicesFromMostToLeastFrequent(t *testing.T) {
	got := pieSlices(repeat(map[string]int{"404": 2, "200": 7, "500": 2}))
	want := []pieSlice{{"200", 7, pieColors[0]}, {"404", 2, pieColors[1]}, {"500", 2, pieColors[2]}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestPieSlicesGroupsTheRest(t *testing.T) {
	counts := map[string]int{}
	for i := 1; i <= 8; i++ {
		counts[fmt.Sprint(i)] = i
	}
	got := pieSlices(repeat(counts))
	if len(got) != len(pieColors)+1 {
		t.Fatalf("got %d slices, want %d", len(got), len(pieColors)+1)
	}
	if want := (pieSlice{pieGroupLabel, 1 + 2 + 3, pieGroupColor}); got[len(got)-1] != want {
		t.Errorf("last slice = %v, want %v", got[len(got)-1], want)
	}
}

func TestPieLabelIsSafeToShow(t *testing.T) {
	for text, want := range map[string]string{"": "(empty)", "GET /a b": "GET /a b", "\x1b[2Jx\t": "?[2Jx?", "é": "é"} {
		if got := pieLabel(text); got != want {
			t.Errorf("pieLabel(%q) = %q, want %q", text, got, want)
		}
	}
}

func TestPercentage(t *testing.T) {
	for count, want := range map[int]string{1: "<1%", 5: "1%", 300: "50%", 600: "100%"} {
		if got := percentage(count, 600); got != want {
			t.Errorf("percentage(%d, 600) = %q, want %q", count, got, want)
		}
	}
}

func TestPieChartDraw(t *testing.T) {
	rect := image.Rect(0, 0, 40, 14)
	chart := newPieChart(Graphs{Texts: repeat(map[string]int{"200": 75, "500": 25})}, rect)
	buf := ui.NewBuffer(rect)
	chart.Draw(buf)

	cells := map[ui.Color]int{}
	for point, cell := range buf.CellMap {
		onBorder := point.X == 0 || point.Y == 0 || point.X == rect.Max.X-1 || point.Y == rect.Max.Y-1
		if cell.Rune == '█' {
			cells[cell.Style.Fg]++
			if onBorder {
				t.Errorf("drew over the border at %v", point)
			}
		}
	}
	share := float64(cells[pieColors[0]]) / float64(cells[pieColors[0]]+cells[pieColors[1]])
	if share < 0.70 || share > 0.80 {
		t.Errorf("largest slice covers %.0f%% of the pie, want about 75%%", share*100)
	}

	rows := strings.Join(drawGraph("pie", Graphs{Texts: repeat(map[string]int{"200": 75, "500": 25})}, rect), "\n")
	for _, want := range []string{"█ 200  75%│", "█ 500  25%│"} {
		if !strings.Contains(rows, want) {
			t.Errorf("legend does not contain %q:\n%s", want, rows)
		}
	}
}

func TestPieChartDrawsUnusualData(t *testing.T) {
	long := strings.Repeat("long text ", 50)
	for _, texts := range [][]string{nil, {""}, {long}, {long, "b", "c", "d", "e", "f", "g"}, {"日本語", "\xff\x1b"}} {
		for _, rect := range []image.Rectangle{{Max: plotTypes["pie"].minSize}, image.Rect(5, 3, 85, 27)} {
			drawGraph("pie", Graphs{Texts: texts}, rect)
		}
	}
}

func TestPieChartSmallestSizeIsReadable(t *testing.T) {
	texts := repeat(map[string]int{"200": 10, "201": 9, "301": 8, "404": 7, "500": 6, "503": 5, "504": 4})
	rows := strings.Join(drawGraph("pie", Graphs{Texts: texts}, image.Rectangle{Max: plotTypes["pie"].minSize}), "\n")
	for _, want := range []string{"█ 200  20%│", "█ 500  12%│", "18%│"} {
		if !strings.Contains(rows, want) {
			t.Errorf("legend does not contain %q:\n%s", want, rows)
		}
	}
}
