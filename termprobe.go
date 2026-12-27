package main

import (
	"flag"
	"fmt"
	"log"
	"os"
)

func main() {
	configFile := flag.String("config", "config.yml", "path of the config file")
	flag.Parse()

	// exit only from here, so that DrawGraph always gets to restore the terminal
	if err := run(*configFile); err != nil {
		log.Fatalf("Error: %v", err)
	}
}

func run(configFile string) error {
	configData, err := LoadConfig(configFile)
	if err != nil {
		return err
	}

	graphsData := make(map[string]Graphs)

	for _, k := range plotNames(configData) {
		v := configData[k]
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
