package main

import (
	"encoding/json"
	"fmt"
	"github.com/stratoberry/go-gpsd"
	"golang.captainalm.com/gpsdmon/gpsdstruct"
	"io"
	"log"
	"os"
	"strconv"
	"time"
)

var (
	buildName    = ""
	buildVersion = "develop"
	buildDate    = ""
)

func main() {
	if len(os.Args) < 2 {
		log.Printf("%s #%s (%s) : (C) Captain ALM 2026 : BSD 3-Clause License\n", buildName, buildVersion, buildDate)
		fmt.Println("\nUsage:\n" + buildName + " <store path|-> [start index inclusive|start date-time inclusive] [end index exclusive|end date-time exclusive]")
		os.Exit(1)
	} else {
		var err error
		var start int64 = 0
		startTime := false
		var end int64 = 0
		endTime := false
		if len(os.Args) > 2 {
			start, err = strconv.ParseInt(os.Args[2], 10, 64)
			if err != nil {
				var t time.Time
				t, err = time.Parse(time.RFC3339, os.Args[2])
				if err != nil {
					fmt.Println("[\"", err, "\"]")
					os.Exit(1)
				}
				startTime = true
				start = t.UnixMilli()
			}
		}
		if len(os.Args) > 3 {
			end, err = strconv.ParseInt(os.Args[3], 10, 64)
			if err != nil {
				var t time.Time
				t, err = time.Parse(time.RFC3339, os.Args[3])
				if err != nil {
					fmt.Println("[\"", err, "\"]")
					os.Exit(1)
				}
				endTime = true
				end = t.UnixMilli()
			}
		}
		os.Exit(exec(start, startTime, end, endTime))
	}
}

func exec(start int64, startTime bool, end int64, endTime bool) int {
	var err error
	var f *os.File
	if os.Args[1] == "-" {
		f = os.Stdin
	} else {
		f, err = os.Open(os.Args[1])
	}
	if err != nil {
		fmt.Println("[\"", err, "\"]")
		return 1
	}
	defer func() { _ = f.Close() }()
	fmt.Println("[")
	var cidx int64 = 0
	if start > 0 && !startTime {
		off, err := f.Seek(start*gpsdstruct.TPVPosEntrySize, 0)
		if err != nil {
			fmt.Println("\"", err, "\"]")
			return 1
		} else if off != start*gpsdstruct.TPVPosEntrySize {
			fmt.Println("\"Seek Target Not Reached\"]")
			return 1
		}
		cidx = start
	}
	if !startTime && !endTime && end < start && end > 0 {
		fmt.Println("\"Start Index < End Index\"]")
		return 1
	}
	tagIdx := os.Getenv("INDEX_TAG") == "1"
	var entry *gpsd.TPVReport
	var jencoder = json.NewEncoder(os.Stdout)
	aidx := 0
	for err == nil && ((end > 0 && !endTime && cidx < end) || end == 0 || endTime) {
		entry, err = gpsdstruct.DeserializeTPVPos(f)
		if err == nil {
			aidx++
			if endTime && entry.Time.UnixMilli() >= end {
				break
			}
			if startTime && entry.Time.UnixMilli() < start {
				continue
			}
			if tagIdx {
				entry.Tag = strconv.Itoa(aidx - 1)
			}
			err = jencoder.Encode(entry)
			fmt.Println(",")
			cidx++
		}
	}
	if err != nil && err != io.EOF {
		fmt.Println("\"", err, "\"]")
		return 1
	}
	fmt.Println("{}]")
	return 0
}
