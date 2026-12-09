package git

import (
	"bytes"
	"errors"
	"fmt"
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
}

// Commits returns commits reachable from every ref in the repository containing dir.
func Commits(dir string) ([]Commit, error) {
	check := exec.Command("git", "-C", dir, "rev-parse", "--git-dir")
	if err := check.Run(); err != nil {
		if errors.Is(err, exec.ErrNotFound) {
			return nil, err
		}
		return nil, ErrNoRepository
	}

	cmd := exec.Command("git", "-C", dir, "log", "--all", "-z", "--format=%H%x00%B%x00%as%x00%an")
	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("read git history: %w", err)
	}
	if len(output) == 0 {
		return nil, nil
	}

	fields := bytes.Split(bytes.TrimSuffix(output, []byte{0}), []byte{0})
	if len(fields)%4 != 0 {
		return nil, fmt.Errorf("read git history: unexpected commit format")
	}
	commits := make([]Commit, 0, len(fields)/4)
	for i := 0; i < len(fields); i += 4 {
		commits = append(commits, Commit{
			Hash:    string(fields[i]),
			Message: strings.TrimRight(printable(string(fields[i+1])), "\n"),
			Date:    string(fields[i+2]),
			Author:  printable(string(fields[i+3])),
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
