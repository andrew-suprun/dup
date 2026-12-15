package ui

import (
	"dup/analyzer"
	"dup/files"

	"log"
	"math"
	"slices"
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	s := m.state
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		s.screenHeight = msg.Height
		s.screenWidth = msg.Width

	case tea.KeyMsg:
		switch msg.String() {
		case "esc":
			return m, tea.Quit
		case "y":
			if s.appState == scanned {
				s.appState = confirmed
				go files.ProcessActions(s.actions, s.purgeFolder, s.tempFolder, s.link)
			}
			return m, nil
		case "n":
			if s.appState == scanned {
				return m, tea.Quit
			}
		case "up":
			s.progressStats.LineOffset--

		case "down":
			s.progressStats.LineOffset++

		case "pgup":
			s.progressStats.LineOffset -= s.screenHeight - 1

		case "pgdown":
			s.progressStats.LineOffset += s.screenHeight - 1

		case "home":
			s.progressStats.LineOffset = 0

		case "end":
			s.progressStats.LineOffset = math.MaxInt
		}
	case files.FilesScanned:
		s.filesScanned[s.baseIdx(msg.Base)] = msg.Scanned

	case *files.Archive:
		s.archives[s.baseIdx(msg.Base)] = msg
		allScanned := !slices.ContainsFunc(s.archives, func(arc *files.Archive) bool { return arc == nil })
		if allScanned {
			s.actions = analyzer.CalculateActions(s.archives)

			for _, archiveMoves := range s.actions.ArchivesMoves {
				stats := &ArchiveStats{Base: archiveMoves.Base}
				s.progressStats.Stats = append(s.progressStats.Stats, stats)
				for _, action := range archiveMoves.FileActions {
					if purgeAction, ok := action.(files.Purge); ok {
						stats.Details = append(stats.Details, FileStats{Path: purgeAction.Path})
					}
				}
			}

			stats := &ArchiveStats{Base: s.actions.ArchiveCopies.Base}
			s.progressStats.Stats = append(s.progressStats.Stats, stats)
			for _, copyAction := range s.actions.ArchiveCopies.CopyActions {
				stats.Details = append(stats.Details, FileStats{Path: copyAction.Origin.Path, Size: copyAction.Origin.Size})
				s.progressStats.TotalCopySize += copyAction.Origin.Size
			}

			s.appState = scanned
		}

	case files.FilePurged:
		for _, stats := range s.progressStats.Stats {
			if msg.Base == stats.Base {
				stats.Details = stats.Details[1:]
			}
		}

	case files.CopyStarted:
		if !s.progressStats.CopyingStarted {
			s.progressStats.CopyingStarted = true
			s.progressStats.CopyingStartedTime = time.Now()
		}

	case files.CopyProgress:
		for _, stats := range s.progressStats.Stats {
			if msg.Base == stats.Base {
				stats.Copied += msg.Copied
				s.progressStats.TotalCopied += int64(msg.Copied)
			}
		}

	case files.CopyFinished:
		for _, stats := range s.progressStats.Stats {
			if msg.Base == stats.Base {
				stats.Details = stats.Details[1:]
				stats.Copied = 0
			}
		}

	case files.FilesProcessed:
		s.appState = settingFolderIds
		go files.SetFolderIds(s.archives, s.link)

	case files.FolderIdsSet:
		s.appState = cleaningUp
		for _, base := range s.bases {
			go files.CleanUp(base, s.link)
		}

	case files.CleanedUp:
		s.cleanedUp[s.baseIdx(msg.Base)] = true
		allCleanedUp := !slices.ContainsFunc(s.cleanedUp, func(cleanedUp bool) bool { return !cleanedUp })
		if allCleanedUp {
			return m, tea.Quit
		}
		return m, nil

	case files.Error:
		log.Panicf("Handle Error: %T %v\n", msg, msg)
		return m, tea.Quit

	default:
		log.Panicf("Unknown msg: %T %v\n", msg, msg)
	}
	return m, nil
}
