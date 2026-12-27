package main

import (
	"bufio"
	"io"
	"log"
	"os"
	"regexp"
	"strconv"
	"strings"
)

// ReadFile reads up to maxLines complete lines from startPos and sends exactly one response on ch.
// On error, the response still carries the plot name and the position to retry from.
func ReadFile(fileToRead string, maxLines int, startPos int64, re string, configName string, ch chan<- DataResp) {

	resp := DataResp{ConfigName: configName, FileName: fileToRead, Position: startPos}
	defer func() { ch <- resp }()

	r := regexp.MustCompile(re)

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

		matches := r.FindStringSubmatch(strings.TrimSuffix(line, "\n"))

		if len(matches) == 2 {
			if fNum, err := strconv.ParseFloat(matches[1], 64); err == nil {
				resp.Data = append(resp.Data, fNum)
			}
		}

		if len(matches) > 2 {
			// for future implementation - plot multiple data stream on a single graph
			log.Fatal("Stopping: regex matched more than one group")
		}

		// ignore if line wasn't matched (i.e. length of matches less than 2)
	}
}
