package app

import (
	"dup/analyzer"
	"dup/files"
	"dup/lifecycle"
	"dup/types"
	"io"

	"golang.org/x/text/unicode/norm"

	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"
)

type App struct {
	bases        []string
	purgeFolder  string
	tempFolder   string
	appEvents    chan any
	uiInput      chan any
	uiOutput     chan any
	archives     map[string]*Archive
	copyCommands []types.CopyCommand
	scanned      map[string]bool
	lc           *lifecycle.Lifecycle
}

type Archive struct {
	archive *types.Archive
	moved   bool
	cleaned bool
}

func Run(uiOutput chan any, uiInput chan any) {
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
		appEvents:   make(chan any, 2*len(os.Args)-1),
		uiInput:     uiInput,
		uiOutput:    uiOutput,
		scanned:     map[string]bool{},
		lc:          lifecycle.New(),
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

	app.archives[app.bases[0]].moved = true
	for base := range app.archives {
		go files.ScanArchive(base, app.appEvents, app.lc)
	}

	for !app.lc.ShoudStop() {
		select {
		case appEvent := <-app.appEvents:
			app.handleAppEvent(appEvent)
		case uiEvent := <-app.uiInput:
			app.handleUiInput(uiEvent)
		}
	}
}

func (app *App) handleAppEvent(event any) {
	originBase := app.bases[0]
	// log.Printf("Event: %T\n", event)
	// log.Printf("Event: %T %s\n", event, dump.Dump(event))
	switch event := event.(type) {
	case types.FilesScanned:
		// log.Printf("files: %d | folders: %d | pending: %d\n", event.FilesScanned, event.FoldersScanned, event.FoldersToScan)
		// TODO UI
	case *types.Archive:
		archive := app.archives[event.Base]
		archive.archive = event
		app.scanned[event.Base] = true
		if event.Base == originBase {
			for base := range app.archives {
				if base != originBase && app.scanned[base] {
					app.analyze(base)
				}
			}
		} else {
			if s, _ := app.scanned[originBase]; s {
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
			files.CopyFiles(originBase, app.copyCommands, app.appEvents, app.lc)
		}

	case types.FilesCopied:
		archives := map[string]*types.Archive{}
		for base, archive := range app.archives {
			archives[base] = archive.archive
		}
		go files.SetFolderIds(originBase, archives, app.appEvents, app.lc)

	case types.FolderIdsSet:
		for _, base := range app.bases {
			go files.CleanUp(base, app.appEvents, app.lc)
		}

	case types.CleanedUp:
		archive := app.archives[event.Base]
		archive.cleaned = true
		allCleaned := true
		for _, arc := range app.archives {
			if !arc.cleaned {
				allCleaned = false
				break
			}
		}
		if allCleaned {
			app.lc.Stop()
			app.uiOutput <- types.Quit{}
		}

	case error:
		fmt.Println("ERROR", event)
		app.lc.Stop()
		app.uiOutput <- types.Quit{}

	default:
		log.Panicf("### Unexpected Event: %T", event)
	}
}

func (app *App) handleUiInput(event any) {
	switch event := event.(type) {
	case types.RequestQuit:
		_ = event
		app.lc.Stop()
		app.uiOutput <- types.Quit{}
	}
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

	go files.MoveFiles(copyBase, analysis, app.appEvents, app.lc, app.tempFolder, app.purgeFolder)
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
