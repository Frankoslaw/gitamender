package main

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"example.com/m/v2/internal/git"
)

func TestCommitListScrollsAndStopsAtEnds(t *testing.T) {
	commits := make([]git.Commit, 10)
	for i := range commits {
		commits[i] = git.Commit{Hash: "1234567890", Message: "message", Date: "2026-12-08", Author: "author"}
	}
	m := model{commits: commits, width: 80, height: 5} // Three visible rows.
	for range 5 {
		next, _ := m.Update(tea.KeyPressMsg{Code: tea.KeyDown})
		m = next.(model)
	}
	if m.selected != 5 || m.offset != 3 {
		t.Fatalf("after moving down: selected=%d offset=%d, want 5 and 3", m.selected, m.offset)
	}
	if got := strings.Count(m.View().Content, "message"); got != 3 {
		t.Fatalf("visible commit rows = %d, want 3", got)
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
	}
	lines := commitLines(c, 80)
	joined := strings.Join(lines, "\n")
	for _, want := range []string{"Short subject", c.Author, c.Date, "12345678"} {
		if !strings.Contains(joined, want) {
			t.Errorf("commit row missing %q: %q", want, joined)
		}
	}
	if !strings.Contains(lines[0], "Short subject  ") {
		t.Errorf("expected the short message before the author: %q", lines[0])
	}
	if got := strings.Join(lines[1:], ""); got != "A longer second line that wraps into more than one screen line" {
		t.Errorf("wrapped message = %q", got)
	}
}

func TestCommitLinesKeepAuthorInNarrowTerminal(t *testing.T) {
	c := git.Commit{Hash: "1234567890", Message: "message", Date: "2026-12-08", Author: "A Very Long Author Name"}
	lines := commitLines(c, 12)
	if got := strings.ReplaceAll(strings.Join(lines, ""), "\n", ""); !strings.Contains(got, c.Author) {
		t.Errorf("author was cropped: %q", lines)
	}
}
