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

	// renderer
	builder      *strings.Builder
	screenHeight int
	screenWidth  int
	x, y         int
	style        lipgloss.Style
}

type appState int

const (
	scanning appState = iota
	scanned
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
	link.lc.Done()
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

			archives: make([]*files.Archive, len(bases)),

			builder:      &strings.Builder{},
			filesScanned: make([]int, len(bases)),
		},
	}
	program := tea.NewProgram(m, tea.WithAltScreen())
	m.state.link = newLink(program)

	for _, base := range bases {
		go files.ScanArchive(base, m.state.link)
	}

	if _, err := program.Run(); err != nil {
		log.Fatal(err)
	}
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
			s.link.lc.Stop()
			return m, tea.Quit
		}
	case files.FilesScanned:
		log.Println("FilesScanned", msg.Base, "scanned", msg.Scanned)
		s.filesScanned[s.baseIdx(msg.Base)] = msg.Scanned

	case *files.Archive:
		log.Println("*files.Archive", msg.Base, "folders", len(msg.Folders), "files", len(msg.Files))
		s.archives[s.baseIdx(msg.Base)] = msg
		allScanned := !slices.ContainsFunc(s.archives, func(arc *files.Archive) bool { return arc == nil })
		if allScanned {
			s.appState = scanned
		}

	default:
		log.Panicf("Unknown msg: %T %v\n", msg, msg)
	}
	return m, nil
}

func (state *state) baseIdx(base string) int {
	return slices.Index(state.bases, base)
}
