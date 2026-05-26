package handler

import (
	"encoding/json"
	"fmt"
	"go-github-user-activity/internal/helper"
	"go-github-user-activity/internal/model"
)

func PrintUserActivity(username string) error {
	response, err := helper.GetUserActivity(username)
	if err != nil {
		return err
	}

	var activities []model.GitHubActivity
	err = json.Unmarshal(response, &activities)
	if err != nil {
		return err
	}

	if len(activities) == 0 {
		fmt.Println("No recent activity found.")
		return nil
	}

	for _, activity := range activities {
		printActivity(activity)
	}

	return nil
}

func printActivity(activity model.GitHubActivity) {
	switch activity.Type {
	case model.PushEvent:
		fmt.Printf("- At %s Pushed changes to %s.\n", activity.CreatedAt.Format("2006-01-02 15:04"), activity.Repo.Name)
	case model.CreateEvent:
		fmt.Printf("- At %s Created %s.\n", activity.CreatedAt.Format("2006-01-02 15:04"), activity.Repo.Name)
	case model.DeleteEvent:
		fmt.Printf("- At %s Deleted %s.\n", activity.CreatedAt.Format("2006-01-02 15:04"), activity.Repo.Name)
	case model.ForkEvent:
		fmt.Printf("- At %s Forked %s.\n", activity.CreatedAt.Format("2006-01-02 15:04"), activity.Repo.Name)
	case model.IssuesEvent:
		fmt.Printf("- At %s %s issue #%d on %s.\n", activity.CreatedAt.Format("2006-01-02 15:04"), activity.Payload.Action, activity.Payload.Issue.ID, activity.Repo.Name)
	case model.IssueCommentEvent:
		fmt.Printf("- At %s Commented on issue #%d on %s.\n", activity.CreatedAt.Format("2006-01-02 15:04"), activity.Payload.Issue.ID, activity.Repo.Name)
	case model.WatchEvent:
		fmt.Printf("- At %s Starred %s.\n", activity.CreatedAt.Format("2006-01-02 15:04"), activity.Repo.Name)
	case model.PullRequestEvent:
		fmt.Printf("- At %s %s pull request #%d on %s.\n", activity.CreatedAt.Format("2006-01-02 15:04"), activity.Payload.Action, activity.Payload.PullRequest.ID, activity.Repo.Name)
	case model.PullRequestReviewCommentEvent:
		fmt.Printf("- At %s Commented on pull request #%d on %s.\n", activity.CreatedAt.Format("2006-01-02 15:04"), activity.Payload.PullRequest.ID, activity.Repo.Name)
	default:
		fmt.Printf("- At %s %s.\n", activity.CreatedAt.Format("2006-01-02 15:04"), activity.Type)
	}
}
