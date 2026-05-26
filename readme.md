# GitHub User Activity CLI

A simple CLI application written in Go to fetch and display a GitHub user's recent public activity using the GitHub Events API.

Project URL:
https://roadmap.sh/projects/github-user-activity

## Features

- View recent public GitHub activities
- Support multiple GitHub event types:
  - PushEvent
  - CreateEvent
  - DeleteEvent
  - ForkEvent
  - IssuesEvent
  - IssueCommentEvent
  - WatchEvent
  - PullRequestEvent
  - PullRequestReviewCommentEvent
- Interactive command-line interface
- Error handling for invalid users and API failures

## Requirements

- Go 1.26+

## Installation

Clone the repository:

```bash
git clone https://github.com/AlfitoDimasss/go-github-user-activity.git
cd go-github-user-activity
```

Run the application:

```bash
go run main.go
```

Or build it:

```bash
go build -o github-activity main.go
```

Run the binary:

```bash
./github-activity
```

## Usage

Start the application:

```bash
go run cmd/main.go
```

Example:

```text
=== Go GitHub User Activity ===
Type 'help' to see command
Type 'exit' to close
=================================

github-activity torvalds

- At 2025-05-25 09:14 Pushed changes to torvalds/linux.
- At 2025-05-24 13:50 Created torvalds/subsurface.
- At 2025-05-23 18:22 Starred owner/repository.
```

Available commands:

```text
help
exit
<github-username>
```

## Project Structure

```text
.
│   main.go
├── internal
│   ├── handler
│   │   └── activity_handler.go
│   ├── helper
│   │   └── activity_helper.go
│   └── model
│       └── activity.go
├── go.mod
└── README.md
```

## API Reference

This project uses the GitHub Events API:

```text
GET https://api.github.com/users/{username}/events
```

GitHub REST API Documentation:

https://docs.github.com/en/rest/activity/events

## Example Output

```text
- At 2025-05-25 09:14 Pushed changes to owner/repository.
- At 2025-05-25 10:01 Opened issue #123 on owner/repository.
- At 2025-05-25 11:33 Starred owner/repository.
```
