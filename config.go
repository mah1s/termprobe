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
	Type          string `yaml:"type"`
	LeftPadding   int    `yaml:"leftPadding"`
	TopPadding    int    `yaml:"topPadding"`
	RightPadding  int    `yaml:"rightPadding"`
	BottomPadding int    `yaml:"bottomPadding"`

	// Regex is RegexPattern compiled by LoadConfig
	Regex *regexp.Regexp `yaml:"-"`

	// Order is the position of the plot in the config file
	Order int `yaml:"-"`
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

	order, err := keyOrder(yamlFile)
	if err != nil {
		return nil, fmt.Errorf("failed to parse %s: %w", path, err)
	}

	var problems []string
	for name, config := range configData {
		config.Order = order[name]
		if config.Type == "" {
			config.Type = defaultPlotType
		}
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
	problems = append(problems, mixedPositions(configData)...)
	if len(problems) > 0 {
		sort.Strings(problems)
		return nil, fmt.Errorf("invalid config in %s:\n  %s", path, strings.Join(problems, "\n  "))
	}

	return configData, nil
}

// keyOrder returns the position of each top level key in a yaml file, as a map does not keep their order
func keyOrder(yamlFile []byte) (map[string]int, error) {
	var document yaml.Node
	if err := yaml.Unmarshal(yamlFile, &document); err != nil {
		return nil, err
	}

	order := make(map[string]int)
	for _, mapping := range document.Content {
		// content of a mapping is a list of alternate keys and values
		for i := 0; i < len(mapping.Content); i += 2 {
			order[mapping.Content[i].Value] = i / 2
		}
	}
	return order, nil
}

// mixedPositions returns a problem for each plot without a position, if other plots have one
func mixedPositions(configData map[string]Configs) []string {
	var without []string
	for name, config := range configData {
		if !config.hasPosition() {
			without = append(without, fmt.Sprintf("%s: position is missing, set it for either all of the plots or none", name))
		}
	}
	if len(without) == len(configData) {
		return nil
	}
	return without
}

// plotNames returns the names of the plots in the order of the config file
func plotNames(configData map[string]Configs) []string {
	names := make([]string, 0, len(configData))
	for name := range configData {
		names = append(names, name)
	}
	sort.Slice(names, func(i, j int) bool {
		return configData[names[i]].Order < configData[names[j]].Order
	})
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

// hasPosition tells if the plot has a position in the config, otherwise it is laid out automatically
func (c Configs) hasPosition() bool {
	return c.LeftPadding != 0 || c.TopPadding != 0 || c.RightPadding != 0 || c.BottomPadding != 0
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
	if _, ok := plotTypes[c.Type]; !ok {
		problems = append(problems, fmt.Sprintf("type %q is unknown, use one of: %s", c.Type, plotTypeNames()))
	}
	if !c.hasPosition() {
		return problems
	}
	if width := c.RightPadding - c.LeftPadding; width < minPlotWidth {
		problems = append(problems, fmt.Sprintf("rightPadding (%d) must be at least %d more than leftPadding (%d)", c.RightPadding, minPlotWidth, c.LeftPadding))
	}
	if height := c.BottomPadding - c.TopPadding; height < minPlotHeight {
		problems = append(problems, fmt.Sprintf("bottomPadding (%d) must be at least %d more than topPadding (%d)", c.BottomPadding, minPlotHeight, c.TopPadding))
	}

	return problems
}
