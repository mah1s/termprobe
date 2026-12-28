package main

import (
	"os"
	"reflect"
	"testing"
)

func TestUpdateGraphKeepsStateOnError(t *testing.T) {
	graph := Graphs{ConfigName: testPlot, Title: "title", StartFrom: 42, Values: []float64{1, 2}}

	got := updateGraph(graph, DataResp{ConfigName: testPlot, Error: os.ErrNotExist})
	if !reflect.DeepEqual(got, graph) {
		t.Errorf("got %+v, want %+v", got, graph)
	}
}

func TestUpdateGraphAppends(t *testing.T) {
	graph := Graphs{ConfigName: testPlot, Title: "title", Values: []float64{1, 2, 3}}

	want := graph
	want.StartFrom = 9
	want.Values = []float64{1, 2, 3, 4, 5}

	got := updateGraph(graph, DataResp{ConfigName: testPlot, Data: []float64{4, 5}, Position: 9})
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestUpdateGraphLimitsHistory(t *testing.T) {
	graph := Graphs{Values: make([]float64, maxValues)}

	got := updateGraph(graph, DataResp{Data: []float64{4, 5}}).Values
	if len(got) != maxValues || got[maxValues-1] != 5 {
		t.Errorf("got %d values ending in %v, want %d ending in 5", len(got), got[len(got)-1], maxValues)
	}
}

func TestLastValues(t *testing.T) {
	values := []float64{1, 2, 3, 4}
	if got := lastValues(values, 2); !reflect.DeepEqual(got, []float64{3, 4}) {
		t.Errorf("got %v, want the last 2 values", got)
	}
	if got := lastValues(values, 10); !reflect.DeepEqual(got, values) {
		t.Errorf("got %v, want all values", got)
	}
}

func TestUpdateGraphKeepsLatestTexts(t *testing.T) {
	graph := Graphs{Texts: make([]string, maxTexts)}

	got := updateGraph(graph, DataResp{Texts: []string{"a", "b"}}).Texts
	if len(got) != maxTexts || got[maxTexts-1] != "b" {
		t.Errorf("got %d texts ending in %q, want %d ending in b", len(got), got[len(got)-1], maxTexts)
	}
}
