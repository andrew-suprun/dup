package main

import (
	"dup/files"
	"fmt"
	"os"
)

var events = make(chan any, 2*len(os.Args)-1)
var quit = make(chan struct{})

func main() {
	files.CleanUp(os.Args[1], events, quit)
	event := <-events
	fmt.Printf("%T: %#v\n", event, event)
}
