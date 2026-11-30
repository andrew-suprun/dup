package main

import (
	"dup/dump"
	"dup/events"
	"dup/files"
	"fmt"
	"os"
)

func main() {
	eventChan := make(chan any, 1)
	quit := make(chan struct{})
	go func() {
		for {
			event := <-eventChan
			fmt.Println(dump.Dump(event))
			if _, ok := event.(events.Archive); ok {
				quit <- struct{}{}
			}
		}
	}()
	files.ScanArchive(os.Args[1], eventChan, quit)
	<-quit
}
