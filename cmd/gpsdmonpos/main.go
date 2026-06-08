package main

import (
	"errors"
	"fmt"
	"github.com/stratoberry/go-gpsd"
	"golang.captainalm.com/gpsdmon/gpsdstruct"
	"log"
	"os"
	"os/signal"
	"strconv"
	"sync"
	"syscall"
	"time"
)

var (
	buildName    = ""
	buildVersion = "develop"
	buildDate    = ""
)

func main() {
	log.Printf("%s #%s (%s) : (C) Captain ALM 2026 : BSD 3-Clause License\n", buildName, buildVersion, buildDate)
	if len(os.Args) < 2 {
		fmt.Println("\nUsage:\n" + buildName + " <store path|-> [interval duration] [endpoint]")
		os.Exit(1)
	} else {
		var err error = nil
		if os.Getenv("MIN_MODE") != "" {
			var mm int
			mm, err = strconv.Atoi(os.Getenv("MIN_MODE"))
			if err == nil {
				minMode = gpsd.Mode(mm)
			} else {
				err = nil
			}
		}
		if len(os.Args) > 2 {
			interval, err = time.ParseDuration(os.Args[2])
			if err != nil {
				log.Fatal(err)
			}
		} else {
			interval = 0
		}
		if os.Getenv("TIMEOUT") != "" {
			var to time.Duration
			to, err = time.ParseDuration(os.Getenv("TIMEOUT"))
			if err == nil {
				if to > interval*2 {
					timeout = to
				} else {
					timeout = interval * 2
				}
			} else {
				var to int
				to, err = strconv.Atoi(os.Getenv("TIMEOUT"))
				if err == nil {
					if time.Duration(to)*time.Millisecond > interval*2 {
						timeout = time.Duration(to) * time.Millisecond
					} else {
						timeout = interval * 2
					}
				} else {
					timeout = interval * 2
				}
			}
		} else {
			timeout = interval * 2
		}
		os.Exit(exec())
	}
}

func getGPSDSession() (ses *gpsd.Session) {
	var err error
	if len(os.Args) > 3 {
		ses, err = gpsd.DialTimeout(os.Args[3], timeout)
		if err != nil {
			ses, err = gpsd.DialIPv6Timeout(os.Args[3], timeout)
			if err != nil {
				log.Println(err)
			}
		}
	}
	if err != nil || len(os.Args) < 4 {
		ses, err = gpsd.DialTimeout(gpsd.DefaultAddress, timeout)
		if err != nil {
			ses, err = gpsd.DialIPv6Timeout(gpsd.DefaultAddress, timeout)
			if err != nil {
				log.Println(err)
				return nil
			}
		}
	}
	if ses != nil {
		err = ses.WatchWithTimeout(timeout)
	}
	return ses
}

var f *os.File = nil
var sigs chan os.Signal = nil
var mtx = &sync.Mutex{}
var minMode = gpsd.NoValueSeen
var timeout = time.Duration(0)

func exec() (osRetVal int) {
	var err error
	if os.Args[1] == "-" {
		f = os.Stdout
	} else {
		f, err = os.OpenFile(os.Args[1], os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	}
	if err != nil {
		log.Print(err)
		return 1
	}
	defer func() {
		log.Println("Closing store file...")
		if err := f.Close(); err != nil {
			log.Print(err)
			osRetVal = 1
		}
	}()
	var fi os.FileInfo
	fi, err = f.Stat()
	if err != nil {
		log.Print(err)
		return 1
	}
	if (fi.Size() % gpsdstruct.TPVPosEntrySize) != 0 {
		log.Println("Fixing Broken Trailing Entry")
		_, err = f.Write(make([]byte, gpsdstruct.TPVPosEntrySize-(fi.Size()%gpsdstruct.TPVPosEntrySize)))
	}
	if err != nil {
		log.Print(err)
		return 1
	}

	active := true
	ses := getGPSDSession()
	closeChan := make(chan struct{})
	katieSwan := false // Oh no
	if ses != nil {
		sigs = make(chan os.Signal, 1)
		signal.Notify(sigs, syscall.SIGINT, syscall.SIGTERM)
		go func() {
			<-sigs
			signal.Stop(sigs)
			close(closeChan)
			active = false
			log.Println("Shutting down...")
			err := ses.Close()
			if err != nil && !errors.Is(err, gpsd.ErrConnClosed) {
				log.Print(err)
				osRetVal = 1
			}
		}()
		for active {
			ses.AddFilter("TPV", tpvFilter)

			err = ses.Wait()
			if err != nil {
				log.Println(err)
			}

			if active && interval > 0 {
				select {
				case <-time.After(interval):
				case <-closeChan:
					active = false
				}
			}

			if active {
				ses = getGPSDSession()
				if ses == nil {
					katieSwan = true
					break
				}
			}
		}
		mtx.Lock() // Make sure running filter saves data if any
		defer mtx.Unlock()
	} else {
		katieSwan = true
	}
	if katieSwan {
		log.Print("Could not connect to GPSD Session.")
		return 1
	}
	return 0
}

var lastSave = time.Time{}
var interval = time.Duration(0)
var lastReport *gpsd.TPVReport = nil

func tpvFilter(r interface{}) {
	report := r.(*gpsd.TPVReport)
	mtx.Lock()
	defer mtx.Unlock()
	if report.Mode < minMode {
		if os.Getenv("DEBUG") == "1" {
			log.Println("I", interval, report, minMode)
		}
		return
	}
	if report.Time.Before(gpsdstruct.GPSMinTime) {
		if os.Getenv("DEBUG") == "1" {
			log.Println(interval, report, "Less Than GPS Time")
		}
		return
	}
	var err error = nil
	if interval == 0 {
		err = gpsdstruct.SerializeTPVPos(report, f)
		if os.Getenv("DEBUG") == "1" {
			log.Println(interval, report, err)
		}
	} else if lastSave.IsZero() || (report.Time.Sub(lastSave).Milliseconds() == interval.Milliseconds()) {
		lastSave = report.Time
		lastReport = nil
		err = gpsdstruct.SerializeTPVPos(report, f)
		if os.Getenv("DEBUG") == "1" {
			log.Println("A", interval, report, err, lastSave, lastReport)
		}
	} else if report.Time.Sub(lastSave).Milliseconds() > interval.Milliseconds() {
		lastSave = lastReport.Time
		err = gpsdstruct.SerializeTPVPos(lastReport, f)
		lastReport = report
		if os.Getenv("DEBUG") == "1" {
			log.Println("C", interval, report, err, lastSave, lastReport)
		}
	} else {
		lastReport = report
		if os.Getenv("DEBUG") == "1" {
			log.Println("W", interval, report, err, lastSave, lastReport)
		}
	}
	if err != nil {
		log.Println(err)
		sigs <- os.Interrupt
	}
}
