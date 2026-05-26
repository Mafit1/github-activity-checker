package repository

import (
	"context"
	"github-activity-checker/internal/model"

	"github.com/google/go-github/v88/github"
)

type Service struct {
	client *github.Client
}

func New(client *github.Client) *Service {
	return &Service{client: client}
}

func (s *Service) GetAllByUser(ctx context.Context, username string) ([]model.Repository, error) {
	repos, _, err := s.client.Repositories.ListByUser(ctx, username, nil)
	if err != nil {
		return nil, err
	}

	reposOut := make([]model.Repository, 0)

	for _, repo := range repos {
		reposOut = append(reposOut, parse(repo))
	}

	return reposOut, nil
}

func parse(repoFull *github.Repository) model.Repository {
	var repo model.Repository

	if repoFull.Name != nil {
		repo.Name = *repoFull.Name
	}
	if repoFull.FullName != nil {
		repo.FullName = *repoFull.FullName
	}
	if repoFull.Description != nil {
		repo.Description = *repoFull.Description
	}
	if repoFull.HTMLURL != nil {
		repo.URL = *repoFull.HTMLURL
	}

	return repo
}
