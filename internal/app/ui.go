package app

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"example.com/m/v2/internal/git"
	"github.com/charmbracelet/x/ansi"
)

const (
	reverseVideo = "\x1b[7m"
	normalVideo  = "\x1b[27m"
)

type layout struct {
	width        int
	wide         bool
	messageWidth int
	authorWidth  int
	dateWidth    int
}

func (m model) tableLayout() layout {
	l := layout{width: max(1, m.width), dateWidth: len("DATE / TIME")}
	for _, c := range m.commits {
		l.authorWidth = max(l.authorWidth, ansi.StringWidth(identity(c)))
		l.dateWidth = max(l.dateWidth, ansi.StringWidth(c.Date))
	}
	l.authorWidth = max(l.authorWidth, len("AUTHOR <EMAIL>"))
	l.messageWidth = l.width - 2 - l.authorWidth - l.dateWidth - 8 - 6
	l.wide = l.messageWidth >= 16
	return l
}

func identity(c git.Commit) string { return c.Author + " <" + c.Email + ">" }

func shortHash(hash string) string {
	if len(hash) > 8 {
		return hash[:8]
	}
	return hash
}

func pad(s string, width int) string {
	return s + strings.Repeat(" ", max(0, width-ansi.StringWidth(s)))
}

func bar(s string, width int, reversed bool) string {
	s = ansi.Truncate(s, width, "…")
	if reversed {
		return reverseVideo + pad(s, width) + normalVideo
	}
	return pad(s, width)
}

func mark(s string, active bool) string {
	if !active {
		return s
	}
	return reverseVideo + s + normalVideo
}

func commitLinesWithField(c git.Commit, l layout, field int) []string {
	message := mark(c.Message, field == messageField)
	author := mark(c.Author, field == nameField) + " <" + mark(c.Email, field == emailField) + ">"
	date := mark(c.Date, field == dateField)
	hash := mark(shortHash(c.Hash), field == hashField)
	if l.wide {
		wrapped := strings.Split(ansi.Hardwrap(message, l.messageWidth, false), "\n")
		lines := make([]string, 0, len(wrapped))
		for i, part := range wrapped {
			if i == 0 {
				lines = append(lines, "  "+pad(part, l.messageWidth)+"  "+pad(author, l.authorWidth)+"  "+pad(date, l.dateWidth)+"  "+hash)
			} else {
				lines = append(lines, "  "+part)
			}
		}
		return lines
	}
	contentWidth := max(1, l.width-2)
	lines := prefixedWrap(message, contentWidth)
	metadata := author + "  " + date + "  " + hash
	if ansi.StringWidth(metadata) <= contentWidth {
		return append(lines, "  "+metadata)
	}
	lines = append(lines, prefixedWrap(author, contentWidth)...)
	lines = append(lines, prefixedWrap(date+"  "+hash, contentWidth)...)
	return lines
}

func prefixedWrap(s string, width int) []string {
	parts := strings.Split(ansi.Hardwrap(s, width, false), "\n")
	for i := range parts {
		parts[i] = "  " + parts[i]
	}
	return parts
}

func (m model) header(l layout) string {
	if !l.wide {
		return bar("  MESSAGE / AUTHOR / DATE / HASH", l.width, false)
	}
	s := "  " + pad("MESSAGE", l.messageWidth) + "  " + pad("AUTHOR <EMAIL>", l.authorWidth) + "  " + pad("DATE / TIME", l.dateWidth) + "  HASH"
	return bar(s, l.width, false)
}

func (m model) View() tea.View {
	l := m.tableLayout()
	rows := m.listRows()
	var b strings.Builder
	pending := len(m.pendingEdits())
	position := "0/0"
	if len(m.commits) > 0 {
		position = fmt.Sprintf("%d/%d", m.selected+1, len(m.commits))
	}
	title := fmt.Sprintf(" gitamender | %s | %s | %d pending", m.modeLabel(), position, pending)
	if m.mode == modeCells || m.mode == modeExpressionChoice {
		title += " | " + fieldNames[m.field]
	}
	b.WriteString(bar(title, l.width, true) + "\n")
	b.WriteString(m.header(l) + "\n")
	used := 0
	if len(m.commits) == 0 {
		b.WriteString(bar("  No commits found", l.width, false) + "\n")
		used++
	}
	for i := m.offset; i < len(m.commits) && used < rows; i++ {
		field := -1
		if i == m.selected && (m.mode == modeCells || m.mode == modeExpressionChoice) {
			field = m.field
		}
		for lineIndex, line := range commitLinesWithField(m.commits[i], l, field) {
			if used == rows {
				break
			}
			if lineIndex == 0 {
				marker := "  "
				if i == m.selected {
					marker = "> "
				} else if m.commits[i] != m.original[i] {
					marker = "* "
				}
				line = marker + strings.TrimPrefix(line, "  ")
			}
			reversed := i == m.selected && m.mode != modeCells && m.mode != modeExpressionChoice
			b.WriteString(bar(line, l.width, reversed) + "\n")
			used++
		}
	}
	for used < rows {
		b.WriteString(bar("", l.width, false) + "\n")
		used++
	}
	if m.err != "" {
		b.WriteString(bar(" ERROR  "+m.err, l.width, true) + "\n")
	}
	b.WriteString(bar(m.tableFooter(), l.width, true))
	v := tea.NewView(b.String())
	v.AltScreen = true
	return v
}

func (m model) modeLabel() string {
	switch m.mode {
	case modeRows:
		return "rows"
	case modeCells:
		return "fields"
	case modeExpressionChoice:
		return "expression type?"
	case modeConfirm:
		return "save?"
	case modeSignoffConfirm:
		return "replace sign-off?"
	default:
		return "rows"
	}
}

func (m model) tableFooter() string {
	switch m.mode {
	case modeRows:
		if len(m.commits) > 0 && git.HasSignoff(m.commits[m.selected].Message) {
			return " ↑↓ row   e fields   s sign-off options   Esc exit"
		}
		return " ↑↓ row   e fields   s sign off   Esc exit"
	case modeCells:
		if m.busy {
			return " Editing in external editor…"
		}
		return " ←→ field   e edit   x expression   Esc row"
	case modeExpressionChoice:
		return " Expression: e=built-in  s=shell pipeline  Esc=back"
	case modeConfirm:
		if m.busy {
			return " Applying amendments…"
		}
		return " Save changes before exit? y=amend  n=discard  Esc=back"
	case modeSignoffConfirm:
		return " Signed-off-by present. y=replace  r=remove  n/Esc=cancel"
	}
	return ""
}
