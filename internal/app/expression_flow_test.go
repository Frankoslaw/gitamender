package app

import (
	"errors"
	"testing"

	tea "charm.land/bubbletea/v2"
	"example.com/m/v2/internal/expression"
	"example.com/m/v2/internal/git"
)

func TestExpressionChoiceBeforeEditor(t *testing.T) {
	t.Setenv("TMPDIR", t.TempDir())
	c := git.Commit{Hash: "abc123", Message: "subject"}
	m := model{commits: []git.Commit{c}, original: []git.Commit{c}, mode: modeCells}
	next, command := m.Update(tea.KeyPressMsg{Code: 'e', Mod: tea.ModCtrl})
	m = next.(model)
	if command != nil || m.busy || m.mode != modeCells {
		t.Fatal("Ctrl+E should be left to the external editor")
	}
	next, command = m.Update(tea.KeyPressMsg{Code: 'x', Text: "x"})
	m = next.(model)
	if command != nil || m.mode != modeExpressionChoice || m.busy {
		t.Fatal("x should show the expression type choice before launching an editor")
	}
	next, command = m.Update(tea.KeyPressMsg{Code: tea.KeyEsc})
	m = next.(model)
	if command != nil || m.mode != modeCells {
		t.Fatal("Esc should return to field selection")
	}
	next, _ = m.Update(tea.KeyPressMsg{Code: 'x', Text: "x"})
	m = next.(model)
	next, command = m.Update(tea.KeyPressMsg{Code: 's', Text: "s"})
	m = next.(model)
	if command == nil || !m.busy || m.mode != modeCells {
		t.Fatal("s should launch the shell expression editor")
	}
}

func TestFailedExpressionKeepsDraftAndField(t *testing.T) {
	c := git.Commit{Hash: "abc123", Message: "subject"}
	m := model{commits: []git.Commit{c}, original: []git.Commit{c}, mode: modeCells}
	next, _ := m.Update(editorResult{expression: true, kind: expression.Shell, source: `echo '{bad}'`, err: errors.New("unknown field")})
	m = next.(model)
	if m.commits[0].Message != "subject" || m.expressionDrafts[draftKey{0, 0, expression.Shell}] != `echo '{bad}'` {
		t.Fatalf("failed expression changed field or lost draft: %+v", m)
	}
}
