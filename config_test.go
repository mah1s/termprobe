package main

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

const validConfig = `plot:
  title: "Title"
  filePath: "some.log"
  regexPattern: 'cpu=(\d+)'
  maxLines: 10
  leftPadding: 5
  topPadding: 2
  rightPadding: 15
  bottomPadding: 8
`

func loadConfig(t *testing.T, content string) (map[string]Configs, error) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "config.yml")
	writeFile(t, path, content)
	return LoadConfig(path)
}

// the plot in validConfig has the smallest size allowed
func TestLoadConfigValid(t *testing.T) {
	configData, err := loadConfig(t, validConfig)
	if err != nil {
		t.Fatal(err)
	}
	config := configData["plot"]
	if config.Title != "Title" || config.MaxLines != 10 {
		t.Errorf("unexpected config: %+v", config)
	}
	if config.Regex == nil || !config.Regex.MatchString("cpu=5") {
		t.Errorf("Regex = %v, want compiled regexPattern", config.Regex)
	}
}

func TestLoadConfigInvalid(t *testing.T) {
	tests := []struct {
		name     string
		old, new string
		want     string
	}{
		{"bad regex", `cpu=(\d+)`, `cpu=(\d+`, "plot: regexPattern is invalid"},
		{"no regex", `'cpu=(\d+)'`, `""`, "plot: regexPattern is missing"},
		{"no group", `(\d+)`, `\d+`, "plot: regexPattern must have exactly one capture group, found 0"},
		{"two groups", `cpu=`, `(cpu)=`, "plot: regexPattern must have exactly one capture group, found 2"},
		{"no file", `"some.log"`, `""`, "plot: filePath is missing"},
		{"no maxLines", "  maxLines: 10\n", "", "plot: maxLines must be greater than 0"},
		{"unknown type", "  maxLines: 10\n", "  maxLines: 10\n  type: pi\n", `plot: type "pi" is unknown, use one of: bar, line, pie, scatter`},
		{"too narrow", "rightPadding: 15", "rightPadding: 14", "plot: rightPadding (14) must be at least 10 more than leftPadding (5)"},
		{"too narrow for type", "  maxLines: 10\n", "  maxLines: 10\n  type: pie\n", "plot: rightPadding (15) must be at least 22 more than leftPadding (5) for type pie"},
		{"too short", "bottomPadding: 8", "bottomPadding: 7", "plot: bottomPadding (7) must be at least 6 more than topPadding (2)"},
		{"swapped corners", "topPadding: 2", "topPadding: 20", "plot: bottomPadding (8) must be"},
		{"empty", validConfig, "", "no plots defined"},
		{"not yaml", validConfig, "plot: [", "failed to parse"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := loadConfig(t, strings.Replace(validConfig, tt.old, tt.new, 1))
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("error = %v, want it to contain %q", err, tt.want)
			}
		})
	}
}

func TestLoadConfigReportsEveryProblem(t *testing.T) {
	_, err := loadConfig(t, "a:\n  title: A\nb:\n  title: B\n")
	if err == nil {
		t.Fatal("want an error")
	}
	for _, want := range []string{"a: filePath", "a: maxLines", "b: filePath", "b: regexPattern"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error does not contain %q: %v", want, err)
		}
	}
}

func TestLoadConfigMissingFile(t *testing.T) {
	_, err := LoadConfig(filepath.Join(t.TempDir(), "missing.yml"))
	if !errors.Is(err, os.ErrNotExist) {
		t.Errorf("error = %v, want os.ErrNotExist", err)
	}
}

// plotYAML returns a valid plot, with extra settings if any
func plotYAML(name string, extra string) string {
	return name + ": {filePath: some.log, regexPattern: '(1)', maxLines: 1" + extra + "}\n"
}

func TestPlotNamesFollowFileOrder(t *testing.T) {
	want := []string{"d", "a", "c", "b", "e"}
	content := "# comment\n"
	for _, name := range want {
		content += plotYAML(name, "")
	}
	configData, err := loadConfig(t, content)
	if err != nil {
		t.Fatal(err)
	}
	if got := plotNames(configData); !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestLoadConfigRejectsMixedPositions(t *testing.T) {
	_, err := loadConfig(t, plotYAML("a", ", rightPadding: 60, bottomPadding: 15")+plotYAML("b", ""))
	if err == nil || !strings.Contains(err.Error(), "b: position is missing") || strings.Contains(err.Error(), "a: ") {
		t.Errorf("error = %v, want only b to be reported", err)
	}
}

// the example should keep working as the config format changes
func TestExampleMatchesSampleLog(t *testing.T) {
	configData, err := LoadConfig(filepath.Join("examples", "demo-config.yml"))
	if err != nil {
		t.Fatal(err)
	}
	content, err := os.ReadFile(filepath.Join("examples", "sample.log"))
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(string(content)), "\n")

	for _, name := range plotNames(configData) {
		resp := make(chan DataResp, 1)
		ReadFile(filepath.Join("examples", "sample.log"), len(lines), 0, configData[name].Regex, name, resp)
		if got := len((<-resp).Data); got != len(lines) {
			t.Errorf("%s: read %d values from %d lines", name, got, len(lines))
		}
	}
}

func TestLoadConfigPlotType(t *testing.T) {
	configData, err := loadConfig(t, plotYAML("unset", "")+plotYAML("set", ", type: line"))
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"unset", "set"} {
		if got := configData[name].Type; got != "line" {
			t.Errorf("%s: Type = %q, want line", name, got)
		}
	}
}
