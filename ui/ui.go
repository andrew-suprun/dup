package main

import (
	"dup/app"
	"dup/types"
	"log"

	tea "github.com/charmbracelet/bubbletea"
)

type model struct {
	tea          *tea.Program
	screenHeight int
	screenWidth  int
	input        chan any
	output       chan any
}

func main() {
	m := &model{
		input:  make(chan any, 1),
		output: make(chan any, 1),
	}
	program := tea.NewProgram(m, tea.WithAltScreen())
	m.tea = program

	go m.readInput()
	go app.Run(m.input, m.output)

	if _, err := program.Run(); err != nil {
		log.Fatal(err)
	}
}

func (m *model) readInput() {
	for {
		appEvent := <-m.input
		log.Printf("UI: read %T: %v\n", appEvent, appEvent)
		m.tea.Send(appEvent)
	}
}

func (m *model) Init() tea.Cmd {
	return nil
}

func (m *model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	log.Printf("got msg %T: %v\n", msg, msg)
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.screenHeight = msg.Height
		m.screenWidth = msg.Width

	case tea.KeyMsg:
		log.Println("got key", msg.String())
		switch msg.String() {
		case "esc":
			m.output <- types.RequestQuit{}
			return m, nil
		}

	case types.Quit:
		return m, tea.Quit
	}
	return m, nil
}

func (m *model) View() string {
	return ""
}
