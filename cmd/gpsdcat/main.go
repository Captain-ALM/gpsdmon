package main

import (
	"encoding/json"
	"fmt"
	"github.com/stratoberry/go-gpsd"
	"golang.captainalm.com/gpsdmon/gpsdstruct"
	"log"
	"os"
	"strconv"
	"time"
)

var (
	buildVersion = "develop"
	buildDate    = ""
)

func main() {
	if len(os.Args) < 2 {
		log.Printf("gpsdcat #%s (%s) : (C) Captain ALM 2025 : BSD 3-Clause License\n", buildVersion, buildDate)
		fmt.Println("\n\nUsage:\ngpsdcat <store path> [start index inclusive|start date-time inclusive] [end index exclusive|end date-time exclusive]")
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
					log.Fatal("[\"", err, "\"]")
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
					log.Fatal("[\"", err, "\"]")
				}
				endTime = true
				end = t.UnixMilli()
			}
		}
		f, err := os.Open(os.Args[1])
		if err != nil {
			log.Fatal("[\"", err, "\"]")
		}
		defer func() { _ = f.Close() }()
		log.Println("[")
		var cidx int64 = 0
		if start > 0 && !startTime {
			off, err := f.Seek(start*gpsdstruct.TPVEntrySize, 0)
			if err != nil {
				log.Fatal("\"", err, "\"]")
			} else if off != start*gpsdstruct.TPVEntrySize {
				log.Fatal("\"Seek Target Not Reached\"]")
			}
			cidx = start
		}
		if !startTime && !endTime && end < start && end > 0 {
			log.Fatal("\"Start Time < End Time\"]")
		}
		var entry *gpsd.TPVReport
		var jencoder = json.NewEncoder(os.Stdout)
		for err == nil && ((end > 0 && !endTime && cidx < end) || end == 0) {
			entry, err = gpsdstruct.DeserializeTPV(f)
			if err == nil {
				if startTime && entry.Time.UnixMilli() < start {
					continue
				}
				if endTime && entry.Time.UnixMilli() >= end {
					break
				}
				err = jencoder.Encode(entry)
				log.Println(",")
				cidx++
			}
		}
		if err != nil {
			log.Fatal("\"", err, "\"]")
		}
		log.Println("{}]")
		os.Exit(0)
	}
}
