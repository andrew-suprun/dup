package ui

import (
	"fmt"
	"log"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

var (
	styleScreenTooSmall = lipgloss.NewStyle().Foreground(lipgloss.Color("#7D56F4")).Background(lipgloss.Color("9")).Bold(true)
	styleFile           = lipgloss.NewStyle().Foreground(lipgloss.Color("231")).Background(lipgloss.Color("17"))
	styleFileSelected   = lipgloss.NewStyle().Foreground(lipgloss.Color("231")).Background(lipgloss.Color("17")).Bold(true)
	styleProgressBar    = lipgloss.NewStyle().Foreground(lipgloss.Color("231")).Background(lipgloss.Color("33")).Bold(true)
)

func (m model) View() string {
	s := m.state
	s.reset()

	if s.screenWidth < 80 || s.screenHeight < 24 {
		return s.renderTooSmall()
	}

	switch s.appState {
	case scanning:
		s.renderScanning()
	case scanned:
		s.renderScanned(true)
	case moving:
		s.renderScanned(false)
	}

	return s.builder.String()
}

func (s *state) renderScanning() {
	s.setStyle(styleFile)
	for idx, base := range s.bases {
		s.textf("%s: scanned: %d", base, s.filesScanned[idx])
		s.newLine()
	}
	s.clearScreen()
	// for range s.screenHeight - len(s.bases) - 1 {
	// 	s.newLine()
	// }
}

func (s *state) renderScanned(confirm bool) {
	// s.setStyle(styleFile)
	s.setStyle(styleFileSelected)
	s.textf("Origin: %s  files to copy: %d", s.bases[0], len(s.copyCommands))
	s.newLine()
	for i := 1; i < len(s.bases); i++ {
		s.textf("Copy:   %s  files to purge: %d  files to move: %d", s.bases[i], s.toPurge[i], s.toMove[i])
		s.newLine()
	}
	newLines := s.screenHeight - len(s.bases)
	if confirm {
		newLines -= 3
		s.newLine()
		s.text("Confirm? y/n")
		s.newLine()
	}
	s.clearScreen()
	// for range s.screenHeight - len(s.bases) - 3 {
	// 	s.newLine()
	// }
}

func (s *state) reset() {
	s.builder.Reset()
	s.x, s.y = 0, 0
}

func (s *state) renderTooSmall() string {
	s.setStyle(styleScreenTooSmall)
	for range s.screenHeight / 2 {
		s.newLine()
	}
	x := (s.screenWidth - 12) / 2
	for range x {
		s.text(" ")
	}
	s.text("Too Small...")
	s.newLine()
	log.Printf("y=%d screenHeight=%d", s.y, s.screenHeight)
	for s.y < s.screenHeight {
		s.newLine()
	}
	return s.builder.String()
}

func (s *state) setStyle(style lipgloss.Style) {
	s.style = style
}

func (s *state) text(texts ...string) {
	for _, text := range texts {
		runes := []rune(text)
		s.x += len(runes)
		s.builder.WriteString(s.style.Render(text))
	}
}

func (s *state) textf(format string, v ...any) {
	text := fmt.Sprintf(format, v...)
	s.text(text)
}

func (s *state) newLine() {
	for s.x < s.screenWidth {
		s.builder.WriteString(s.style.Render(" "))
		s.x++
	}
	s.builder.WriteString(s.style.Render("\n"))
	s.x = 0
	s.y++
}

func (s *state) clearScreen() {
	s.setStyle(styleFile)
	for s.y < s.screenHeight-1 {
		s.newLine()
	}
}

func (s *state) progressBar(done, size, width int) string {
	runes := make([]rune, width)
	value := 0
	if size > 0 {
		value = (done*width*8 + size/2) / size
	}
	idx := 0
	for ; idx < value/8; idx++ {
		runes[idx] = '█'
	}
	if value%8 > 0 {
		runes[idx] = []rune{' ', '▏', '▎', '▍', '▌', '▋', '▊', '▉'}[value%8]
		idx++
	}
	for ; idx < int(width); idx++ {
		runes[idx] = ' '
	}
	return s.style.Render(string(runes))
}

func formatSize(size int) string {
	str := fmt.Sprintf("%15d", size)
	slice := []string{str[:3], str[3:6], str[6:9], str[9:12]}
	b := strings.Builder{}
	for _, s := range slice {
		b.WriteString(s)
		if s == " " || s == "   " {
			b.WriteString(" ")
		} else {
			b.WriteString(",")
		}
	}
	b.WriteString(str[12:])
	return b.String()
}
