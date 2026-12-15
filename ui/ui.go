package ui

import (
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
	filesScanned []int
	archives     []*files.Archive
	// analyses      []*files.Analysis
	// copyCommands  []files.Copy
	cleanedUp     []bool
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
	settingFolderIds
	cleaningUp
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
			progressStats: ProgressStats{},
			builder:       &strings.Builder{},
			filesScanned:  make([]int, len(bases)),
			cleanedUp:     make([]bool, len(bases)),
		},
	}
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

func (state *state) baseIdx(base string) int {
	return slices.Index(state.bases, base)
}
