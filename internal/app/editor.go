package app

import (
	"fmt"
	"os"
	"os/exec"
	"strings"

	tea "charm.land/bubbletea/v2"
)

type editorResult struct {
	value string
	err   error
}

func (m model) openEditor() (tea.Model, tea.Cmd) {
	file, err := os.CreateTemp("", "gitamender-*.txt")
	if err != nil {
		m.err = fmt.Sprintf("create editor file: %v", err)
		return m, nil
	}
	path := file.Name()
	if _, err = file.WriteString(m.fieldValue()); err != nil {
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
	m.err = ""
	cmd := editorCommand(m.dir, path)
	field := m.field
	return m, tea.ExecProcess(cmd, func(err error) tea.Msg {
		return readEditedFile(path, field, err)
	})
}

func editorCommand(dir, path string) *exec.Cmd {
	editor := strings.TrimSpace(os.Getenv("GIT_EDITOR"))
	if editor == "" {
		configured := exec.Command("git", "-C", dir, "config", "--get", "core.editor")
		if output, err := configured.Output(); err == nil {
			editor = strings.TrimSpace(string(output))
		}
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
