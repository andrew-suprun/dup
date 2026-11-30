package app

import (
	"dup/analyzer"
	"dup/files"
	"dup/types"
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
	originBase   string
	purgeFolder  string
	events       chan any
	quit         chan struct{}
	archives     map[string]*Archive
	copyCommands []types.CopyCommand
	err          error
}

type Archive struct {
	meta     *types.Folder
	analysis *analyzer.Analysis
	moved    bool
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
		archives:    map[string]*Archive{},
	}

	for idx, path := range os.Args[1:] {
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
		if idx == 0 {
			app.originBase = base
		}
		app.archives[base] = &Archive{}
	}

	app.run()
}

func (app *App) run() {
	for base := range app.archives {
		go files.ScanArchive(base, app.events, app.quit)
	}
	scanned := map[string]bool{}
	app.archives[app.originBase].moved = true
mainLoop:
	for {
		event := <-app.events
		// fmt.Printf("Event: %T\n", event)
		// fmt.Printf("Event: %T %s\n", event, dump.Dump(event))
		switch event := event.(type) {
		case types.FolderScanned:
			// fmt.Printf("files: %d | folders: %d | pending: %d\n", event.FilesScanned, event.FoldersScanned, event.FoldersToScan)
			// TODO UI
		case types.ArchiveScanned:
			archive := app.archives[event.Base]
			archive.meta = event.Archive
			scanned[event.Base] = true
			if event.Base == app.originBase {
				for base := range app.archives {
					if base != app.originBase && scanned[base] {
						app.analyze(base)
					}
				}
			} else {
				if s, ok := scanned[app.originBase]; s && ok {
					app.analyze(event.Base)
				}
			}

		case types.FilesMoved:
			archive := app.archives[event.Base]
			archive.moved = true
			allMoved := true
			for _, arc := range app.archives {
				if !arc.moved {
					allMoved = false
					break
				}
			}
			if allMoved {
				files.CopyFiles(app.copyCommands, app.events, app.quit)
			}

		case types.FilesCopied:
			metas := map[string]*types.Folder{}
			for base, archive := range app.archives {
				metas[base] = archive.meta
			}
			go files.SetFolderIds(app.originBase, metas, app.events, app.quit)

		case types.FolderIdsSet:
			// TODO remove empty folders
			break mainLoop

		case error:
			fmt.Println("ERROR", event)
			if app.err == nil {
				close(app.quit)
				app.err = event
			}

		default:
			log.Panicf("### Unexpected Event: %T", event)
		}
	}
	fmt.Println("DONE")
}

func (app *App) analyze(copyBase string) {
	originArchive := app.archives[app.originBase]
	copyArchive := app.archives[copyBase]
	copyArchive.analysis = analyzer.Analyze(originArchive.meta.Clone(), copyArchive.meta.Clone(), app.purgeFolder)
	for _, path := range copyArchive.analysis.Copy {
		originFile := originArchive.meta.FindByPath(strings.Split(path, "/"))
		added := false
		for cmdIdx := range app.copyCommands {
			cmd := &app.copyCommands[cmdIdx]
			if cmd.Origin == originFile {
				cmd.CopyBases = append(cmd.CopyBases, copyBase)
				added = true
				break
			}
		}
		if !added {
			app.copyCommands = append(app.copyCommands, types.CopyCommand{
				Origin:    originFile,
				CopyBases: []string{copyBase},
			})
		}
	}
	go files.MoveFiles(copyBase, copyArchive.analysis.Move, app.events, app.quit)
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
