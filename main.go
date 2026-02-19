package main

import (
	"fmt"
	"os"

	"codeberg.org/yum/teaparty/internal/credentials"
	tea "github.com/charmbracelet/bubbletea"
)

type Phase string

const (
	CredentialsPhase Phase = "CREDENTIALS"
	FetchGithubRepos Phase = "GITHUB_REPOS"
)

type model struct {
	creds credentials.Model
	phase Phase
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
		}
	}

	return m, cmd
}

func (m model) View() string {
	switch m.phase {
	case CredentialsPhase:
		return m.creds.View()
	}
	return ""
}

func initModel() model {
	creds := credentials.LoadCreds()
	return model{
		creds: creds,
		phase: CredentialsPhase,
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
