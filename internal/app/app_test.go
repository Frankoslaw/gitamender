package app

import (
	"regexp"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"example.com/m/v2/internal/git"
	"github.com/charmbracelet/x/ansi"
)

func TestViewUsesOnlyReverseVideo(t *testing.T) {
	c := git.Commit{Hash: "1234567890", Message: "subject", Date: "2026-12-08T12:00:00+01:00", Author: "Alice", Email: "alice@example.com"}
	m := model{commits: []git.Commit{c}, original: []git.Commit{c}, width: 80, height: 12, mode: modeCells}
	sequences := regexp.MustCompile("\x1b\\[([0-9;]*)m").FindAllStringSubmatch(m.View().Content, -1)
	if len(sequences) == 0 {
		t.Fatal("expected selected field to use reverse video")
	}
	for _, sequence := range sequences {
		if sequence[1] != "7" && sequence[1] != "27" {
			t.Errorf("unexpected color/style sequence %q", sequence[0])
		}
	}
}

func TestCommitListScrollsAndStopsAtEnds(t *testing.T) {
	commits := make([]git.Commit, 10)
	for i := range commits {
		commits[i] = git.Commit{Hash: "1234567890", Message: "commit subject", Date: "2026-12-08T12:00:00+01:00", Author: "author", Email: "a@b.c"}
	}
	m := model{commits: commits, original: append([]git.Commit(nil), commits...), width: 80, height: 6} // Three visible rows.
	for range 5 {
		next, _ := m.Update(tea.KeyPressMsg{Code: tea.KeyDown})
		m = next.(model)
	}
	if m.selected != 5 || m.offset != 3 {
		t.Fatalf("after moving down: selected=%d offset=%d, want 5 and 3", m.selected, m.offset)
	}
	for range 10 {
		next, _ := m.Update(tea.KeyPressMsg{Code: tea.KeyDown})
		m = next.(model)
	}
	if m.selected != 9 || m.offset != 7 {
		t.Fatalf("at bottom: selected=%d offset=%d, want 9 and 7", m.selected, m.offset)
	}
	for range 10 {
		next, _ := m.Update(tea.KeyPressMsg{Code: tea.KeyUp})
		m = next.(model)
	}
	if m.selected != 0 || m.offset != 0 {
		t.Fatalf("at top: selected=%d offset=%d, want 0 and 0", m.selected, m.offset)
	}
}

func TestCommitLinesKeepAuthorAndMultilineMessage(t *testing.T) {
	c := git.Commit{
		Hash:    "1234567890abcdef",
		Message: "Short subject\nA longer second line that wraps into more than one screen line",
		Date:    "2026-12-08",
		Author:  "A Long Author Name That Must Stay Complete",
		Email:   "a@b.c",
	}
	lines := commitLinesWithField(c, model{commits: []git.Commit{c}, width: 80}.tableLayout(), -1)
	joined := strings.Join(lines, "\n")
	for _, want := range []string{"Short subject", "A longer second line", c.Author, c.Date, "12345678"} {
		if !strings.Contains(joined, want) {
			t.Errorf("commit row missing %q: %q", want, joined)
		}
	}
	if !strings.Contains(lines[0], "Short subject") {
		t.Errorf("expected the short message before the author: %q", lines[0])
	}
}

func TestCommitLinesKeepAuthorInNarrowTerminal(t *testing.T) {
	c := git.Commit{Hash: "1234567890", Message: "message", Date: "2026-12-08", Author: "A Very Long Author Name", Email: "author@example.com"}
	lines := commitLinesWithField(c, model{commits: []git.Commit{c}, width: 12}.tableLayout(), -1)
	var joined strings.Builder
	for _, line := range lines {
		joined.WriteString(strings.TrimPrefix(line, "  "))
	}
	if got := joined.String(); !strings.Contains(got, c.Author) {
		t.Errorf("author was cropped: %q", lines)
	}
}

