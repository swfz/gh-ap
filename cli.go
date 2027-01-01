package main

import (
	"encoding/json"
	"fmt"
	gh "github.com/cli/go-gh/v2"
	"log"
	"strings"
)

// テストで差し替えるためのパッケージ変数
var (
	ghExec   = gh.Exec
	logFatal = log.Fatal
)

func validateRepoFormat(repo string) error {
	if repo == "" {
		return nil
	}
	parts := strings.Split(repo, "/")
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" || strings.ContainsAny(repo, " \t\n\r") {
		return fmt.Errorf("invalid repository format %q: must be OWNER/REPO", repo)
	}
	return nil
}

func appendRepoFlag(args []string, repo string) []string {
	if repo == "" {
		return args
	}
	return append(args, "-R", repo)
}

func ghRepository(repo string) Repository {
	args := []string{"repo", "view"}
	if repo != "" {
		args = append(args, repo)
	}
	args = append(args, "--json", "name,owner,isInOrganization")
	stdOut, _, err := ghExec(args...)
	if err != nil {
		logFatal(err)
	}
	var repository Repository
	if err := json.Unmarshal(stdOut.Bytes(), &repository); err != nil {
		panic(err)
	}

	return repository
}

func ghCurrentPullRequest() Content {
	args := []string{"pr", "view", "--json", "id,number,title"}
	stdOut, _, err := ghExec(args...)
	if err != nil {
		logFatal(err)
	}

	var currentPR Content
	if err := json.Unmarshal(stdOut.Bytes(), &currentPR); err != nil {
		panic(err)
	}

	return currentPR
}

func ghContent(contentType string, number string, repo string) Content {
	var subCommand string
	if contentType == "Issue" {
		subCommand = "issue"
	} else {
		subCommand = "pr"
	}
	args := appendRepoFlag([]string{subCommand, "view", number, "--json", "id,number,title"}, repo)
	stdOut, _, err := ghExec(args...)
	if err != nil {
		logFatal("Error: not found " + contentType)
	}
	var content Content
	if err := json.Unmarshal(stdOut.Bytes(), &content); err != nil {
		panic(err)
	}

	return content
}

func ghContentList(contentType string, repo string) []Content {
	var subCommand string
	if contentType == "Issue" {
		subCommand = "issue"
	} else {
		subCommand = "pr"
	}
	args := appendRepoFlag([]string{subCommand, "list", "--limit", "50", "--json", "id,number,title"}, repo)
	stdOut, _, err := ghExec(args...)
	if err != nil {
		logFatal(err)
	}
	var contents []Content

	if err := json.Unmarshal(stdOut.Bytes(), &contents); err != nil {
		panic(err)
	}

	return contents
}
