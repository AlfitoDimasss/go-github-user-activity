package model

import "time"

type GitHubEvent string

const (
	PushEvent                     GitHubEvent = "PushEvent"
	CreateEvent                   GitHubEvent = "CreateEvent"
	DeleteEvent                   GitHubEvent = "DeleteEvent"
	ForkEvent                     GitHubEvent = "ForkEvent"
	IssuesEvent                   GitHubEvent = "IssuesEvent"
	IssueCommentEvent             GitHubEvent = "IssueCommentEvent"
	WatchEvent                    GitHubEvent = "WatchEvent"
	PullRequestEvent              GitHubEvent = "PullRequestEvent"
	PullRequestReviewCommentEvent GitHubEvent = "PullRequestReviewCommentEvent"
)

type GitHubActor struct {
	ID           int64  `json:"id"`
	DisplayLogin string `json:"display_login"`
}

type GitHubRepo struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type GitHubIssue struct {
	ID int64 `json:"id"`
}

type GitHubPullRequest struct {
	ID int64 `json:"id"`
}

type GitHubPayload struct {
	RepositoryID int64             `json:"repository_id"`
	Action       string            `json:"action"`
	Issue        GitHubIssue       `json:"issue"`
	PullRequest  GitHubPullRequest `json:"pull_request"`
}

type GitHubActivity struct {
	ID        string        `json:"id"`
	Type      GitHubEvent   `json:"type"`
	Actor     GitHubActor   `json:"actor"`
	Repo      GitHubRepo    `json:"repo"`
	Payload   GitHubPayload `json:"payload"`
	CreatedAt time.Time     `json:"created_at"`
}
