package main

import (
	"bufio"
	"io"
	"math"
	"os"
	"regexp"
	"strconv"
	"strings"
)

// ReadFile reads up to maxLines complete lines from startPos and sends exactly one response on ch.
// The response has the captured text of every match, and the value of those that are a number.
// re must have exactly one capture group, which LoadConfig makes sure of.
// On error, the response still carries the plot name and the position to retry from.
func ReadFile(fileToRead string, maxLines int, startPos int64, re *regexp.Regexp, configName string, ch chan<- DataResp) {

	resp := DataResp{ConfigName: configName, FileName: fileToRead, Position: startPos}
	defer func() { ch <- resp }()

	file, err := os.Open(fileToRead)
	if err != nil {
		resp.Error = err
		return
	}
	defer file.Close()

	// check if file has reduced in size which could mean file rotation or someone playing with it
	// if so, start reading from current file size
	fileStat, err := file.Stat()
	if err != nil {
		resp.Error = err
		return
	}
	if startPos > fileStat.Size() {
		resp.Position = fileStat.Size()
		return
	}

	// set position to start reading
	if _, err := file.Seek(startPos, io.SeekStart); err != nil {
		resp.Error = err
		return
	}

	fileReader := bufio.NewReader(file)
	for i := 0; i < maxLines; i++ {
		line, err := fileReader.ReadString('\n')
		if err == io.EOF {
			// a line without a new line char is still being written, leave it for the next read
			return
		}
		if err != nil {
			resp.Error = err
			return
		}

		// count only the lines processed, as fileReader reads ahead of them in the file
		resp.Position += int64(len(line))

		matches := re.FindStringSubmatch(strings.TrimSuffix(line, "\n"))

		if len(matches) == 2 {
			// a copy, as the match would keep the whole line in memory
			resp.Texts = append(resp.Texts, strings.Clone(strings.TrimSpace(matches[1])))
			if fNum, err := strconv.ParseFloat(matches[1], 64); err == nil && canPlot(fNum) {
				resp.Data = append(resp.Data, fNum)
			}
		}

		// ignore if line wasn't matched (i.e. length of matches less than 2)
	}
}

// canPlot tells if a value can be drawn. The y axis starts at 0, and termui can hang on negative values.
// NaN and infinity are valid numbers for ParseFloat, but have no place on the plot.
func canPlot(value float64) bool {
	return value >= 0 && !math.IsInf(value, 0)
}