func TestWideLayoutAlignsColumnsWithoutCropping(t *testing.T) {
	c := git.Commit{Hash: "1234567890", Message: "short message", Date: "2026-12-08T12:00:00+01:00", Author: "Alice Example", Email: "alice@example.com"}
	l := model{commits: []git.Commit{c}, width: 120}.tableLayout()
	if !l.wide {
		t.Fatal("expected wide table layout")
	}
	lines := commitLinesWithField(c, l, -1)
	if len(lines) != 1 || ansi.StringWidth(lines[0]) > 120 {
		t.Fatalf("wide row does not fit: %q", lines)
	}
	for _, part := range []string{c.Message, c.Author, c.Email, c.Date, "12345678"} {
		if !strings.Contains(lines[0], part) {
			t.Errorf("wide row missing %q", part)
		}
	}
}

func TestExternalEditorStepsBackAndConfirmsOnExit(t *testing.T) {
	t.Setenv("TMPDIR", t.TempDir())
	c := git.Commit{Hash: "1234567890", Message: "subject", Date: "2026-12-08T12:00:00+01:00", Author: "Alice", Email: "alice@example.com"}
	m := model{commits: []git.Commit{c}, original: []git.Commit{c}, width: 80, height: 8}
	press := func(key tea.KeyPressMsg) tea.Cmd {
		t.Helper()
		next, command := m.Update(key)
		m = next.(model)
		return command
	}
	press(tea.KeyPressMsg{Code: 'x', Text: "x"})
	press(tea.KeyPressMsg{Code: tea.KeySpace})
	if m.mode != modeRows || len(m.pendingEdits()) != 0 {
		t.Fatal("Space should not enter field selection from a row")
	}
	press(tea.KeyPressMsg{Code: 'e', Text: "e"})
	if m.mode != modeCells {
		t.Fatalf("mode = %d, want cell selection", m.mode)
	}
	press(tea.KeyPressMsg{Code: tea.KeyRight}) // Author name.
	if command := press(tea.KeyPressMsg{Code: tea.KeySpace}); command != nil || m.busy {
		t.Fatal("Space should not launch an external editor")
	}
	if command := press(tea.KeyPressMsg{Code: 'e', Text: "e"}); command == nil || !m.busy {
		t.Fatal("e should launch an external editor")
	}
	press(tea.KeyPressMsg{Code: tea.KeyEsc})
	if m.mode != modeCells || m.commits[0].Author != "Alice" {
		t.Fatal("keys should be ignored while the editor is running")
	}
	next, _ := m.Update(editorResult{value: "Alice e"})
	m = next.(model)
	if m.mode != modeCells || m.busy || m.commits[0].Author != "Alice e" {
		t.Fatal("edited value should be loaded after editor exit")
	}
	press(tea.KeyPressMsg{Code: tea.KeyEsc})
	if m.mode != modeRows {
		t.Fatal("Esc should return to row selection")
	}
	press(tea.KeyPressMsg{Code: tea.KeyEsc})
	if m.mode != modeConfirm || len(m.pendingEdits()) != 1 {
		t.Fatal("Esc should prompt to amend")
	}
	press(tea.KeyPressMsg{Code: tea.KeyLeft})
	press(tea.KeyPressMsg{Code: tea.KeyEnter})
	if m.mode != modeConfirm {
		t.Fatal("confirmation must wait for y or n")
	}
	if command := press(tea.KeyPressMsg{Code: 'n', Text: "n"}); command == nil {
		t.Fatal("n should discard edits and exit")
	}
}

func TestAmendResultExits(t *testing.T) {
	old := git.Commit{Hash: "old", Message: "before"}
	changed := old
	changed.Message = "after"
	m := model{commits: []git.Commit{changed}, original: []git.Commit{old}, mode: modeConfirm}
	next, command := m.Update(amendResult{count: 1})
	m = next.(model)
	if command == nil || m.applied != 1 {
		t.Fatalf("amend should exit after applying: %+v", m)
	}
}

func TestEscWithoutChangesExitsImmediately(t *testing.T) {
	c := git.Commit{Hash: "1234567890", Message: "subject"}
	m := model{commits: []git.Commit{c}, original: []git.Commit{c}}
	next, command := m.Update(tea.KeyPressMsg{Code: tea.KeyEsc})
	if command == nil || next.(model).mode == modeConfirm {
		t.Fatal("Esc with no pending edits should exit without a prompt")
	}
}
