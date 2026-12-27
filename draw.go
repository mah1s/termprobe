package main

import (
	"errors"
	"fmt"
	"os"
	"time"

	ui "github.com/gizak/termui/v3"
	"github.com/gizak/termui/v3/widgets"
)

type Graphs struct {
	ConfigName    string
	Title         string
	StartFrom     int64
	Values        []float64
	LeftPadding   int
	TopPadding    int
	RightPadding  int
	BottomPadding int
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

	// call plot on ticker and on resize
	plot := func(graph map[string]Graphs) {
		drawables := make([]ui.Drawable, 0, len(graph))
		for _, name := range names {
			g := graph[name]
			p := widgets.NewPlot()
			p.Title = g.Title
			p.Data = make([][]float64, 1)
			p.Data[0] = g.Values
			p.SetRect(g.LeftPadding, g.TopPadding, g.RightPadding, g.BottomPadding)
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
		graph.Values = append(graph.Values, dataResp.Data...)

		// reduce data size by removing old data to fit into the plot area for visibility
		visiblePoints := graph.RightPadding - graph.LeftPadding - plotSideColumns
		if len(graph.Values) > visiblePoints {
			graph.Values = graph.Values[(len(graph.Values) - visiblePoints):]
		}
	}

	return graph
}
