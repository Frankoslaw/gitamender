package git

import "testing"

func TestSignoffOnlyReplacesTrailers(t *testing.T) {
	message := "subject\n\nSigned-off-by: mentioned in the body\n\nReviewed-by: Reviewer <reviewer@example.com>\nSigned-off-by: Old <old@example.com>"
	if got := AddSignoff(message, "New <new@example.com>", true); got != "subject\n\nSigned-off-by: mentioned in the body\n\nReviewed-by: Reviewer <reviewer@example.com>\nSigned-off-by: New <new@example.com>" {
		t.Fatalf("replacement = %q", got)
	}
	if HasSignoff("subject\n\nSigned-off-by: mentioned in the body\n\nmore body") {
		t.Fatal("body mention should not count as a sign-off trailer")
	}
}

func TestRemoveSignoffOnlyFromTrailer(t *testing.T) {
	message := "subject\n\nSigned-off-by: mentioned in the body\n\nReviewed-by: Reviewer <reviewer@example.com>\nSigned-off-by: Old <old@example.com>\nSigned-off-by: Other <other@example.com>"
	want := "subject\n\nSigned-off-by: mentioned in the body\n\nReviewed-by: Reviewer <reviewer@example.com>"
	if got := RemoveSignoff(message); got != want {
		t.Fatalf("removal = %q, want %q", got, want)
	}
	if got := RemoveSignoff("subject\n\nSigned-off-by: Old <old@example.com>"); got != "subject" {
		t.Fatalf("sole trailer removal = %q", got)
	}
	if got := RemoveSignoff("subject\n\nSigned-off-by: body mention\n\nmore body"); got != "subject\n\nSigned-off-by: body mention\n\nmore body" {
		t.Fatalf("body changed = %q", got)
	}
}

func TestSignoffAmendsCommit(t *testing.T) {
	dir := t.TempDir()
	runGit(t, dir, "init", "-q", "-b", "main")
	runGit(t, dir, "-c", "user.name=Original", "-c", "user.email=old@example.com", "commit", "-q", "--allow-empty", "-m", "subject")
	commits, err := Commits(dir)
	if err != nil || len(commits) != 1 {
		t.Fatalf("commits = %+v, %v", commits, err)
	}
	changed := commits[0]
	changed.Message = AddSignoff(changed.Message, "Signer <signer@example.com>", false)
	if _, err := Amend(dir, map[string]Edit{changed.Hash: {Before: commits[0], After: changed}}); err != nil {
		t.Fatal(err)
	}
	after, err := Commits(dir)
	if err != nil || len(after) != 1 || after[0].Message != changed.Message {
		t.Fatalf("amended commits = %+v, %v", after, err)
	}
}
