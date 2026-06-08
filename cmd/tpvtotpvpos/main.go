package main

import (
	"fmt"
	"golang.captainalm.com/gpsdmon/gpsdstruct"
	"io"
	"log"
	"os"
)

var (
	buildName    = ""
	buildVersion = "develop"
	buildDate    = ""
)

type tpvPosWriter struct {
	targ io.Writer
	indx int8
}

func (t *tpvPosWriter) Write(p []byte) (n int, err error) {
	if len(p) == 0 {
		return t.targ.Write(p)
	}

	if t.indx > 0 {
		lft := gpsdstruct.TPVPosEntrySize - t.indx
		if int(lft) > len(p) {
			lft = int8(len(p))
		}
		if lft > 0 {
			var m int
			m, err = t.targ.Write(p[:lft])
			t.indx = int8(int(int(t.indx)+m) % gpsdstruct.TPVEntrySize)
			if err != nil {
				return m, err
			}
			p = p[m:]
			n += m
			lft = 0
		}
		if lft == 0 {
			if len(p) < gpsdstruct.EntrySizeTPVExt {
				t.indx += int8(len(p))
				n += len(p)
				return
			} else {
				t.indx = 0
				p = p[gpsdstruct.EntrySizeTPVExt:]
				n += gpsdstruct.EntrySizeTPVExt
			}
		} else {
			lft += gpsdstruct.EntrySizeTPVExt
			if len(p) < int(lft) {
				t.indx += int8(len(p))
				n += len(p)
				return
			} else {
				t.indx = 0
				p = p[lft:]
				n += int(lft)
			}
		}
	}

	for len(p)-gpsdstruct.TPVEntrySize > 0 {
		var m int
		m, err = t.targ.Write(p[:gpsdstruct.TPVPosEntrySize])
		if err != nil {
			t.indx = int8(int(m) % gpsdstruct.TPVEntrySize)
			return m, err
		}
		p = p[m+gpsdstruct.EntrySizeTPVExt:]
		n += m + gpsdstruct.EntrySizeTPVExt
	}

	if len(p) > 0 {
		var m int
		if gpsdstruct.TPVPosEntrySize-len(p) <= 0 {
			m, err = t.targ.Write(p[:gpsdstruct.TPVPosEntrySize])
		} else {
			m, err = t.targ.Write(p)
		}
		t.indx = int8(int(m) % gpsdstruct.TPVEntrySize)
		if err != nil {
			return m, err
		}
		p = p[m:]
		n += m
		t.indx += int8(len(p))
		n += len(p)
	}
	return
}

func main() {
	if len(os.Args) < 3 {
		log.Printf("%s #%s (%s) : (C) Captain ALM 2026 : BSD 3-Clause License\n", buildName, buildVersion, buildDate)
		fmt.Println("\nUsage:\n" + buildName + " <source path|-> <destination path|->")
		os.Exit(1)
	} else {
		os.Exit(exec())
	}
}

func exec() (rval int) {
	var err error = nil
	var fin *os.File
	if os.Args[1] == "-" {
		fin = os.Stdin
	} else {
		fin, err = os.Open(os.Args[1])
	}
	if err != nil {
		log.Print(err)
		return 1
	}
	defer func() { _ = fin.Close() }()
	var fout *os.File
	if os.Args[2] == "-" {
		fout = os.Stdout
	} else {
		fout, err = os.OpenFile(os.Args[2], os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	}
	if err != nil {
		log.Print(err)
		return 1
	}
	defer func() {
		log.Println("Closing store file...")
		if err := fout.Close(); err != nil {
			log.Print(err)
			rval = 1
		}
	}()
	_, err = io.Copy(&tpvPosWriter{targ: fout}, fin)
	if err != nil {
		log.Print(err)
		return 1
	}
	return 0
}
