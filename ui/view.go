package ui

import (
	"fmt"
	"log"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

var (
	styleTitle          = lipgloss.NewStyle().Foreground(lipgloss.Color("226")).Background(lipgloss.Color("0")).Bold(true).Italic(true)
	styleScreenTooSmall = lipgloss.NewStyle().Foreground(lipgloss.Color("#7D56F4")).Background(lipgloss.Color("9")).Bold(true)
	styleFile           = lipgloss.NewStyle().Foreground(lipgloss.Color("231")).Background(lipgloss.Color("17"))
	styleFileSelected   = lipgloss.NewStyle().Foreground(lipgloss.Color("231")).Background(lipgloss.Color("19")).Bold(true)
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
		s.renderProgress(true)
	case confirmed:
		s.renderProgress(false)
	}

	log.Println("vvvv")
	skip := false
	builder := &strings.Builder{}
	for _, char := range s.builder.String() {
		if char == '\x1b' {
			skip = true
		} else if skip && char == 'm' {
			skip = false
		} else if !skip {
			if char == '\n' {
				builder.WriteRune('|')
			}
			builder.WriteRune(char)
		}
	}
	log.Print(builder.String())
	log.Println("^^^^")
	return s.builder.String()
}

func (s *state) renderScanning() {
	length := 0
	for _, base := range s.bases {
		if length < len(base) {
			length = len(base)
		}
	}
	s.setStyle(styleTitle)
	s.textln("Scanning")
	s.setStyle(styleFile)
	for idx, base := range s.bases {
		s.textf("%s: scanned: %d", padRight(base, length), s.filesScanned[idx])
		s.textln("")
	}
	s.clearRestOfScreen()
}

func (s *state) renderProgress(confirm bool) {
	s.setStyle(styleTitle)
	if confirm {
		s.textln("Proceed? y/n")
	} else {
		s.textln("Progress")
	}

	totalLines := 0
	for _, stats := range s.progressStats.stats {
		totalLines += len(stats.details) + 1
	}
	screenLine := 1
	statsLine := 0

outerLoop:
	for screenLine < s.screenHeight {
		for _, stats := range s.progressStats.stats {
			log.Printf("#1: line=%d, height=%d", screenLine, s.screenHeight)
			if statsLine >= totalLines || screenLine >= s.screenHeight {
				log.Println("#1: break")
				break outerLoop
			}
			if statsLine >= s.progressStats.lineOffset {
				s.setStyle(styleFileSelected)
				s.textf(" %s: files %d", stats.base, len(stats.details))
				s.textln("")
				log.Printf("#1: base %s", stats.base)
			}
			screenLine++
			statsLine++
			s.setStyle(styleFile)
			for _, detail := range stats.details {
				log.Printf("#2: line=%d, height=%d", screenLine, s.screenHeight)
				if statsLine >= totalLines || screenLine >= s.screenHeight {
					log.Println("#2: break")
					break outerLoop
				}
				if statsLine >= s.progressStats.lineOffset {
					s.textf(" %s", detail.path)
					s.textln("")
					log.Printf("#2: file %s", detail.path)
				}
				screenLine++
				statsLine++
			}
		}
	}
}

func (s *state) reset() {
	s.builder.Reset()
	s.x, s.y = 0, 0
}

func (s *state) renderTooSmall() string {
	if s.screenWidth == 0 {
		return ""
	}
	s.setStyle(styleScreenTooSmall)
	for range s.screenHeight / 2 {
		s.textln("")
	}
	x := (s.screenWidth - 12) / 2
	for range x {
		s.text(" ")
	}
	s.text("Too Small...")
	s.textln("")
	for s.y < s.screenHeight {
		s.textln("")
	}
	return s.builder.String()
}

func (s *state) setStyle(style lipgloss.Style) {
	s.style = style
}

func (s *state) text(text string) {
	runes := []rune(text)
	s.x += len(runes)
	s.builder.WriteString(s.style.Render(text))
}

func (s *state) textf(format string, v ...any) {
	text := fmt.Sprintf(format, v...)
	s.text(text)
}

func (s *state) textln(text string) {
	padded := padRight(text, s.screenWidth-s.x)
	s.text(padded)
	s.text("\n")
	s.x = 0
	s.y++
}

func (s *state) clearRestOfScreen() {
	s.setStyle(styleFile)
	for s.y < s.screenHeight-1 {
		s.textln("")
	}
	s.text(padRight("", s.screenWidth))
}

func padRight(text string, size int) string {
	runes := []rune(text)
	if len(runes) > size {
		return string(runes[:size])
	}
	for len(runes) < size {
		runes = append(runes, ' ')
	}
	return string(runes)
}

func padLeft(text string, size int) string {
	runes := []rune(text)
	if len(runes) > size {
		return string(runes[len(runes)-size:])
	}
	padded := []rune{}
	for len(padded)+len(runes) < size {
		padded = append(padded, ' ')
	}
	padded = append(padded, runes...)
	return string(padded)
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
