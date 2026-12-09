package git

import (
	"bytes"
	"errors"
	"os/exec"
	"strings"
	"testing"
)

func TestCommitsOutsideRepository(t *testing.T) {
	_, err := Commits(t.TempDir())
	if !errors.Is(err, ErrNoRepository) {
		t.Fatalf("got %v, want ErrNoRepository", err)
	}
}

func TestAmendRewritesDescendantsAndTag(t *testing.T) {
	dir := t.TempDir()
	runGit(t, dir, "init", "-q", "-b", "main")
	runGit(t, dir, "-c", "user.name=Original", "-c", "user.email=old@example.com", "commit", "-q", "--allow-empty", "-m", "first")
	runGit(t, dir, "tag", "-a", "v1", "-m", "release")
	runGit(t, dir, "-c", "user.name=Original", "-c", "user.email=old@example.com", "commit", "-q", "--allow-empty", "-m", "second")

	before, err := Commits(dir)
	if err != nil || len(before) != 2 {
		t.Fatalf("before: commits=%v err=%v", before, err)
	}
	first := before[1]
	first.Message = "updated subject\nbody line"
	first.Author = "New Author"
	first.Email = "new@example.com"
	first.Date = "2025-01-02T03:04:05+01:00"
	count, err := Amend(dir, map[string]Edit{first.Hash: {Before: before[1], After: first}})
	if err != nil || count != 2 {
		t.Fatalf("Amend: count=%d err=%v", count, err)
	}
	after, err := Commits(dir)
	if err != nil || len(after) != 2 {
		t.Fatalf("after: commits=%v err=%v", after, err)
	}
	if after[0].Hash == before[0].Hash || after[1].Hash == before[1].Hash {
		t.Fatal("edited commit or descendant was not rewritten")
	}
	if after[1].Message != first.Message || after[1].Author != first.Author || after[1].Email != first.Email || after[1].Date != first.Date {
		t.Fatalf("edited fields not preserved: %+v", after[1])
	}
	if got := runGit(t, dir, "rev-parse", "v1^{}"); got != after[1].Hash {
		t.Fatalf("tag points to %s, want %s", got, after[1].Hash)
	}
	if got := runGit(t, dir, "rev-parse", "HEAD^"); got != after[1].Hash {
		t.Fatalf("descendant points to %s, want %s", got, after[1].Hash)
	}
}

func TestAmendPreservesUneditedMessageBytes(t *testing.T) {
	dir := t.TempDir()
	runGit(t, dir, "init", "-q", "-b", "main")
	runGit(t, dir, "-c", "user.name=Original", "-c", "user.email=old@example.com", "commit", "-q", "--allow-empty", "-m", "subject\twith tab")
	commits, err := Commits(dir)
	if err != nil || len(commits) != 1 {
		t.Fatalf("Commits: %v, %v", commits, err)
	}
	oldRaw, err := gitOutput(dir, nil, "cat-file", "commit", commits[0].Hash)
	if err != nil {
		t.Fatal(err)
	}
	changed := commits[0]
	changed.Author = "New Author"
	if _, err := Amend(dir, map[string]Edit{changed.Hash: {Before: commits[0], After: changed}}); err != nil {
		t.Fatal(err)
	}
	newRaw, err := gitOutput(dir, nil, "cat-file", "commit", runGit(t, dir, "rev-parse", "HEAD"))
	if err != nil {
		t.Fatal(err)
	}
	oldBody := bytes.SplitN(oldRaw, []byte("\n\n"), 2)[1]
	newBody := bytes.SplitN(newRaw, []byte("\n\n"), 2)[1]
	if !bytes.Equal(oldBody, newBody) {
		t.Fatalf("message changed from %q to %q", oldBody, newBody)
	}
}

func runGit(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %s: %s: %v", args[0], out, err)
	}
	return strings.TrimSpace(string(out))
}
