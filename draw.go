package main

import (
	"errors"
	"fmt"
	"os"
	"time"

	ui "github.com/gizak/termui/v3"
	"github.com/gizak/termui/v3/widgets"
)

// number of latest values to keep for each plot, so that more of them can be shown if the terminal is widened
const maxValues = 1000

type Graphs struct {
	ConfigName string
	Title      string
	StartFrom  int64
	Values     []float64
}

type DataResp struct {
	ConfigName string
	Data       []float64
	Position   int64
	FileName   string
	Error      error
}

// DrawGraph plots until the user quits, or until a read fails for a reason other than a missing file.
// The terminal is restored before it returns.
func DrawGraph(configData map[string]Configs, graphsMap map[string]Graphs) error {

	ch := make(chan DataResp)

	// initialize termui
	if err := ui.Init(); err != nil {
		return fmt.Errorf("failed to initialize termui: %w", err)
	}
	defer ui.Close()

	uiEvents := ui.PollEvents()
	ticker := time.NewTicker(1 * time.Second).C

	// draw in the same order every time, so that overlapping plots do not flicker
	names := plotNames(configData)
	width, height := ui.TerminalDimensions()
	rects, fits := plotRects(configData, names, width, height)

	// call plot on ticker and on resize
	plot := func(graph map[string]Graphs) {
		if !fits {
			message := widgets.NewParagraph()
			message.Text = "Terminal is too small"
			message.Border = false
			message.SetRect(0, 0, 60, 3)
			ui.Render(message)
			return
		}

		drawables := make([]ui.Drawable, 0, len(graph))
		for _, name := range names {
			g := graph[name]
			rect := rects[name]
			p := widgets.NewPlot()
			p.Title = g.Title
			p.Data = make([][]float64, 1)
			p.Data[0] = lastValues(g.Values, rect.Dx()-plotSideColumns)
			p.SetRect(rect.Min.X, rect.Min.Y, rect.Max.X, rect.Max.Y)
			p.TitleStyle.Fg = ui.ColorGreen
			p.AxesColor = ui.ColorWhite
			p.LineColors[0] = ui.ColorRed
			p.PlotType = widgets.LineChart
			drawables = append(drawables, p)
		}
		ui.Render(drawables...)
	}

	for {
		select {
		case e := <-uiEvents:
			switch e.ID {
			case "q", "<C-c>":
				return nil
			case "<Resize>":
				// do not wait for the next tick to redraw
				size := e.Payload.(ui.Resize)
				rects, fits = plotRects(configData, names, size.Width, size.Height)
				ui.Clear()
				plot(graphsMap)
			}
		case <-ticker:
			for k, v := range configData {
				go ReadFile(v.FilePath, v.MaxLines, graphsMap[k].StartFrom, v.Regex, k, ch)
			}

			for range configData {
				dataResp := <-ch

				if dataResp.Error != nil && !errors.Is(dataResp.Error, os.ErrNotExist) {
					return fmt.Errorf("%s: failed to read file: %w", dataResp.ConfigName, dataResp.Error)
				}

				graphsMap[dataResp.ConfigName] = updateGraph(graphsMap[dataResp.ConfigName], dataResp)
			}

			plot(graphsMap)
		}
	}
}

// updateGraph returns the graph with the data and position from a read applied.
// The graph is left as is if the read failed, e.g. when the file does not exist for now.
func updateGraph(graph Graphs, dataResp DataResp) Graphs {
	if dataResp.Error != nil {
		return graph
	}

	// reset StartFrom to the data position read so far
	graph.StartFrom = dataResp.Position

	// append data for plotting if matches were found
	if len(dataResp.Data) > 0 {
		graph.Values = lastValues(append(graph.Values, dataResp.Data...), maxValues)
	}

	return graph
}

// lastValues returns the latest values, up to count of them
func lastValues(values []float64, count int) []float64 {
	if len(values) > count {
		return values[len(values)-count:]
	}
	return values
}
