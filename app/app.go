package app

import (
	"dup/analyzer"
	"dup/files"
	"dup/metas"
	"strings"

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
	bases        []string
	purgeFolder  string
	events       chan any
	quit         chan struct{}
	finished     []bool
	analyses     []*analyzer.Analysis
	copyCommands []metas.CopyCommand
	archives     []*metas.Folder
	moved        []bool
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
	app.analyses = make([]*analyzer.Analysis, len(app.bases))
	app.archives = make([]*metas.Folder, len(app.bases))
	app.moved = make([]bool, len(app.bases))
	for idx, base := range app.bases {
		go files.ScanArchive(idx, base, app.events, app.quit)
	}
	scanned := make([]bool, len(app.bases))
	app.moved[0] = true
mainLoop:
	for {
		event := <-app.events
		// fmt.Printf("Event: %T\n", event)
		// fmt.Printf("Event: %T %s\n", event, dump.Dump(event))
		switch event := event.(type) {
		case metas.FolderScanned:
			// fmt.Printf("files: %d | folders: %d | pending: %d\n", event.FilesScanned, event.FoldersScanned, event.FoldersToScan)
			// TODO UI
		case metas.ArchiveScanned:
			app.archives[event.Idx] = event.Archive
			scanned[event.Idx] = true
			if event.Idx == 0 {
				for i := range app.bases[1:] {
					idx := i + 1
					if scanned[idx] {
						app.analyze(idx)
					}
				}
			} else {
				if scanned[0] {
					app.analyze(event.Idx)
				}
			}

		case metas.FilesMoved:
			app.moved[event.Idx] = true
			allMoved := true
			for _, s := range app.moved {
				if !s {
					allMoved = false
					break
				}
			}
			if allMoved {
				break mainLoop
			}

		case error:
			fmt.Println("ERROR", event)
			close(app.quit)

		default:
			log.Panicf("### Unexpected Event: %T", event)
		}
	}
	files.CopyFiles(app.copyCommands, app.events, app.quit)
	// TODO walk folder tree to add ID meta
	// TODO remove empty folders
	fmt.Println("DONE")
}

func (app *App) analyze(idx int) {
	app.analyses[idx] = analyzer.Analyze(app.archives[0].Clone(), app.archives[idx], app.purgeFolder)
	for _, path := range app.analyses[idx].Copy {
		originFile := app.archives[0].FindByPath(strings.Split(path, "/"))
		added := false
		for cmdIdx := range app.copyCommands {
			cmd := &app.copyCommands[cmdIdx]
			if cmd.Origin == originFile {
				cmd.CopyBases = append(cmd.CopyBases, app.bases[idx])
				added = true
				break
			}
		}
		if !added {
			app.copyCommands = append(app.copyCommands, metas.CopyCommand{
				Origin:    originFile,
				CopyBases: []string{app.bases[idx]},
			})
		}
	}
	go files.MoveFiles(idx, app.bases[idx], app.analyses[idx].Move, app.events, app.quit)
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
