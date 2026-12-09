package app

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"example.com/m/v2/internal/git"
)

func TestSignoffStagesCommitAndRequestsAmend(t *testing.T) {
	t.Setenv("GIT_COMMITTER_NAME", "New Signer")
	t.Setenv("GIT_COMMITTER_EMAIL", "new@example.com")
	c := git.Commit{Hash: "old", Message: "subject"}
	m := model{dir: t.TempDir(), commits: []git.Commit{c}, original: []git.Commit{c}, width: 80, height: 8}
	next, _ := m.Update(tea.KeyPressMsg{Code: 's', Text: "s"})
	m = next.(model)
	want := "subject\n\nSigned-off-by: New Signer <new@example.com>"
	if m.mode != modeRows || m.commits[0].Message != want || len(m.pendingEdits()) != 1 {
		t.Fatalf("sign-off not staged: %+v", m)
	}
	next, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyEsc})
	m = next.(model)
	if m.mode != modeConfirm {
		t.Fatal("sign-off should require normal amend confirmation on exit")
	}
	_, command := m.Update(tea.KeyPressMsg{Code: 'y', Text: "y"})
	if command == nil {
		t.Fatal("expected amend command")
	}
}

func TestExistingSignoffNeedsConfirmation(t *testing.T) {
	t.Setenv("GIT_COMMITTER_NAME", "New")
	t.Setenv("GIT_COMMITTER_EMAIL", "new@example.com")
	c := git.Commit{Hash: "old", Message: "subject\n\nSigned-off-by: Old <old@example.com>"}
	m := model{dir: t.TempDir(), commits: []git.Commit{c}, original: []git.Commit{c}}
	next, _ := m.Update(tea.KeyPressMsg{Code: 's', Text: "s"})
	m = next.(model)
	if m.mode != modeSignoffConfirm || m.commits[0] != c || !strings.Contains(m.tableFooter(), "replaced") {
		t.Fatalf("expected replacement warning: %+v", m)
	}
	next, _ = m.Update(tea.KeyPressMsg{Code: 'n', Text: "n"})
	m = next.(model)
	if m.mode != modeRows || len(m.pendingEdits()) != 0 {
		t.Fatal("cancel must preserve existing sign-off")
	}
	next, _ = m.Update(tea.KeyPressMsg{Code: 's', Text: "s"})
	m = next.(model)
	next, _ = m.Update(tea.KeyPressMsg{Code: 'y', Text: "y"})
	m = next.(model)
	if got := m.commits[0].Message; got != "subject\n\nSigned-off-by: New <new@example.com>" || m.mode != modeRows || len(m.pendingEdits()) != 1 {
		t.Fatalf("replacement = %q, mode = %d", got, m.mode)
	}
}
