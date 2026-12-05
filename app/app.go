package app

import (
	"dup/analyzer"
	"dup/files"
	"dup/types"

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
	tempFolder   string
	events       chan any
	quit         chan struct{}
	archives     map[string]*Archive
	copyCommands []types.CopyCommand
	err          error
}

type Archive struct {
	archive *types.Archive
	moved   bool
	cleaned bool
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

	now := time.Now()
	app := &App{
		purgeFolder: now.Format("~~~purge:060102-150405~~~"),
		tempFolder:  now.Format("~~~temp:060102-150405~~~"),
		events:      make(chan any, 2*len(os.Args)-1),
		quit:        make(chan struct{}),
		archives:    map[string]*Archive{},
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
		app.archives[base] = &Archive{}
	}

	app.run()
}

func (app *App) run() {
	for base := range app.archives {
		go files.ScanArchive(base, app.events, app.quit)
	}
	scanned := map[string]bool{}
	originBase := app.bases[0]
	app.archives[originBase].moved = true
mainLoop:
	for {
		event := <-app.events
		// fmt.Printf("Event: %T\n", event)
		// fmt.Printf("Event: %T %s\n", event, dump.Dump(event))
		switch event := event.(type) {
		case types.FilesScanned:
			// fmt.Printf("files: %d | folders: %d | pending: %d\n", event.FilesScanned, event.FoldersScanned, event.FoldersToScan)
			// TODO UI
		case *types.Archive:
			archive := app.archives[event.Base]
			archive.archive = event
			scanned[event.Base] = true
			originBase := originBase
			if event.Base == originBase {
				for base := range app.archives {
					if base != originBase && scanned[base] {
						app.analyze(base)
					}
				}
			} else {
				if s, ok := scanned[originBase]; s && ok {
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
				files.CopyFiles(originBase, app.copyCommands, app.events, app.quit)
			}

		case types.FilesCopied:
			archives := map[string]*types.Archive{}
			for base, archive := range app.archives {
				archives[base] = archive.archive
			}
			go files.SetFolderIds(originBase, archives, app.events, app.quit)

		case types.FolderIdsSet:
			for _, base := range app.bases {
				go files.CleanUp(base, app.events, app.quit)
			}

		case types.CleanedUp:
			archive := app.archives[event.Base]
			archive.cleaned = true
			allCleaned := true
			for _, arc := range app.archives {
				if !arc.moved {
					allCleaned = false
					break
				}
			}
			if allCleaned {
				break mainLoop
			}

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
	originArchive := app.archives[app.bases[0]]
	copyArchive := app.archives[copyBase]
	analysis := analyzer.Analyze(originArchive.archive, copyArchive.archive)
	for _, analysisCmd := range *analysis {
		if copyCmd, ok := analysisCmd.(types.Copy); ok {
			added := false
			for cmdIdx := range app.copyCommands {
				cmd := &app.copyCommands[cmdIdx]
				if cmd.Origin.Path == string(copyCmd.Origin.Path) {
					cmd.CopyBases = append(cmd.CopyBases, copyBase)
					added = true
					break
				}
			}
			if !added {
				app.copyCommands = append(app.copyCommands, types.CopyCommand{
					Origin:    copyCmd.Origin,
					CopyBases: []string{copyBase},
				})
			}
		}
	}

	go files.MoveFiles(copyBase, analysis, app.events, app.quit, app.tempFolder, app.purgeFolder)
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
