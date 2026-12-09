package app

import (
	tea "charm.land/bubbletea/v2"
	"example.com/m/v2/internal/expression"
	"example.com/m/v2/internal/git"
)

const (
	messageField = iota
	nameField
	emailField
	dateField
	hashField
	fieldCount
)

var fieldNames = [...]string{"message", "author name", "author email", "date/time", "hash (read only)"}

type viewMode uint8

const (
	modeRows viewMode = iota
	modeCells
	modeExpressionChoice
	modeConfirm
	modeSignoffConfirm
)

type amendResult struct {
	count int
	err   error
}

type draftKey struct {
	row, field int
	kind       expression.Kind
}

type model struct {
	dir              string
	commits          []git.Commit
	original         []git.Commit
	selected         int
	offset           int
	field            int
	mode             viewMode
	busy             bool
	expressionDrafts map[draftKey]string
	applied          int
	err              string
	width            int
	height           int
}

func (m model) Init() tea.Cmd { return nil }

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case editorResult:
		m.busy = false
		if msg.err != nil {
			if msg.expression {
				if m.expressionDrafts == nil {
					m.expressionDrafts = make(map[draftKey]string)
				}
				m.expressionDrafts[draftKey{m.selected, m.field, msg.kind}] = msg.source
			}
			m.err = msg.err.Error()
			return m, nil
		}
		if msg.expression {
			delete(m.expressionDrafts, draftKey{m.selected, m.field, msg.kind})
		}
		m.setFieldValue(msg.value)
		m.err = ""
		m.ensureVisible()
		return m, nil
	case amendResult:
		m.busy = false
		if msg.err != nil {
			m.err = msg.err.Error()
			return m, nil
		}
		m.applied = msg.count
		return m, tea.Quit
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		m.ensureVisible()
		return m, nil
	case tea.KeyPressMsg:
		if m.busy {
			return m, nil
		}
		return m.handleKey(msg)
	}
	return m, nil
}

func (m model) handleKey(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	key := msg.String()
	switch m.mode {
	case modeRows:
		switch key {
		case "up":
			m.selected = max(0, m.selected-1)
		case "down":
			m.selected = min(max(0, len(m.commits)-1), m.selected+1)
		case "e":
			if len(m.commits) > 0 {
				m.field = messageField
				m.mode = modeCells
			}
		case "s":
			if len(m.commits) > 0 {
				return m.requestSignoff()
			}
		case "esc", "ctrl+c":
			return m.requestExit()
		}
	case modeCells:
		switch key {
		case "left":
			m.field = (m.field + fieldCount - 1) % fieldCount
		case "right", "tab":
			m.field = (m.field + 1) % fieldCount
		case "e":
			if m.field != hashField {
				return m.openEditor(expression.Builtin, false)
			}
		case "x":
			if m.field != hashField {
				m.mode = modeExpressionChoice
			}
		case "esc":
			m.mode = modeRows
		case "ctrl+c":
			return m.requestExit()
		}
	case modeExpressionChoice:
		switch key {
		case "e":
			return m.openEditor(expression.Builtin, true)
		case "s":
			return m.openEditor(expression.Shell, true)
		case "esc":
			m.mode = modeCells
		case "ctrl+c":
			return m.requestExit()
		}
	case modeConfirm:
		switch key {
		case "y":
			return m.apply()
		case "n":
			return m, tea.Quit
		case "esc":
			m.mode = modeRows
			m.err = ""
		}
	case modeSignoffConfirm:
		switch key {
		case "y":
			return m.signoff(true)
		case "r":
			return m.removeSignoff()
		case "n", "esc":
			m.mode = modeRows
			m.err = ""
		}
	}
	m.ensureVisible()
	return m, nil
}

func (m model) requestExit() (tea.Model, tea.Cmd) {
	if len(m.pendingEdits()) == 0 {
		return m, tea.Quit
	}
	m.mode = modeConfirm
	m.err = ""
	return m, nil
}

func (m model) apply() (tea.Model, tea.Cmd) {
	m.busy = true
	m.err = ""
	edits := m.pendingEdits()
	return m, func() tea.Msg {
		count, err := git.Amend(m.dir, edits)
		return amendResult{count: count, err: err}
	}
}

func (m model) pendingEdits() map[string]git.Edit {
	edits := make(map[string]git.Edit)
	for i, c := range m.commits {
		old := m.original[i]
		if c.Message != old.Message || c.Author != old.Author || c.Email != old.Email || c.Date != old.Date {
			edits[old.Hash] = git.Edit{Before: old, After: c}
		}
	}
	return edits
}

func (m model) fieldValue() string {
	c := m.commits[m.selected]
	switch m.field {
	case messageField:
		return c.Message
	case nameField:
		return c.Author
	case emailField:
		return c.Email
	case dateField:
		return c.Date
	default:
		return c.Hash
	}
}

func (m *model) setFieldValue(value string) {
	c := &m.commits[m.selected]
	switch m.field {
	case messageField:
		c.Message = value
	case nameField:
		c.Author = value
	case emailField:
		c.Email = value
	case dateField:
		c.Date = value
	}
}

func (m *model) ensureVisible() {
	if len(m.commits) == 0 {
		return
	}
	rows := m.listRows()
	if m.selected < m.offset {
		m.offset = m.selected
	}
	for m.offset < m.selected && m.visibleHeight(m.offset, m.selected) > rows {
		m.offset++
	}
}

func (m model) listRows() int {
	reserved := 3
	if m.err != "" {
		reserved++
	}
	return max(1, m.height-reserved)
}

func (m model) visibleHeight(start, end int) int {
	height := 0
	l := m.tableLayout()
	for i := start; i <= end; i++ {
		height += len(commitLinesWithField(m.commits[i], l, -1))
	}
	return height
}
