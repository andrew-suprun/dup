package ui

import (
	"dup/analyzer"
	"dup/files"
	"dup/lifecycle"
	"log"
	"slices"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type model struct {
	state *state
}

type state struct {
	bases       []string
	purgeFolder string
	tempFolder  string
	link        *Link

	// stats
	appState
	filesScanned  []int
	archives      []*files.Archive
	analyses      []*files.Analysis
	copyCommands  []files.Copy
	moved         []bool
	progressStats []ProgressStats

	// renderer
	builder      *strings.Builder
	screenHeight int
	screenWidth  int
	x, y         int
	style        lipgloss.Style
}

type ProgressStats struct {
	path    string
	copied  int
	details bool
}

type appState int

const (
	scanning appState = iota
	scanned
	moving
)

type Link struct {
	lc   *lifecycle.Lifecycle
	tea  *tea.Program
	msgs chan any
}

func newLink(program *tea.Program) *Link {
	msgs := make(chan any, 1)
	link := &Link{
		lc:   lifecycle.New(),
		tea:  program,
		msgs: msgs,
	}
	go func() {
		for {
			msg := <-msgs
			link.tea.Send(msg)
		}
	}()
	return link
}

func (link *Link) Started() {
	link.lc.Started()
}

func (link *Link) Finished() {
	link.lc.Finished()
}

func (link *Link) ShoudStop() bool {
	res := link.lc.ShoudStop()
	return res
}

func (link *Link) Send(event any) {
	link.msgs <- event
}

func Run(bases []string) {
	now := time.Now()
	m := model{
		state: &state{
			bases:       bases,
			purgeFolder: now.Format("~~~purge:060102-150405~~~"),
			tempFolder:  now.Format("~~~temp:060102-150405~~~"),

			archives:      make([]*files.Archive, len(bases)),
			analyses:      make([]*files.Analysis, len(bases)),
			moved:         make([]bool, len(bases)),
			progressStats: make([]ProgressStats, len(bases)),
			builder:       &strings.Builder{},
			filesScanned:  make([]int, len(bases)),
		},
	}
	m.state.moved[0] = true
	program := tea.NewProgram(m, tea.WithAltScreen())
	m.state.link = newLink(program)
	for i := range len(m.state.bases) {
		m.state.progressStats[i].fileIdx = -1
	}

	for _, base := range bases {
		go files.ScanArchive(base, m.state.link)
	}

	if _, err := program.Run(); err != nil {
		log.Fatal(err)
	}
	m.state.link.lc.Stop()
}

func (m model) Init() tea.Cmd {
	return nil
}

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
				s.appState = moving
				for i := 1; i < len(s.bases); i++ {
					go files.MoveFiles(s.bases[i], *s.analyses[i], s.link, s.tempFolder, s.purgeFolder)
				}
			}
			return m, nil
		case "n":
			if s.appState == scanned {
				return m, tea.Quit
			}
		}
	case files.FilesScanned:
		s.filesScanned[s.baseIdx(msg.Base)] = msg.Scanned

	case *files.Archive:
		s.archives[s.baseIdx(msg.Base)] = msg
		allScanned := !slices.ContainsFunc(s.archives, func(arc *files.Archive) bool { return arc == nil })
		if allScanned {
			for i := 1; i < len(s.bases); i++ {
				copyBase := s.bases[i]
				copyAnalysis := analyzer.Analyze(s.archives[0], s.archives[i])
				s.analyses[i] = copyAnalysis

				for _, analysisCmd := range *copyAnalysis {
					if cmd, ok := analysisCmd.(files.Copy); ok {
						added := false
						for cmdIdx := range s.copyCommands {
							existingCmd := &s.copyCommands[cmdIdx]
							if cmd.Origin.Path == existingCmd.Origin.Path {
								existingCmd.CopyBases = append(existingCmd.CopyBases, copyBase)
								added = true
								break
							}
						}
						if !added {
							s.copyCommands = append(s.copyCommands, files.Copy{
								Origin:    cmd.Origin,
								CopyBases: []string{copyBase},
							})
						}
					}
				}
			}
			// for idx, analysis := range s.analyses {
			// 	log.Print(s.bases[idx], dump.Dump(analysis))
			// }
			s.appState = scanned
		}

	case files.FilePurged:
		idx := s.baseIdx(msg.Base)
		stats := &s.progressStats[idx]
		analysis := s.analyses[idx]
		stats.fileIdx++
		for stats.fileIdx < len(*analysis)-1 {
			cmd := (*analysis)[stats.fileIdx]
			if _, ok := cmd.(files.FilePurged); ok {
				break
			}
		}

	case files.FileMoved:
		break

	case files.CopyFile:
		break

	case files.CopyFileProgress:
		break

	case files.FileCopied:
		break

	case files.FilesMoved:
		s.moved[s.baseIdx(msg.Base)] = true
		allMoved := true
		for _, m := range s.moved {
			allMoved = allMoved && m
		}
		if allMoved {
			go files.CopyFiles(s.bases[0], s.copyCommands, s.link)
		}

	case files.Error:
		log.Panicf("Handle Error: %T %v\n", msg, msg)
		s.link.lc.Stop()

	default:
		log.Panicf("Unknown msg: %T %v\n", msg, msg)
	}
	return m, nil
}

func (state *state) baseIdx(base string) int {
	return slices.Index(state.bases, base)
}
