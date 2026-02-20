package migrate

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	"codeberg.org/yum/teaparty/ui/credentials"
	"codeberg.org/yum/teaparty/ui/github"
	"github.com/charmbracelet/bubbles/progress"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

var (
	x         = lipgloss.NewStyle().Foreground(lipgloss.Color("#e78284")).SetString(" ")
	checkMark = lipgloss.NewStyle().Foreground(lipgloss.Color("42")).SetString(" ")
)

type migrationComplete string

type failedMigration string

type failedResponse struct {
	Message string `json:"message"`
	Url     string `json:"url"`
}

type migrateOptions struct {
	AuthToken string `json:"auth_token"`
	Mirror    bool   `json:"mirror"`
	CloneAddr string `json:"clone_addr"`
	RepoName  string `json:"repo_name"`
}

type Model struct {
	creds    *credentials.Credentials
	progress progress.Model
	repos    []github.Repository
	index    int
}

func (m *Model) SetRepos(repos []github.Repository) {
	m.repos = repos
}

func (m *Model) SetCreds(creds *credentials.Credentials) {
	m.creds = creds
}

func (m Model) Migrate() tea.Msg {
	currRepo := m.repos[m.index]

	options := migrateOptions{
		AuthToken: m.creds.GithubToken,
		Mirror:    true,
		RepoName:  currRepo.Name,
		CloneAddr: currRepo.CloneUrl,
	}
	data, marshalErr := json.Marshal(options)
	if marshalErr != nil {
		log.Fatal("Failed to marshal request")
	}

	req, err := http.NewRequest(
		"POST",
		fmt.Sprintf("%s/repos/migrate", m.creds.ForgejoUrl),
		bytes.NewBuffer(data),
	)
	if err != nil {
		return failedMigration(currRepo.Name + " - " + err.Error())
	}
	req.Header.Add("Authorization", "token "+m.creds.ForgejoToken)
	req.Header.Add("Accept", "application/json")
	req.Header.Add("Content-Type", "application/json")
	client := &http.Client{}
	res, resErr := client.Do(req)
	if resErr != nil {
		return failedMigration(currRepo.Name + " - " + resErr.Error())
	}
	defer res.Body.Close()

	if res.StatusCode != 201 {
		var fail failedResponse
		err := json.NewDecoder(res.Body).Decode(&fail)
		if err != nil {
			log.Fatal("failed to unmarshal response")
		}
		return failedMigration(currRepo.Name + " - " + fail.Message)
	}

	return migrationComplete(currRepo.Name)
}

func (m Model) Init() tea.Cmd {
	return m.Migrate
}

func (m Model) View() string {
	return m.progress.View()
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.progress.Width = msg.Width - 10
		return m, nil

	case failedMigration:
		m.index++
		cmd := tea.Printf("%s %s", x, msg)
		return m, cmd

	case migrationComplete:
		m.index++
		cmd := tea.Sequence(
			tea.Printf("%s %s", checkMark, msg),
			m.progress.SetPercent(float64(m.index)/float64(len(m.repos))),
		)
		if m.index < len(m.repos) {
			cmd = tea.Sequence(cmd, m.Migrate)
		}
		return m, cmd
	case progress.FrameMsg:
		newModel, cmd := m.progress.Update(msg)
		if pm, ok := newModel.(progress.Model); ok {
			m.progress = pm
		}

		return m, cmd
	}
	return m, nil
}

func InitModel() Model {
	return Model{
		progress: progress.New(progress.WithDefaultGradient(), progress.WithoutPercentage()),
	}
}
