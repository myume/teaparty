package credentials

import (
	"fmt"
	"os"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
)

type cred string

const (
	GithubToken  cred = "Github Token"
	ForgejoToken cred = "Forgejo Token"
	ForgejoUrl   cred = "Forgejo Url"
)

type Credentials struct {
	GithubToken  string
	ForgejoToken string
	ForgejoUrl   string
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
		GithubToken:  os.Getenv("GITHUB_TOKEN"),
		ForgejoToken: os.Getenv("FORGEJO_TOKEN"),
		ForgejoUrl:   os.Getenv("FORGEJO_URL"),
	}

	model := Model{
		Cred:      creds,
		textInput: ti,
	}

	model.nextMissing()

	return model
}

func (m *Model) nextMissing() {
	if m.Cred.GithubToken == "" {
		m.textInput.EchoMode = textinput.EchoNone
		m.MissingCred = GithubToken
	} else if m.Cred.ForgejoToken == "" {
		m.textInput.EchoMode = textinput.EchoNone
		m.MissingCred = ForgejoToken
	} else if m.Cred.ForgejoUrl == "" {
		m.textInput.EchoMode = textinput.EchoNormal
		m.MissingCred = ForgejoUrl
	} else {
		m.MissingCred = ""
	}
}

// Sets the missing credential
func (m *Model) setMissing(val string) {
	switch m.MissingCred {
	case GithubToken:
		m.Cred.GithubToken = val
	case ForgejoToken:
		m.Cred.ForgejoToken = val
	case ForgejoUrl:
		m.Cred.ForgejoUrl = val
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
			m.nextMissing()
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
