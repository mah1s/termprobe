package main

import (
	"fmt"
	"image"
	"math"
	"sort"
	"strings"
	"unicode"

	ui "github.com/gizak/termui/v3"
)

// colors of the slices from largest to smallest, further texts are grouped in one slice
var pieColors = []ui.Color{ui.ColorGreen, ui.ColorRed, ui.ColorYellow, ui.ColorBlue, ui.ColorMagenta}

const (
	pieGroupLabel = "(other)"
	pieGroupColor = ui.ColorWhite

	// columns for a percentage in the legend, such as " 85%" or "100%"
	percentWidth = 4
)

type pieSlice struct {
	label string
	count int
	color ui.Color
}

// pieChart is a pie with a legend on its right.
// The one in termui has no legend, and draws over the border.
type pieChart struct {
	ui.Block
	slices []pieSlice
	total  int
}

// newPieChart shows how often each text occurs in the latest matches
func newPieChart(graph Graphs, rect image.Rectangle) ui.Drawable {
	p := &pieChart{Block: *ui.NewBlock(), total: len(graph.Texts)}
	p.Title = graph.Title
	p.TitleStyle.Fg = ui.ColorGreen
	p.SetRect(rect.Min.X, rect.Min.Y, rect.Max.X, rect.Max.Y)
	p.slices = pieSlices(graph.Texts)
	return p
}

// pieSlices counts the texts, and returns a slice for each of them from most to least frequent.
// If there are more texts than colors, the least frequent ones are grouped in the last slice.
func pieSlices(texts []string) []pieSlice {
	counts := make(map[string]int)
	for _, text := range texts {
		counts[text]++
	}

	slices := make([]pieSlice, 0, len(counts))
	for text, count := range counts {
		slices = append(slices, pieSlice{label: pieLabel(text), count: count})
	}
	sort.Slice(slices, func(i, j int) bool {
		if slices[i].count != slices[j].count {
			return slices[i].count > slices[j].count
		}
		return slices[i].label < slices[j].label
	})

	if len(slices) > len(pieColors) {
		group := pieSlice{label: pieGroupLabel, color: pieGroupColor}
		for _, slice := range slices[len(pieColors):] {
			group.count += slice.count
		}
		slices = append(slices[:len(pieColors)], group)
	}
	for i := range slices {
		if i < len(pieColors) {
			slices[i].color = pieColors[i]
		}
	}
	return slices
}

// pieLabel makes a text from a file safe to show, as control characters in it could change the terminal
func pieLabel(text string) string {
	if text == "" {
		return "(empty)"
	}
	return strings.Map(func(r rune) rune {
		if unicode.IsPrint(r) {
			return r
		}
		return '?'
	}, text)
}

// percentage returns the share of count in total, in up to percentWidth characters
func percentage(count int, total int) string {
	percent := math.Round(float64(count) / float64(total) * 100)
	if percent == 0 {
		return "<1%"
	}
	return fmt.Sprintf("%.0f%%", percent)
}

func (p *pieChart) Draw(buf *ui.Buffer) {
	p.Block.Draw(buf)
	if p.total == 0 {
		return
	}

	// color, space, label, space and percentage, using at most half of the plot
	legendWidth := 0
	for _, slice := range p.slices {
		if width := 2 + len([]rune(slice.label)) + 1 + percentWidth; width > legendWidth {
			legendWidth = width
		}
	}
	if half := p.Inner.Dx() / 2; legendWidth > half {
		legendWidth = half
	}

	circle, legend := p.Inner, p.Inner
	legend.Min.X = p.Inner.Max.X - legendWidth
	// leave a gap, so that the circle does not touch the colors in the legend
	circle.Max.X = legend.Min.X - 1
	p.drawCircle(buf, circle)
	p.drawLegend(buf, legend)
}

// drawCircle fills the largest circle that fits in the area, clockwise from the top
func (p *pieChart) drawCircle(buf *ui.Buffer, area image.Rectangle) {
	// a cell is about twice as high as it is wide, so distances are measured in rows
	const cellWidth = 0.5
	centerX := float64(area.Min.X+area.Max.X) / 2
	centerY := float64(area.Min.Y+area.Max.Y) / 2
	radius := math.Min(float64(area.Dx())*cellWidth, float64(area.Dy())) / 2

	for y := area.Min.Y; y < area.Max.Y; y++ {
		for x := area.Min.X; x < area.Max.X; x++ {
			dx := (float64(x) + 0.5 - centerX) * cellWidth
			dy := float64(y) + 0.5 - centerY
			if math.Hypot(dx, dy) > radius {
				continue
			}
			turn := math.Atan2(dx, -dy) / (2 * math.Pi)
			if turn < 0 {
				turn++
			}
			buf.SetCell(ui.NewCell('█', ui.NewStyle(p.colorAt(turn))), image.Pt(x, y))
		}
	}
}

// colorAt returns the color of the slice at a part of a full turn, from 0 to 1
func (p *pieChart) colorAt(turn float64) ui.Color {
	position := turn * float64(p.total)
	for _, slice := range p.slices {
		position -= float64(slice.count)
		if position < 0 {
			return slice.color
		}
	}
	return p.slices[len(p.slices)-1].color
}

func (p *pieChart) drawLegend(buf *ui.Buffer, area image.Rectangle) {
	text := ui.NewStyle(ui.ColorWhite)
	y := area.Min.Y + (area.Dy()-len(p.slices))/2
	if y < area.Min.Y {
		y = area.Min.Y
	}
	for _, slice := range p.slices {
		if y >= area.Max.Y {
			return
		}
		percent := percentage(slice.count, p.total)
		buf.SetString(ui.TrimString(slice.label, area.Dx()-2-1-percentWidth), text, image.Pt(area.Min.X+2, y))
		buf.SetString(percent, text, image.Pt(area.Max.X-len(percent), y))
		buf.SetCell(ui.NewCell('█', ui.NewStyle(slice.color)), image.Pt(area.Min.X, y))
		y++
	}
}
