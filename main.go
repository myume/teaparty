package main

import (
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"
)

type credientals struct {
	githubToken string
}

type model struct {
	creds *credientals
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			return m, tea.Quit
		}
	}
	return m, nil
}

func (m model) View() string {
	return "Hello World"
}

func loadCreds() credientals {
	return credientals{}
}

func main() {
	creds := loadCreds()
	fmt.Printf("%s", creds.githubToken)
	m := model{
		creds: &creds,
	}
	p := tea.NewProgram(m)
	if _, err := p.Run(); err != nil {
		fmt.Printf("Failed to migrate repos: %v", err)
		os.Exit(1)
	}
}
