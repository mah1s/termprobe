package main

import (
	"errors"
	"fmt"
	"os"
	"regexp"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"
)

const (
	// columns taken up by the border and the y axis labels
	plotSideColumns = 8

	// smallest plot that can be drawn: the line needs at least 2 points and 2 rows
	minPlotWidth  = plotSideColumns + 2
	minPlotHeight = 6
)

type Configs struct {
	Title         string `yaml:"title"`
	FilePath      string `yaml:"filePath"`
	RegexPattern  string `yaml:"regexPattern"`
	MaxLines      int    `yaml:"maxLines"`
	LeftPadding   int    `yaml:"leftPadding"`
	TopPadding    int    `yaml:"topPadding"`
	RightPadding  int    `yaml:"rightPadding"`
	BottomPadding int    `yaml:"bottomPadding"`

	// Regex is RegexPattern compiled by LoadConfig
	Regex *regexp.Regexp `yaml:"-"`
}

// LoadConfig reads and validates the plots defined in a config file.
// The error lists every problem found, so that all of them can be fixed in one go.
func LoadConfig(path string) (map[string]Configs, error) {
	yamlFile, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	configData := make(map[string]Configs)
	if err := yaml.Unmarshal(yamlFile, &configData); err != nil {
		return nil, fmt.Errorf("failed to parse %s: %w", path, err)
	}
	if len(configData) == 0 {
		return nil, fmt.Errorf("no plots defined in %s", path)
	}

	var problems []string
	for name, config := range configData {
		regex, err := compilePattern(config.RegexPattern)
		if err != nil {
			problems = append(problems, fmt.Sprintf("%s: %v", name, err))
		}
		config.Regex = regex
		configData[name] = config

		for _, problem := range config.validate() {
			problems = append(problems, fmt.Sprintf("%s: %s", name, problem))
		}
	}
	if len(problems) > 0 {
		sort.Strings(problems)
		return nil, fmt.Errorf("invalid config in %s:\n  %s", path, strings.Join(problems, "\n  "))
	}

	return configData, nil
}

// plotNames returns the names of the plots in sorted order, as the order of a map is random
func plotNames(configData map[string]Configs) []string {
	names := make([]string, 0, len(configData))
	for name := range configData {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

// compilePattern compiles a pattern, which must have exactly one capture group
func compilePattern(pattern string) (*regexp.Regexp, error) {
	if pattern == "" {
		return nil, errors.New("regexPattern is missing")
	}
	regex, err := regexp.Compile(pattern)
	if err != nil {
		return nil, fmt.Errorf("regexPattern is invalid: %w", err)
	}
	// for future implementation - plot multiple data stream on a single graph
	if n := regex.NumSubexp(); n != 1 {
		return nil, fmt.Errorf("regexPattern must have exactly one capture group, found %d", n)
	}
	return regex, nil
}

// validate returns the problems with all settings other than the pattern
func (c Configs) validate() []string {
	var problems []string

	if c.FilePath == "" {
		problems = append(problems, "filePath is missing")
	}
	if c.MaxLines <= 0 {
		problems = append(problems, fmt.Sprintf("maxLines must be greater than 0, got %d", c.MaxLines))
	}
	if width := c.RightPadding - c.LeftPadding; width < minPlotWidth {
		problems = append(problems, fmt.Sprintf("rightPadding (%d) must be at least %d more than leftPadding (%d)", c.RightPadding, minPlotWidth, c.LeftPadding))
	}
	if height := c.BottomPadding - c.TopPadding; height < minPlotHeight {
		problems = append(problems, fmt.Sprintf("bottomPadding (%d) must be at least %d more than topPadding (%d)", c.BottomPadding, minPlotHeight, c.TopPadding))
	}

	return problems
}
