package ui

import (
	"fmt"
	"log"
	"strings"
	"time"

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
	// logScreen(s.builder.String())
	return s.builder.String()
}

func logScreen(text string) {
	log.Println("vvvv")
	skip := false
	builder := &strings.Builder{}
	for _, char := range text {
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
}

func (s *state) renderScanning() {
	length := s.maxBaseLen()
	s.setStyle(styleTitle)
	s.textln("Scanning")
	s.setStyle(styleFile)
	for idx, base := range s.bases {
		s.text("%s scanned %4d", padRight(base, length), s.filesScanned[idx])
		s.textln("")
	}
	s.clearRestOfScreen()
}

func (s *state) maxBaseLen() int {
	length := 0
	for _, base := range s.bases {
		if length < len(base) {
			length = len(base)
		}
	}
	return length
}

func (s *state) renderProgress(confirm bool) {
	stats := &s.progressStats
	totalFiles := stats.RemainingPurges + stats.RemainingCopies
	totalLines := totalFiles + len(stats.Stats)

	stats.LineOffset = min(stats.LineOffset, totalLines-s.screenHeight+1)
	stats.LineOffset = max(stats.LineOffset, 0)

	s.setStyle(styleTitle)
	if totalFiles == 0 {
		s.textln(" Esc to exit.")
	} else if confirm {
		s.textln(" Proceed? y/n")
	} else if stats.RemainingPurges > 0 {
		s.textln(" Purging: files remain: %d", stats.RemainingPurges)
	} else if stats.RemainingCopies > 0 {
		s.text(" Copying: files remain: %d ", stats.RemainingCopies)
		copyStats := stats.Stats[len(stats.Stats)-1]
		progress := s.progressBar(copyStats.Copied, copyStats.Details[0].Size, 10)
		s.setStyle(styleProgressBar)
		s.text("%s", progress)
		s.setStyle(styleTitle)
		s.text(" ")
		s.setStyle(styleProgressBar)
		totalProgress := s.progressBar(stats.TotalCopied, stats.TotalCopySize, s.screenWidth-s.x-13)
		s.text("%s", totalProgress)
		s.setStyle(styleTitle)
		if stats.TotalCopied > 0 {
			now := time.Now()
			copyingDuration := float64(int64(now.Sub(stats.CopyingStartedTime)))
			totalDuration := copyingDuration * float64(stats.TotalCopySize) / float64(stats.TotalCopied)
			remainingDuration := time.Duration(totalDuration - copyingDuration)
			s.textln("%12s", remainingDuration.Round(time.Second))
		} else {
			s.textln("")
		}
	}

	statsLine := 0

	length := s.maxBaseLen()
outerLoop:
	for idx, arcStats := range stats.Stats {
		if statsLine >= stats.LineOffset {
			s.setStyle(styleFileSelected)
			if idx == len(stats.Stats)-1 {
				s.textln(" %s copies %4d", padRight(arcStats.Base, length), len(arcStats.Details))
			} else {
				s.textln(" %s purges %4d", padRight(arcStats.Base, length), len(arcStats.Details))
			}
			if statsLine >= totalLines || s.y >= s.screenHeight {
				break outerLoop
			}
		}
		statsLine++
		s.setStyle(styleFile)
		for _, detail := range arcStats.Details {
			if statsLine >= stats.LineOffset {
				if detail.Size == 0 {
					s.textln(" %s", detail.Path)
				} else {
					s.text(" %s", padRight(detail.Path, s.screenWidth-s.x-22))
					s.textln(" %s", formatSize(detail.Size))
				}
				if statsLine >= totalLines || s.y >= s.screenHeight {
					break outerLoop
				}
			}
			statsLine++
		}
	}
	s.clearRestOfScreen()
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

func (s *state) text(format string, v ...any) {
	text := fmt.Sprintf(format, v...)
	runes := []rune(text)
	s.x += len(runes)
	s.builder.WriteString(s.style.Render(text))
}

func (s *state) textln(format string, v ...any) {
	text := fmt.Sprintf(format, v...)
	padded := padRight(text, s.screenWidth-s.x)
	s.text("%s", padded)
	if s.y < s.screenHeight-1 {
		s.text("\n")
	}
	s.x = 0
	s.y++
}

func (s *state) clearRestOfScreen() {
	s.setStyle(styleFile)
	for s.y < s.screenHeight-1 {
		s.textln("")
	}
	s.text("%s", padRight("", s.screenWidth))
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

func (s *state) progressBar(done, size int64, width int) string {
	runes := make([]rune, width)
	value := 0
	if size > 0 {
		value = (int(done)*width*8 + int(size)/2) / int(size)
	}
	// log.Printf("done %d; size %d; width %d; value %d", done, size, width, value)
	// if value > 8*width {
	// 	log.Printf("done %d; size %d; width %d; value %d", done, size, width, value)
	// }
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
	return string(runes)
}

func formatSize(size int64) string {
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
