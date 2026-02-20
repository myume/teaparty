package main

import (
	"fmt"
	"os"

	"codeberg.org/yum/teaparty/ui"
	"codeberg.org/yum/teaparty/ui/credentials"
	"codeberg.org/yum/teaparty/ui/github"
	tea "github.com/charmbracelet/bubbletea"
)

type model struct {
	creds  credentials.Model
	github github.Model
	phase  ui.Phase
}

func (m model) Init() tea.Cmd {
	return m.creds.Init()
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			return m, tea.Quit
		}
	case ui.Phase:
		m.phase = msg
	}

	var cmd tea.Cmd
	switch m.phase {
	case ui.CredentialsPhase:
		newCreds, newCmd := m.creds.Update(msg)
		cmd = newCmd
		m.creds = newCreds.(credentials.Model)
		if m.creds.MissingCred == "" {
			m.phase = ui.GithubRepos
			m.github.SetCreds(&m.creds.Cred)
			cmd = m.github.Init()
		}
	case ui.GithubRepos:
		newGh, newCmd := m.github.Update(msg)
		m.github = newGh.(github.Model)
		cmd = newCmd
	case ui.ConfirmRepos:
		switch msg := msg.(type) {
		case tea.KeyMsg:
			switch msg.String() {
			case "y", "enter":
				m.phase = ui.Migrate
			case "n":
				m.phase = ui.GithubRepos
			}
		}
	}

	return m, cmd
}

func (m model) View() string {
	switch m.phase {
	case ui.CredentialsPhase:
		return m.creds.View()
	case ui.GithubRepos:
		return m.github.View()
	case ui.ConfirmRepos:
		return "Are you sure you want to migrate " +
			fmt.Sprint(m.github.CountSelected()) + " repos? (y/n)"
	}
	return ""
}

func initModel() model {
	creds := credentials.LoadCreds()
	gh := github.InitModel()
	return model{
		creds:  creds,
		github: gh,
		phase:  ui.CredentialsPhase,
	}
}

func main() {
	m := initModel()
	p := tea.NewProgram(m)
	if _, err := p.Run(); err != nil {
		fmt.Printf("Failed to migrate repos: %v", err)
		os.Exit(1)
	}
}
