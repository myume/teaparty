package migrate

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"slices"

	"codeberg.org/yum/teaparty/ui/credentials"
	"codeberg.org/yum/teaparty/ui/github"
	"github.com/charmbracelet/bubbles/progress"
	"github.com/charmbracelet/bubbles/spinner"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

var (
	failedMark = lipgloss.NewStyle().Foreground(lipgloss.Color("#e78284")).SetString(" ")
	checkMark  = lipgloss.NewStyle().Foreground(lipgloss.Color("42")).SetString(" ")
)

type migrationComplete string

type failedMigration struct {
	name   string
	reason string
}

type failedResponse struct {
	Message string `json:"message"`
	Url     string `json:"url"`
}

type migrateOptions struct {
	AuthToken string `json:"auth_token"`
	Mirror    bool   `json:"mirror"`
	CloneAddr string `json:"clone_addr"`
	RepoName  string `json:"repo_name"`
	Private   bool   `json:"private"`
}

type Model struct {
	creds    *credentials.Credentials
	progress progress.Model
	repos    []github.Repository
	index    int
	success  int
	loading  spinner.Model
}

func (m *Model) SetRepos(repos []github.Repository) {
	m.repos = repos
	slices.Reverse(m.repos)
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
		Private:   currRepo.Private,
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
		return failedMigration{name: currRepo.Name, reason: err.Error()}
	}
	req.Header.Add("Authorization", "token "+m.creds.ForgejoToken)
	req.Header.Add("Accept", "application/json")
	req.Header.Add("Content-Type", "application/json")
	client := &http.Client{}
	res, resErr := client.Do(req)
	if resErr != nil {
		return failedMigration{name: currRepo.Name, reason: resErr.Error()}
	}
	defer res.Body.Close()

	if res.StatusCode != 201 {
		var fail failedResponse
		err := json.NewDecoder(res.Body).Decode(&fail)
		if err != nil {
			log.Fatal("failed to unmarshal response")
		}
		return failedMigration{name: currRepo.Name, reason: fail.Message}
	}

	return migrationComplete(currRepo.Name)
}

func (m Model) Init() tea.Cmd {
	return tea.Batch(m.Migrate, m.loading.Tick)
}

func (m Model) View() string {
	if m.index >= len(m.repos) {
		return "Done!"
	}

	currRepo := m.repos[m.index]
	return fmt.Sprintf("%s Migrating %s %s %d/%d",
		m.loading.View(),
		currRepo.Name,
		m.progress.View(),
		m.index,
		len(m.repos),
	)
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.progress.Width = msg.Width - 10
		return m, nil

	case migrationComplete, failedMigration:
		m.index++
		cmd :=
			m.progress.SetPercent(float64(m.index) / float64(len(m.repos)))

		if value, ok := msg.(failedMigration); ok {
			cmd = tea.Sequence(tea.Printf("%s %s - %s", failedMark, value.name, value.reason), cmd)
		} else {
			cmd = tea.Sequence(tea.Printf("%s %s", checkMark, msg), cmd)
			m.success++
		}

		if m.index < len(m.repos) {
			cmd = tea.Sequence(cmd, m.Migrate)
		} else {
			var s string
			if m.success == len(m.repos) {
				s = fmt.Sprintf("%s %d Completed", checkMark, m.success)
			} else {
				s = fmt.Sprintf("%s %d Completed    %s %d Failed",
					checkMark,
					m.success,
					failedMark,
					len(m.repos)-m.success,
				)
			}
			s = "\nMigrations Finished:\n" + s
			cmd = tea.Sequence(cmd, tea.Println(s), tea.Quit)
		}
		return m, cmd
	case progress.FrameMsg:
		newModel, cmd := m.progress.Update(msg)
		if pm, ok := newModel.(progress.Model); ok {
			m.progress = pm
		}

		return m, cmd
	case spinner.TickMsg:
		var cmd tea.Cmd
		m.loading, cmd = m.loading.Update(msg)
		return m, cmd
	}
	return m, nil
}

func InitModel() Model {
	s := spinner.New()
	s.Style = lipgloss.NewStyle().Foreground(lipgloss.Color("#c6a0f6"))

	return Model{
		progress: progress.New(
			progress.WithoutPercentage(),
			progress.WithWidth(40),
			progress.WithGradient("#8aadf4", "#c6a0f6"),
		),
		loading: s,
	}
}
