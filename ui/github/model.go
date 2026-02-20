package github

import (
	"encoding/json"
	"fmt"
	"net/http"

	"codeberg.org/yum/teaparty/ui"
	"codeberg.org/yum/teaparty/ui/credentials"
	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/list"
	"github.com/charmbracelet/bubbles/spinner"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

const GithubAPI = "https://api.github.com"

type listKeyMap struct {
	selectAll  key.Binding
	selectNone key.Binding
	toggle     key.Binding
	migrate    key.Binding
}

func newListKeyMap() listKeyMap {
	return listKeyMap{
		selectAll: key.NewBinding(
			key.WithKeys("ctrl+a"),
			key.WithHelp("ctrl+a", "all"),
		),
		selectNone: key.NewBinding(
			key.WithKeys("ctrl+r"),
			key.WithHelp("ctrl+r", "none"),
		),
		toggle: key.NewBinding(
			key.WithKeys(" "),
			key.WithHelp("space", "toggle"),
		),
		migrate: key.NewBinding(
			key.WithKeys("enter"),
			key.WithHelp("enter", "migrate"),
		),
	}
}

type repoMsg []Repository

type Repository struct {
	Id        uint   `json:"id"`
	Name      string `json:"name"`
	Desc      string `json:"description"`
	CloneUrl  string `json:"clone_url"`
	MirrorUrl string `json:"mirror_url"`
	Fork      bool   `json:"fork"`
	Private   bool   `json:"private"`
	selected  bool
}

func (r Repository) FilterValue() string { return r.Name }
func (r Repository) Title() string {
	prefix := "○"
	if r.selected {
		prefix = "●"
	}
	return fmt.Sprintf("%s %s", prefix, r.Name)
}
func (r Repository) Description() string { return r.Desc }

type Model struct {
	creds        *credentials.Credentials
	loading      bool
	spinner      spinner.Model
	list         list.Model
	includeForks bool
	keys         listKeyMap
}

func (m Model) Repos() []Repository {
	var repos []Repository
	for _, item := range m.list.Items() {
		if r, ok := item.(Repository); ok && r.selected {
			repos = append(repos, r)
		}
	}
	return repos
}

func (m Model) CountSelected() int {
	count := 0
	for _, item := range m.list.Items() {
		if r, ok := item.(Repository); ok && r.selected {
			count++
		}
	}
	return count
}

func (m *Model) SetCreds(creds *credentials.Credentials) {
	m.creds = creds
}

func (m Model) Init() tea.Cmd {
	fetch := func() tea.Msg {
		var repos []Repository
		page := 1
		client := &http.Client{}
		for {
			req, _ := http.NewRequest(
				"GET",
				fmt.Sprintf(
					"%s/user/repos?page=%d&per_page=100&sort=created&affiliation=owner",
					GithubAPI,
					page,
				),
				nil,
			)
			req.Header.Add("Authorization", "Bearer "+m.creds.GithubToken)
			res, err := client.Do(req)
			if err != nil {
				return tea.Sequence(tea.Printf("%s", err.Error()), tea.Quit)
			}
			defer res.Body.Close()

			var pageRepos []Repository
			json.NewDecoder(res.Body).Decode(&pageRepos)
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

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd

	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch {
		case key.Matches(msg, m.keys.selectAll), key.Matches(msg, m.keys.selectNone):
			isSelect := key.Matches(msg, m.keys.selectAll)
			for i, item := range m.list.Items() {
				r := item.(Repository)
				r.selected = isSelect
				m.list.SetItem(i, r)
			}

		case key.Matches(msg, m.keys.toggle):
			if i, ok := m.list.SelectedItem().(Repository); ok {
				i.selected = !i.selected
				cmds = append(cmds, m.list.SetItem(m.list.Index(), i))
			}

		case key.Matches(msg, m.keys.migrate):
			if m.list.FilterState() == list.Filtering || m.CountSelected() == 0 {
				break
			}
			return m, func() tea.Msg { return ui.Phase(ui.ConfirmRepos) }
		}

	case tea.WindowSizeMsg:
		h, v := lipgloss.NewStyle().Margin(1, 1).GetFrameSize()
		m.list.SetSize(msg.Width-h, msg.Height-v)

	case repoMsg:
		items := make([]list.Item, 0, len(msg))
		for _, r := range msg {
			if !m.includeForks && r.Fork {
				continue
			}
			items = append(items, r)
		}
		cmds = append(cmds, m.list.SetItems(items))
		m.list.Title = fmt.Sprintf("Found %d repos", len(items))
		m.loading = false

	case spinner.TickMsg:
		var sCmd tea.Cmd
		m.spinner, sCmd = m.spinner.Update(msg)
		cmds = append(cmds, sCmd)
	}

	var lCmd tea.Cmd
	m.list, lCmd = m.list.Update(msg)
	cmds = append(cmds, lCmd)

	return m, tea.Batch(cmds...)
}

func (m Model) View() string {
	if m.loading {
		return fmt.Sprintf("%s Fetching repos...", m.spinner.View())
	}
	return "\n" + m.list.View()
}

func InitModel() Model {
	s := spinner.New()
	s.Spinner = spinner.Points
	s.Style = lipgloss.NewStyle().Foreground(lipgloss.Color("#c6a0f6"))

	keys := newListKeyMap()
	l := list.New([]list.Item{}, list.NewDefaultDelegate(), 0, 0)
	l.AdditionalFullHelpKeys = func() []key.Binding {
		return []key.Binding{keys.selectAll, keys.selectNone, keys.toggle, keys.migrate}
	}
	l.AdditionalShortHelpKeys = func() []key.Binding {
		return []key.Binding{keys.selectAll, keys.toggle, keys.migrate}
	}

	return Model{
		loading: true,
		spinner: s,
		list:    l,
		keys:    keys,
	}
}
