package ui

import (
	"dup/app"
	"dup/types"
	"log"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type model struct {
	state *state
}

type state struct {
	tea          *tea.Program
	screenHeight int
	screenWidth  int
	input        chan any
	output       chan any

	builder *strings.Builder
	x, y    int
	style   lipgloss.Style
}

func Run() {
	m := model{
		state: &state{
			input:   make(chan any, 1),
			output:  make(chan any, 1),
			builder: &strings.Builder{},
		},
	}
	program := tea.NewProgram(m, tea.WithAltScreen())
	m.state.tea = program

	go m.readInput()
	go app.Run(m.state.input, m.state.output)

	if _, err := program.Run(); err != nil {
		log.Fatal(err)
	}
}

func (m model) readInput() {
	for {
		appEvent := <-m.state.input
		log.Printf("UI: read %T: %v\n", appEvent, appEvent)
		m.state.tea.Send(appEvent)
	}
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	log.Printf("got msg %T: %v\n", msg, msg)
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.state.screenHeight = msg.Height
		m.state.screenWidth = msg.Width
		log.Printf("screenHeight %d", m.state.screenHeight)

	case tea.KeyMsg:
		log.Println("got key", msg.String())
		switch msg.String() {
		case "esc":
			m.state.output <- types.RequestQuit{}
			return m, nil
		}

	case types.Quit:
		return m, tea.Quit
	}
	return m, nil
}

func (m model) ViewX() string {
	return ""
}
