package app

import (
	tea "charm.land/bubbletea/v2"
	"example.com/m/v2/internal/git"
)

// Run starts the commit picker in dir and returns the number of rewritten commits.
func Run(dir string) (int, error) {
	commits, err := git.Commits(dir)
	if err != nil {
		return 0, err
	}
	original := append([]git.Commit(nil), commits...)
	final, err := tea.NewProgram(model{dir: dir, commits: commits, original: original, width: 80, height: 24}).Run()
	if err != nil {
		return 0, err
	}
	return final.(model).applied, nil
}
