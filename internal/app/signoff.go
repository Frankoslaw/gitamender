package app

import (
	tea "charm.land/bubbletea/v2"
	"example.com/m/v2/internal/git"
)

func (m model) requestSignoff() (tea.Model, tea.Cmd) {
	if git.HasSignoff(m.commits[m.selected].Message) {
		m.mode = modeSignoffConfirm
		m.err = ""
		return m, nil
	}
	return m.signoff(false)
}

func (m model) signoff(replace bool) (tea.Model, tea.Cmd) {
	identity, err := git.CommitterIdentity(m.dir)
	if err != nil {
		m.err = err.Error()
		return m, nil
	}
	m.commits[m.selected].Message = git.AddSignoff(m.commits[m.selected].Message, identity, replace)
	m.mode = modeRows
	m.err = ""
	m.ensureVisible()
	return m, nil
}

func (m model) removeSignoff() (tea.Model, tea.Cmd) {
	m.commits[m.selected].Message = git.RemoveSignoff(m.commits[m.selected].Message)
	m.mode = modeRows
	m.err = ""
	m.ensureVisible()
	return m, nil
}
