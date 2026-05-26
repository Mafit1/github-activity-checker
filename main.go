package main

import (
	"github-activity-checker/cmd"
	repoService "github-activity-checker/internal/service/repository"
	"log"

	"github.com/google/go-github/v88/github"
)

func main() {
	client, err := github.NewClient()
	if err != nil {
		log.Fatalf("failed to create github API client")
	}

	repositoryService := repoService.New(client)

	cmd.Execute(repositoryService)
}
