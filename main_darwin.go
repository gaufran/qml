//go:build darwin

package main

/*
#cgo CFLAGS: -x objective-c -fobjc-arc
#cgo LDFLAGS: -framework Cocoa -framework Carbon
#include <stdlib.h>
#include "ui_darwin.h"
*/
import "C"

import (
	"log"
	"runtime"
	"strings"
	"sync"
)

var (
	mu      sync.RWMutex
	apps    []App
	cfg     Config
	current []Result
)

func init() {
	runtime.LockOSThread()
}

func main() {
	c, err := loadConfig(configPath())
	if err != nil {
		log.Fatalf("cannot load config %s: %v", configPath(), err)
	}
	cfg = c
	apps = scanApps(cfg.Paths)
	C.qmlRun()
}

func refresh() {
	c, err := loadConfig(configPath())
	if err != nil {
		log.Printf("cannot reload config, keeping previous one: %v", err)
		mu.RLock()
		c = cfg
		mu.RUnlock()
	}
	found := scanApps(c.Paths)
	mu.Lock()
	cfg = c
	apps = found
	mu.Unlock()
}

//export qmlSearch
func qmlSearch(query *C.char) *C.char {
	mu.RLock()
	found := results(apps, C.GoString(query), cfg.MaxResults)
	mu.RUnlock()
	current = found
	clean := strings.NewReplacer("\t", " ", "\n", " ")
	var b strings.Builder
	for _, r := range found {
		b.WriteString(clean.Replace(r.Title))
		b.WriteByte('\t')
		b.WriteString(clean.Replace(r.Icon))
		b.WriteByte('\n')
	}
	return C.CString(b.String())
}

//export qmlOpen
func qmlOpen(index C.int) {
	i := int(index)
	if i < 0 || i >= len(current) {
		return
	}
	if err := run(current[i].Command); err != nil {
		log.Printf("cannot run %v: %v", current[i].Command, err)
	}
}

//export qmlRefresh
func qmlRefresh() {
	go refresh()
}
