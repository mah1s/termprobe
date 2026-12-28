package main

import (
	"image"
	"reflect"
	"testing"
)

// lineSizes returns the minimum sizes of a number of line plots
func lineSizes(count int) []image.Point {
	sizes := make([]image.Point, count)
	for i := range sizes {
		sizes[i] = plotTypes["line"].minSize
	}
	return sizes
}

func TestGridRects(t *testing.T) {
	tests := []struct {
		name                 string
		count, width, height int
		want                 []image.Rectangle
	}{
		{"one fills the terminal", 1, 80, 24, []image.Rectangle{image.Rect(0, 0, 80, 24)}},
		{"two side by side", 2, 80, 24, []image.Rectangle{image.Rect(0, 0, 40, 24), image.Rect(40, 0, 80, 24)}},
		{"last row widens", 3, 80, 24, []image.Rectangle{image.Rect(0, 0, 40, 12), image.Rect(40, 0, 80, 12), image.Rect(0, 12, 80, 24)}},
		{"narrow terminal stacks", 2, 19, 24, []image.Rectangle{image.Rect(0, 0, 19, 12), image.Rect(0, 12, 19, 24)}},
		{"short terminal uses one row", 3, 60, 11, []image.Rectangle{image.Rect(0, 0, 20, 11), image.Rect(20, 0, 40, 11), image.Rect(40, 0, 60, 11)}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := gridRects(lineSizes(tt.count), tt.width, tt.height)
			if !ok || !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %v, %v, want %v", got, ok, tt.want)
			}
		})
	}
}

func TestGridRectsTooSmall(t *testing.T) {
	for _, size := range [][3]int{{1, 9, 24}, {1, 80, 5}, {4, 19, 23}, {1, 0, 0}} {
		if got, ok := gridRects(lineSizes(size[0]), size[1], size[2]); ok {
			t.Errorf("%d plots in %dx%d: got %v, want no grid", size[0], size[1], size[2], got)
		}
	}
}

// every cell of the terminal should belong to exactly one plot, and every plot should be large enough
func TestGridRectsCoverTerminal(t *testing.T) {
	for count := 1; count <= 12; count++ {
		for width := 10; width <= 130; width += 7 {
			for height := 6; height <= 50; height += 5 {
				rects, ok := gridRects(lineSizes(count), width, height)
				if !ok {
					continue
				}
				if len(rects) != count {
					t.Fatalf("%d plots in %dx%d: got %d rects", count, width, height, len(rects))
				}
				area := 0
				for i, r := range rects {
					area += r.Dx() * r.Dy()
					if r.Dx() < 10 || r.Dy() < 6 || !r.In(image.Rect(0, 0, width, height)) {
						t.Errorf("%d plots in %dx%d: bad rect %v", count, width, height, r)
					}
					for _, other := range rects[:i] {
						if r.Overlaps(other) {
							t.Errorf("%d plots in %dx%d: %v overlaps %v", count, width, height, r, other)
						}
					}
				}
				if area != width*height {
					t.Errorf("%d plots in %dx%d: plots cover %d cells", count, width, height, area)
				}
			}
		}
	}
}

func TestPlotRectsUsesPositionsFromConfig(t *testing.T) {
	configData := map[string]Configs{
		"a": {RightPadding: 60, BottomPadding: 15},
		"b": {LeftPadding: 60, RightPadding: 120, BottomPadding: 15},
	}
	want := map[string]image.Rectangle{"a": image.Rect(0, 0, 60, 15), "b": image.Rect(60, 0, 120, 15)}

	// positions are absolute, so the terminal size does not matter
	got, ok := plotRects(configData, []string{"a", "b"}, 20, 5)
	if !ok || !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, %v, want %v", got, ok, want)
	}
}

func TestPlotRectsGridFollowsNames(t *testing.T) {
	want := map[string]image.Rectangle{"b": image.Rect(0, 0, 40, 24), "a": image.Rect(40, 0, 80, 24)}

	got, ok := plotRects(map[string]Configs{"a": {Type: "line"}, "b": {Type: "line"}}, []string{"b", "a"}, 80, 24)
	if !ok || !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, %v, want %v", got, ok, want)
	}
}

func TestPlotRectsFollowsMinSizeOfType(t *testing.T) {
	names := []string{"a", "b"}
	plots := func(plotType string) map[string]Configs {
		return map[string]Configs{"a": {Type: "line"}, "b": {Type: plotType}}
	}

	// 40 columns are enough for two lines side by side, but not for a line and a pie
	got, _ := plotRects(plots("line"), names, 40, 16)
	if want := image.Rect(20, 0, 40, 16); got["b"] != want {
		t.Errorf("line: got %v, want %v", got["b"], want)
	}
	got, _ = plotRects(plots("pie"), names, 40, 16)
	if want := image.Rect(0, 8, 40, 16); got["b"] != want {
		t.Errorf("pie: got %v, want %v", got["b"], want)
	}
	if got, ok := plotRects(plots("pie"), names, 40, 14); ok {
		t.Errorf("got %v, want no grid", got)
	}
}
