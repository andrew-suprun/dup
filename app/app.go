package app

import (
	"dup/analyzer"
	"dup/files"
	"dup/metas"

	"golang.org/x/text/unicode/norm"

	"fmt"
	"io"
	"log"
	"os"
	"os/signal"
	"path/filepath"
	"time"
)

type App struct {
	bases       []string
	purgeFolder string
	events      chan any
	quit        chan struct{}
	finished    []bool
}

func Run() {
	quit := make(chan struct{})
	go handleInterrupts(quit)

	logName := os.Getenv("DUP_LOG")
	if logName != "" {
		logFile, err := os.Create(logName)
		if err != nil {
			fmt.Println(err)
			os.Exit(1)
		}
		defer logFile.Close()

		log.SetOutput(logFile)
		log.SetFlags(log.Lmicroseconds)
	} else {
		log.SetOutput(io.Discard)
	}

	app := &App{
		purgeFolder: time.Now().Format("~~~060102-150405~~~"),
		events:      make(chan any, 2*len(os.Args)-1),
		quit:        make(chan struct{}),
		finished:    make([]bool, len(os.Args)-1),
	}

	for _, path := range os.Args[1:] {
		err := os.MkdirAll(path, 0755)
		if err != nil {
			log.Printf("Failed to scan archives: %v\n", err)
			panic(err)
		}
		base, err := AbsPath(path)
		if err != nil {
			log.Printf("Failed to read base: %q: %v\n", path, err)
			panic(err)
		}
		app.bases = append(app.bases, base)
	}

	app.run()
}

func (app *App) run() {
	for idx, base := range app.bases {
		go files.ScanArchive(idx, base, app.events, app.quit)
	}
	scanned := make([]bool, len(app.bases))
	moved := make([]bool, len(app.bases))
	moved[0] = true
	archives := make([]*metas.Folder, len(app.bases))
	analyses := make([]*analyzer.Analysis, len(app.bases))
scanLoop:
	for {
		event := <-app.events
		// fmt.Printf("Event: %T %s\n", event, dump.Dump(event))
		switch event := event.(type) {
		case metas.FolderScanned:
			// fmt.Printf("files: %d | folders: %d | pending: %d\n", event.FilesScanned, event.FoldersScanned, event.FoldersToScan)
			// TODO UI
		case metas.ArchiveScanned:
			archives[event.Idx] = event.Base
			scanned[event.Idx] = true
			if event.Idx == 0 {
				for i := range app.bases[1:] {
					idx := i + 1
					if scanned[idx] {
						analyses[idx] = analyzer.Analyze(archives[0].Clone(), archives[idx], app.purgeFolder)
						if len(analyses[idx].Move) > 0 {
							go files.MoveFiles(idx, app.bases[idx], analyses[idx].Move, app.events)
						} else {
							moved[idx] = true
						}
					}
				}
			} else {
				if scanned[0] {
					idx := event.Idx
					analyses[idx] = analyzer.Analyze(archives[0].Clone(), archives[idx], app.purgeFolder)
					if len(analyses[idx].Move) > 0 {
						go files.MoveFiles(idx, app.bases[idx], analyses[idx].Move, app.events)
					} else {
						moved[idx] = true
					}
				}
			}

		case metas.FilesMoved:
			fmt.Println("metas.FilesMoved", event.Idx)
			moved[event.Idx] = true
			allMoved := true
			for _, s := range moved {
				if !s {
					allMoved = false
					break
				}
			}
			if allMoved {
				break scanLoop
			}

		case error:
			fmt.Println("ERROR", event)
			close(app.quit)

		default:
			log.Panicf("### Unexpected Event: %T", event)
		}
	}
	fmt.Println("DONE")
}

func AbsPath(path string) (string, error) {
	var err error
	path, err = filepath.Abs(path)
	path = norm.NFC.String(path)
	if err != nil {
		return "", err
	}

	_, err = os.Stat(path)
	if err != nil {
		return "", err
	}
	return path, nil
}

func handleInterrupts(quit chan struct{}) {
	c := make(chan os.Signal, 1)
	signal.Notify(c, os.Interrupt)
	<-c
	signal.Reset()
	close(quit)
}
