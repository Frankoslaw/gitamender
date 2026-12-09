package app

import (
	"fmt"
	"os"
	"os/exec"
	"strings"

	tea "charm.land/bubbletea/v2"
	"example.com/m/v2/internal/expression"
	"example.com/m/v2/internal/git"
)

type editorResult struct {
	value      string
	source     string
	expression bool
	kind       expression.Kind
	err        error
}

func (m model) openEditor(kind expression.Kind, isExpression bool) (tea.Model, tea.Cmd) {
	file, err := os.CreateTemp("", "gitamender-*.txt")
	if err != nil {
		m.err = fmt.Sprintf("create editor file: %v", err)
		return m, nil
	}
	path := file.Name()
	initial := m.fieldValue()
	if isExpression {
		initial = "{" + [...]string{"msg", "author", "email", "date"}[m.field] + "}"
		if kind == expression.Shell {
			initial = "printf '%s' '{" + [...]string{"msg", "author", "email", "date"}[m.field] + "}'"
		}
		if draft, ok := m.expressionDrafts[draftKey{m.selected, m.field, kind}]; ok {
			initial = draft
		}
	}
	if _, err = file.WriteString(initial); err != nil {
		file.Close()
		os.Remove(path)
		m.err = fmt.Sprintf("write editor file: %v", err)
		return m, nil
	}
	if err = file.Close(); err != nil {
		os.Remove(path)
		m.err = fmt.Sprintf("close editor file: %v", err)
		return m, nil
	}
	m.busy = true
	m.mode = modeCells
	m.err = ""
	cmd := editorCommand(m.dir, path)
	field := m.field
	commit := m.commits[m.selected]
	dir := m.dir
	return m, tea.ExecProcess(cmd, func(err error) tea.Msg {
		result := readEditedFile(path, field, err)
		if result.err == nil && isExpression {
			result.source = result.value
			result.expression = true
			result.kind = kind
			result.value, result.err = expression.Evaluate(dir, commit, result.value, kind)
		}
		return result
	})
}

func editorCommand(dir, path string) *exec.Cmd {
	editor := strings.TrimSpace(os.Getenv("GIT_EDITOR"))
	if editor == "" {
		editor = git.CoreEditor(dir)
	}
	if editor == "" {
		editor = strings.TrimSpace(os.Getenv("VISUAL"))
	}
	if editor == "" {
		editor = strings.TrimSpace(os.Getenv("EDITOR"))
	}
	if editor == "" {
		editor = "nano"
	}
	cmd := exec.Command("sh", "-c", editor+` "$1"`, "gitamender-editor", path)
	cmd.Dir = dir
	return cmd
}

func readEditedFile(path string, field int, editorErr error) editorResult {
	defer os.Remove(path)
	if editorErr != nil {
		return editorResult{err: fmt.Errorf("editor: %w", editorErr)}
	}
	content, err := os.ReadFile(path)
	if err != nil {
		return editorResult{err: fmt.Errorf("read editor file: %w", err)}
	}
	value := string(content)
	if field == messageField {
		value = strings.TrimRight(value, "\n")
	} else {
		value = strings.TrimSuffix(strings.TrimSuffix(value, "\n"), "\r")
	}
	return editorResult{value: value}
}
