package main

import (
	"fmt"
	"log"
	"os"
)

const configFile = "config.yml"

func main() {
	// exit only from here, so that DrawGraph always gets to restore the terminal
	if err := run(); err != nil {
		log.Fatalf("Error: %v", err)
	}
}

func run() error {
	configData, err := LoadConfig(configFile)
	if err != nil {
		return err
	}

	graphsData := make(map[string]Graphs)

	for k, v := range configData {
		fmt.Printf("Plotting: %s[\"%s\"]\n", k, v.Title)

		// get file size and set seek to its current size for first time read
		// program will read from the current position and not from beginning
		fileStat, err := os.Stat(v.FilePath)
		if err != nil {
			return fmt.Errorf("%s: failed to get stats of file: %w", k, err)
		}
		if fileStat.IsDir() {
			return fmt.Errorf("%s: filePath is a directory: %s", k, v.FilePath)
		}

		graphsData[k] = Graphs{
			ConfigName:    k,
			Title:         v.Title,
			StartFrom:     fileStat.Size(),
			Values:        []float64{0, 0},
			LeftPadding:   v.LeftPadding,
			TopPadding:    v.TopPadding,
			RightPadding:  v.RightPadding,
			BottomPadding: v.BottomPadding,
		}
	}

	return DrawGraph(configData, graphsData)
}
