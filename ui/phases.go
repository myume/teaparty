package ui

type Phase string

const (
	CredentialsPhase Phase = "CREDENTIALS"
	GithubRepos      Phase = "GITHUB_REPOS"
	ConfirmRepos     Phase = "CONFIRM_REPOS"
	Migrate          Phase = "MIGRATE"
)
