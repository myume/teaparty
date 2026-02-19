package github

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	"codeberg.org/yum/teaparty/internal/credentials"
	"github.com/charmbracelet/bubbles/list"
	"github.com/charmbracelet/bubbles/spinner"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

const GithubAPI = "https://api.github.com"

type repoMsg []Repository

type Repository struct {
	Id        uint   `json:"id"`
	Name      string `json:"name"`
	Desc      string `json:"description"`
	CloneUrl  string `json:"clone_url"`
	MirrorUrl string `json:"mirror_url"`
	Fork      bool   `json:"fork"`
}

func (r Repository) FilterValue() string { return r.Name }
func (r Repository) Title() string       { return r.Name }
func (r Repository) Description() string { return r.CloneUrl }

type Model struct {
	Creds        *credentials.Credentials
	loading      bool
	repos        []Repository
	spinner      spinner.Model
	list         list.Model
	includeForks bool
}

func (m *Model) SetCreds(creds *credentials.Credentials) {
	m.Creds = creds
}

func (m Model) Init() tea.Cmd {
	fetch := func() tea.Msg {
		var repos []Repository
		page := 1
		per_page := 100

		client := &http.Client{}
		for {
			req, err := http.NewRequest(
				"GET",
				fmt.Sprintf("%s/user/repos?page=%d&per_page=%d&sort=created&affiliation=owner", GithubAPI, page, per_page),
				nil,
			)
			if err != nil {
				log.Fatal(err)
			}
			req.Header.Add("Accept", "application/vnd.github+json")
			req.Header.Add("Authorization", "Bearer "+m.Creds.GithubToken)
			req.Header.Add("X-GitHub-Api-Version", "2022-11-28")

			res, sendErr := client.Do(req)
			if sendErr != nil {
				log.Fatal(sendErr)
			}
			defer res.Body.Close()

			var pageRepos []Repository
			err = json.NewDecoder(res.Body).Decode(&pageRepos)
			if err != nil {
				log.Fatal(err)
			}

			if len(pageRepos) == 0 {
				break
			}

			repos = append(repos, pageRepos...)
			page++

		}

		return repoMsg(repos)
	}

	return tea.Batch(fetch, m.spinner.Tick)
}

func (m Model) View() string {
	if m.loading {
		return fmt.Sprintf("Fetching repos %s", m.spinner.View())
	}
	return "\n" + m.list.View()
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd = m.spinner.Tick
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		h, v := lipgloss.NewStyle().Margin(1, 1).GetFrameSize()
		m.list.SetSize(msg.Width-h, msg.Height-v)

	case repoMsg:
		m.repos = msg
		listItems := make([]list.Item, 0, len(msg))
		for _, repo := range msg {
			if !m.includeForks && repo.Fork {
				continue
			}
			listItems = append(listItems, repo)
		}

		cmd = m.list.SetItems(listItems)
		m.list.Title = fmt.Sprintf("Found %d repos", len(listItems))
		m.loading = false

	case spinner.TickMsg:
		m.spinner, cmd = m.spinner.Update(msg)
	}
	var listCmd tea.Cmd
	m.list, listCmd = m.list.Update(msg)
	return m, tea.Batch(cmd, listCmd)
}

func InitModel() Model {
	s := spinner.New()
	s.Spinner = spinner.Points

	l := list.New([]list.Item{}, list.NewDefaultDelegate(), 0, 0)
	return Model{
		loading: true,
		spinner: s,
		list:    l,
	}
}
