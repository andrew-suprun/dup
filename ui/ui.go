package ui

import (
	"dup/analyzer"
	"dup/files"
	"dup/lifecycle"
	"log"
	"math"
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
	filesScanned []int
	archives     []*files.Archive
	// analyses      []*files.Analysis
	// copyCommands  []files.Copy
	moved         []bool
	actions       *files.Actions
	progressStats ProgressStats

	// renderer
	builder      *strings.Builder
	screenHeight int
	screenWidth  int
	x, y         int
	style        lipgloss.Style
}

type ProgressStats struct {
	Stats              []*ArchiveStats
	LineOffset         int
	RemainingPurges    int
	RemainingCopies    int
	TotalCopySize      int64
	TotalCopied        int64
	CopyingStarted     bool
	CopyingStartedTime time.Time
}

type ArchiveStats struct {
	Base    string
	Copied  int64
	Details []FileStats
}

type FileStats struct {
	Path string
	Size int64
}

type appState int

const (
	scanning appState = iota
	scanned
	confirmed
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
			moved:         make([]bool, len(bases)),
			progressStats: ProgressStats{},
			builder:       &strings.Builder{},
			filesScanned:  make([]int, len(bases)),
		},
	}
	m.state.moved[0] = true
	program := tea.NewProgram(m, tea.WithAltScreen())
	m.state.link = newLink(program)
	m.state.progressStats.Stats = make([]*ArchiveStats, 0, len(bases))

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
		log.Printf("key: %s", msg.String())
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
				s.progressStats.RemainingPurges = len(stats.Details)
			}

			stats := &ArchiveStats{Base: s.actions.ArchiveCopies.Base}
			s.progressStats.Stats = append(s.progressStats.Stats, stats)
			for _, copyAction := range s.actions.ArchiveCopies.CopyActions {
				stats.Details = append(stats.Details, FileStats{Path: copyAction.Origin.Path, Size: copyAction.Origin.Size})
				s.progressStats.TotalCopySize += copyAction.Origin.Size
				log.Printf("#copy: %s (%d)", copyAction.Origin.Path, copyAction.Origin.Size)
			}
			s.progressStats.RemainingCopies = len(stats.Details)

			s.appState = scanned
		}

	case files.FilePurged:
		for _, stats := range s.progressStats.Stats {
			if msg.Base == stats.Base {
				stats.Details = stats.Details[1:]
				s.progressStats.RemainingPurges--
			}
		}

	case files.CopyStarted:
		log.Printf("#CopyStarted %q", msg.Path)
		// for _, stats := range s.progressStats.Stats {
		// 	if msg.Base == stats.Base {
		// 		stats.Copied = 0
		// 	}
		// }
		if !s.progressStats.CopyingStarted {
			s.progressStats.CopyingStarted = true
			s.progressStats.CopyingStartedTime = time.Now()
		}

	case files.CopyProgress:
		log.Printf("#CopyProgress %q: %d", msg.Path, msg.Copied)
		for _, stats := range s.progressStats.Stats {
			if msg.Base == stats.Base {
				stats.Copied += msg.Copied
				s.progressStats.TotalCopied += int64(msg.Copied)
			}
		}

	case files.CopyFinished:
		log.Printf("#CopyFinished %q: %d", msg.Path)
		for _, stats := range s.progressStats.Stats {
			if msg.Base == stats.Base {
				stats.Details = stats.Details[1:]
				s.progressStats.RemainingCopies--
				stats.Copied = 0
			}
		}

	case files.FilesProcessed:
		s.link.lc.Stop()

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
