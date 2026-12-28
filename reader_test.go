package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"testing"
)

const testPlot = "plot"

var testRegex = regexp.MustCompile(`^(\d+)$`)

// read runs a single ReadFile call and returns its response
func read(path string, maxLines int, startPos int64) DataResp {
	ch := make(chan DataResp, 1)
	ReadFile(path, maxLines, startPos, testRegex, testPlot, ch)
	return <-ch
}

func writeFile(t *testing.T, path string, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func appendFile(t *testing.T, path string, content string) {
	t.Helper()
	file, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	if _, err := file.WriteString(content); err != nil {
		t.Fatal(err)
	}
}

func checkResp(t *testing.T, got DataResp, wantData []float64, wantPos int64) {
	t.Helper()
	if got.Error != nil {
		t.Fatalf("unexpected error: %v", got.Error)
	}
	if got.ConfigName != testPlot {
		t.Errorf("ConfigName = %q, want %q", got.ConfigName, testPlot)
	}
	if !reflect.DeepEqual(got.Data, wantData) {
		t.Errorf("Data = %v, want %v", got.Data, wantData)
	}
	if got.Position != wantPos {
		t.Errorf("Position = %d, want %d", got.Position, wantPos)
	}
}

func TestReadFileBurstIsReadAcrossCalls(t *testing.T) {
	path := filepath.Join(t.TempDir(), "log")
	var content strings.Builder
	var want []float64
	for i := 1; i <= 30; i++ {
		fmt.Fprintln(&content, i)
		want = append(want, float64(i))
	}
	writeFile(t, path, content.String())

	var got []float64
	var pos int64
	for i := 0; i < 3; i++ {
		resp := read(path, 10, pos)
		if len(resp.Data) != 10 {
			t.Errorf("call %d returned %d values, want 10", i+1, len(resp.Data))
		}
		got = append(got, resp.Data...)
		pos = resp.Position
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
	checkResp(t, read(path, 10, pos), nil, int64(content.Len()))
}

func TestReadFilePartialLineWaitsForNewline(t *testing.T) {
	path := filepath.Join(t.TempDir(), "log")
	writeFile(t, path, "7\n12")

	resp := read(path, 10, 0)
	checkResp(t, resp, []float64{7}, 2)

	appendFile(t, path, "34\n")
	checkResp(t, read(path, 10, resp.Position), []float64{1234}, 7)
}

func TestReadFileSkipsLinesThatDoNotMatch(t *testing.T) {
	path := filepath.Join(t.TempDir(), "log")
	writeFile(t, path, "1\nnot a number\n\n2\n")
	checkResp(t, read(path, 10, 0), []float64{1, 2}, 18)
}

func TestReadFileTruncatedResumesFromNewEnd(t *testing.T) {
	path := filepath.Join(t.TempDir(), "log")
	writeFile(t, path, "1\n2\n")

	resp := read(path, 10, 500)
	checkResp(t, resp, nil, 4)

	appendFile(t, path, "3\n")
	checkResp(t, read(path, 10, resp.Position), []float64{3}, 6)
}

func TestReadFileMissingKeepsNameAndPosition(t *testing.T) {
	resp := read(filepath.Join(t.TempDir(), "missing"), 10, 42)
	if !errors.Is(resp.Error, os.ErrNotExist) {
		t.Errorf("Error = %v, want os.ErrNotExist", resp.Error)
	}
	if resp.ConfigName != testPlot || resp.Position != 42 {
		t.Errorf("got name %q and position %d, want %q and 42", resp.ConfigName, resp.Position, testPlot)
	}
}

func TestReadFileSkipsValuesThatCannotBePlotted(t *testing.T) {
	path := filepath.Join(t.TempDir(), "log")
	content := "1\n-5\n0\n-0.001\nNaN\nInf\n-Inf\n1e999\n2.5\n"
	writeFile(t, path, content)

	ch := make(chan DataResp, 1)
	ReadFile(path, 20, 0, regexp.MustCompile(`^(.+)$`), testPlot, ch)

	// skipped lines still count as read
	checkResp(t, <-ch, []float64{1, 0, 2.5}, int64(len(content)))
}

func TestReadFileReturnsTextOfEveryMatch(t *testing.T) {
	path := filepath.Join(t.TempDir(), "log")
	writeFile(t, path, "level=info\r\nno match\nlevel=-5\nlevel=\nlevel=7\n")

	ch := make(chan DataResp, 1)
	ReadFile(path, 20, 0, regexp.MustCompile(`^level=(.*)$`), testPlot, ch)
	resp := <-ch

	if want := []string{"info", "-5", "", "7"}; !reflect.DeepEqual(resp.Texts, want) {
		t.Errorf("Texts = %q, want %q", resp.Texts, want)
	}
	if want := []float64{7}; !reflect.DeepEqual(resp.Data, want) {
		t.Errorf("Data = %v, want %v", resp.Data, want)
	}
}
