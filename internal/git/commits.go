package git

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"unicode"
)

var ErrNoRepository = errors.New("no repository found")

type Commit struct {
	Hash    string
	Message string
	Date    string
	Author  string
	Email   string
}

// Commits returns commits reachable from every ref in the repository containing dir.
func Commits(dir string) ([]Commit, error) {
	check := exec.Command("git", "-C", dir, "rev-parse", "--git-dir")
	check.Env = append(os.Environ(), "LC_ALL=C")
	if _, err := check.Output(); err != nil {
		if errors.Is(err, exec.ErrNotFound) {
			return nil, err
		}
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) && strings.Contains(string(exitErr.Stderr), "not a git repository") {
			return nil, ErrNoRepository
		}
		return nil, fmt.Errorf("check repository: %w", err)
	}

	cmd := exec.Command("git", "-C", dir, "log", "--all", "-z", "--format=%H%x00%B%x00%aI%x00%an%x00%ae")
	output, err := cmd.Output()
	if err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			return nil, fmt.Errorf("read git history: %s: %w", strings.TrimSpace(string(exitErr.Stderr)), err)
		}
		return nil, fmt.Errorf("read git history: %w", err)
	}
	if len(output) == 0 {
		return nil, nil
	}

	fields := bytes.Split(bytes.TrimSuffix(output, []byte{0}), []byte{0})
	if len(fields)%5 != 0 {
		return nil, fmt.Errorf("read git history: unexpected commit format")
	}
	commits := make([]Commit, 0, len(fields)/5)
	for i := 0; i < len(fields); i += 5 {
		commits = append(commits, Commit{
			Hash:    string(fields[i]),
			Message: strings.TrimRight(printable(string(fields[i+1])), "\n"),
			Date:    string(fields[i+2]),
			Author:  printable(string(fields[i+3])),
			Email:   printable(string(fields[i+4])),
		})
	}
	return commits, nil
}

func printable(s string) string {
	return strings.Map(func(r rune) rune {
		if r != '\n' && unicode.IsControl(r) {
			return ' '
		}
		return r
	}, s)
}
