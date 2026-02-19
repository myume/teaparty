package main

import (
	"fmt"
	"os"

	"codeberg.org/yum/teaparty/internal/credentials"
	"codeberg.org/yum/teaparty/internal/github"
	tea "github.com/charmbracelet/bubbletea"
)

type Phase string

const (
	CredentialsPhase Phase = "CREDENTIALS"
	FetchGithubRepos Phase = "GITHUB_REPOS"
)

type model struct {
	creds  credentials.Model
	github github.Model
	phase  Phase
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
	}

	var cmd tea.Cmd
	switch m.phase {
	case CredentialsPhase:
		newCreds, newCmd := m.creds.Update(msg)
		cmd = newCmd
		m.creds = newCreds.(credentials.Model)
		if m.creds.MissingCred == "" {
			m.phase = FetchGithubRepos
			m.github.SetCreds(&m.creds.Cred)
			cmd = m.github.Init()
		}
	case FetchGithubRepos:
		newGh, newCmd := m.github.Update(msg)
		m.github = newGh.(github.Model)
		cmd = newCmd
	}

	return m, cmd
}

func (m model) View() string {
	switch m.phase {
	case CredentialsPhase:
		return m.creds.View()
	case FetchGithubRepos:
		return m.github.View()
	}
	return ""
}

func initModel() model {
	creds := credentials.LoadCreds()
	gh := github.InitModel()
	return model{
		creds:  creds,
		github: gh,
		phase:  CredentialsPhase,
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
