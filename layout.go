package main

import (
	"image"
	"math"
)

// plotRects returns the position of each plot by name, for a terminal of the given size.
// Plots without a position in the config are laid out in a grid, in the order of names.
// It returns false if the terminal is too small for the grid.
func plotRects(configData map[string]Configs, names []string, width int, height int) (map[string]image.Rectangle, bool) {
	rects := make(map[string]image.Rectangle, len(names))

	// LoadConfig makes sure that either all of the plots have a position, or none
	if configData[names[0]].hasPosition() {
		for _, name := range names {
			c := configData[name]
			rects[name] = image.Rect(c.LeftPadding, c.TopPadding, c.RightPadding, c.BottomPadding)
		}
		return rects, true
	}

	grid, ok := gridRects(len(names), width, height)
	if !ok {
		return nil, false
	}
	for i, name := range names {
		rects[name] = grid[i]
	}
	return rects, true
}

// gridRects splits the terminal into a grid of count plots, filled row by row.
// The grid is as close to square as the terminal allows, and plots in the last row widen to fill it.
// It returns false if there is no grid in which every plot has the minimum size.
func gridRects(count int, width int, height int) ([]image.Rectangle, bool) {
	columns, ok := gridColumns(count, width, height)
	if !ok {
		return nil, false
	}
	rows := (count + columns - 1) / columns

	rects := make([]image.Rectangle, 0, count)
	for row := 0; row < rows; row++ {
		inRow := columns
		if left := count - len(rects); left < columns {
			inRow = left
		}
		for i := 0; i < inRow; i++ {
			rects = append(rects, image.Rect(
				i*width/inRow, row*height/rows,
				(i+1)*width/inRow, (row+1)*height/rows,
			))
		}
	}
	return rects, true
}

// gridColumns returns the number of columns closest to a square grid that gives every plot the minimum size
func gridColumns(count int, width int, height int) (int, bool) {
	square := int(math.Ceil(math.Sqrt(float64(count))))
	for distance := 0; distance < count; distance++ {
		for _, columns := range []int{square - distance, square + distance} {
			if columns < 1 || columns > count {
				continue
			}
			rows := (count + columns - 1) / columns
			if width/columns >= minPlotWidth && height/rows >= minPlotHeight {
				return columns, true
			}
		}
	}
	return 0, false
}
