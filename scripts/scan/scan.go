package main

import (
	"dup/dump"
	"dup/files"
	"dup/types"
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
			if _, ok := event.(types.Archive); ok {
				quit <- struct{}{}
			}
		}
	}()
	files.ScanArchive(os.Args[1], eventChan, quit)
	<-quit
}
