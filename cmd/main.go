package main

import (
	"errors"
	"fmt"
	"log"
	"os"
	"strings"

	tea "charm.land/bubbletea/v2"
	"example.com/m/v2/internal/git"
	"github.com/charmbracelet/x/ansi"
)

type model struct {
	commits  []git.Commit
	selected int
	offset   int
	width    int
	height   int
}

func (m model) Init() tea.Cmd { return nil }

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
	case tea.KeyPressMsg:
		switch msg.String() {
		case "q", "ctrl+c":
			return m, tea.Quit
		case "up":
			if m.selected > 0 {
				m.selected--
			}
		case "down":
			if m.selected < len(m.commits)-1 {
				m.selected++
			}
		}
	}

	rows := max(1, m.height-2)
	if m.selected < m.offset {
		m.offset = m.selected
	}
	for m.offset < m.selected && m.visibleHeight(m.offset, m.selected) > rows {
		m.offset++
	}
	return m, nil
}

func (m model) visibleHeight(start, end int) int {
	height := 0
	for i := start; i <= end; i++ {
		height += len(commitLines(m.commits[i], max(1, m.width)))
	}
	return height
}

func commitLines(c git.Commit, width int) []string {
	hash := c.Hash
	if len(hash) > 8 {
		hash = hash[:8]
	}
	metadata := c.Author + "  " + c.Date + "  " + hash
	messageWidth := width - ansi.StringWidth(metadata) - 2
	if messageWidth < 1 {
		lines := strings.Split(ansi.Hardwrap(c.Message, width, false), "\n")
		return append(lines, strings.Split(ansi.Hardwrap(metadata, width, false), "\n")...)
	}

	lines := strings.Split(ansi.Hardwrap(c.Message, messageWidth, false), "\n")
	first := lines[0]
	lines[0] = first + strings.Repeat(" ", max(0, messageWidth-ansi.StringWidth(first))) + "  " + metadata
	return lines
}

func (m model) View() tea.View {
	width := max(1, m.width)
	rows := max(1, m.height-2)
	var b strings.Builder
	b.WriteString("Commits  (↑/↓ move, q quit)\n")
	if len(m.commits) == 0 {
		b.WriteString("No commits found\n")
	} else {
		used := 0
		for i := m.offset; i < len(m.commits) && used < rows; i++ {
			for _, line := range commitLines(m.commits[i], width) {
				if used == rows {
					break
				}
				if i == m.selected {
					line = "\x1b[7m" + line + strings.Repeat(" ", max(0, width-ansi.StringWidth(line))) + "\x1b[0m"
				}
				b.WriteString(line)
				b.WriteByte('\n')
				used++
			}
		}
		fmt.Fprintf(&b, "%d/%d", m.selected+1, len(m.commits))
	}
	v := tea.NewView(b.String())
	v.AltScreen = true
	return v
}

func main() {
	dir, err := os.Getwd()
	if err != nil {
		log.Fatal(err)
	}
	commits, err := git.Commits(dir)
	if errors.Is(err, git.ErrNoRepository) {
		fmt.Println("No repository found")
		return
	}
	if err != nil {
		log.Fatal(err)
	}
	if _, err := tea.NewProgram(model{commits: commits, width: 80, height: 24}).Run(); err != nil {
		log.Fatal(err)
	}
}
