package main

import (
	"os"
	"reflect"
	"testing"
)

func TestUpdateGraphKeepsStateOnError(t *testing.T) {
	graph := Graphs{ConfigName: testPlot, Title: "title", StartFrom: 42, Values: []float64{1, 2}, RightPadding: 60, BottomPadding: 15}

	got := updateGraph(graph, DataResp{ConfigName: testPlot, Error: os.ErrNotExist})
	if !reflect.DeepEqual(got, graph) {
		t.Errorf("got %+v, want %+v", got, graph)
	}
}

func TestUpdateGraphAppendsAndTrims(t *testing.T) {
	// a width of 12 leaves room for 4 values
	graph := Graphs{ConfigName: testPlot, Title: "title", Values: []float64{1, 2, 3}, LeftPadding: 10, RightPadding: 22, BottomPadding: 15}

	want := graph
	want.StartFrom = 9
	want.Values = []float64{2, 3, 4, 5}

	got := updateGraph(graph, DataResp{ConfigName: testPlot, Data: []float64{4, 5}, Position: 9})
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}
