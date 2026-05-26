package repository

import (
	"context"
	"fmt"
	"github-activity-checker/internal/model"

	"github.com/spf13/cobra"
)

type RepoService interface {
	GetAllByUser(ctx context.Context, username string) ([]model.Repository, error)
}

func NewReposCommand(service RepoService) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "repos",
		Short: "Get all repositories by username",
		Long:  "Get all repositories by username",
		Run: func(cmd *cobra.Command, args []string) {
			username, err := cmd.Flags().GetString("name")
			if err != nil {
				return
			}
			repos, err := service.GetAllByUser(context.Background(), username)
			if err != nil {
				return
			}
			for i, r := range repos {
				fmt.Printf(
					"---------------Repository №%d---------------\nName: %s\nFull name: %s\nDescription: %s\nURL: %s\n",
					i+1,
					r.Name,
					r.FullName,
					r.Description,
					r.URL,
				)
			}
		},
	}
	cmd.Flags().String("name", "Mafit1", "Username for getting repositories")
	return cmd
}
