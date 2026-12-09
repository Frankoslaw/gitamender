package expression

import (
	"testing"
	"time"

	"example.com/m/v2/internal/git"
)

func TestBuiltinExpressions(t *testing.T) {
	c := git.Commit{Hash: "abc123", Message: "old message", Author: "O'Brien", Email: "o@example.com", Date: "2026-12-08T12:00:00+01:00"}
	for _, test := range []struct{ source, want string }{
		{`{msg} + " test: " + {author}`, "old message test: O'Brien"},
		{`{hash} + ": " + {email}`, "abc123: o@example.com"},
		{`{date} + 1d - 2h`, "2026-12-09T10:00:00+01:00"},
	} {
		got, err := Evaluate(t.TempDir(), c, test.source, Builtin)
		if err != nil || got != test.want {
			t.Errorf("%q = %q, %v; want %q", test.source, got, err, test.want)
		}
	}
}

func TestBuiltinErrors(t *testing.T) {
	c := git.Commit{Date: "2026-12-08T12:00:00+01:00"}
	for _, source := range []string{`{unknown}`, `{date} + 1x`, `{date} - "text"`, `{date`, `"unterminated`} {
		if _, err := Evaluate(t.TempDir(), c, source, Builtin); err == nil {
			t.Errorf("%q should fail", source)
		}
	}
}

func TestNowDateShift(t *testing.T) {
	now := time.Date(2026, 12, 9, 15, 30, 0, 0, time.FixedZone("CET", 3600))
	for _, test := range []struct{ source, want string }{
		{`{now} - 3d`, "2026-12-06T15:30:00+01:00"},
		{`{now} + 2h`, "2026-12-09T17:30:00+01:00"},
	} {
		got, err := evaluateAt(t.TempDir(), git.Commit{}, test.source, Builtin, now)
		if err != nil || got != test.want {
			t.Errorf("%q = %q, %v; want %q", test.source, got, err, test.want)
		}
	}
	got, err := evaluateAt(t.TempDir(), git.Commit{}, `printf '%s' {now}`, Shell, now)
	if err != nil || got != "2026-12-09T15:30:00+01:00" {
		t.Fatalf("shell now = %q, %v", got, err)
	}
}

func TestShellPipelinesAndQuotedReferences(t *testing.T) {
	c := git.Commit{Message: "frano's update", Author: "O'Brien"}
	for _, test := range []struct{ source, want string }{
		{`echo '{msg}' | grep frano | tr '[a-z]' '[A-Z]'`, "FRANO'S UPDATE"},
		{`printf '%s' "{author}"`, "O'Brien"},
		{`printf '%s' {msg} | sed 's/frano/FRANO/'`, "FRANO's update"},
	} {
		got, err := Evaluate(t.TempDir(), c, test.source, Shell)
		if err != nil || got != test.want {
			t.Errorf("%q = %q, %v; want %q", test.source, got, err, test.want)
		}
	}
}

func TestShellErrors(t *testing.T) {
	for _, source := range []string{`printf '%s' {bad}`, `exit 7`} {
		if _, err := Evaluate(t.TempDir(), git.Commit{}, source, Shell); err == nil {
			t.Errorf("%q should fail", source)
		}
	}
}
