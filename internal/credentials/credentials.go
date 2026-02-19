package credentials

import (
	"fmt"
	"os"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
)

type cred string

const (
	GithubToken cred = "Github Token"
)

type Credentials struct {
	GithubToken string
}

type Model struct {
	Cred        Credentials
	textInput   textinput.Model
	MissingCred cred
}

func LoadCreds() Model {
	ti := textinput.New()
	ti.Width = 32
	ti.EchoMode = textinput.EchoNone
	ti.Prompt = ""
	ti.Focus()

	creds := Credentials{
		GithubToken: os.Getenv("GITHUB_TOKEN"),
	}

	model := Model{
		Cred:      creds,
		textInput: ti,
	}

	model.MissingCred = model.nextMissing()

	return model
}

func (m Model) nextMissing() cred {
	if m.Cred.GithubToken == "" {
		return GithubToken
	}

	return ""
}

// Sets the missing credential
func (m *Model) setMissing(val string) {
	switch m.MissingCred {
	case GithubToken:
		m.Cred.GithubToken = val
	}
}

func (m Model) Init() tea.Cmd {
	return textinput.Blink
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "enter":
			m.setMissing(m.textInput.Value())
			m.MissingCred = m.nextMissing()
		default:
			m.textInput, cmd = m.textInput.Update(msg)
		}
	}
	return m, cmd
}

func (m Model) View() string {
	return fmt.Sprintf(
		"Enter %s: %s",
		m.MissingCred,
		m.textInput.View(),
	) + "\n"
}
