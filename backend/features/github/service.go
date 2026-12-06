package github

import (
	"context"
	"fmt"

	"github.com/MescoCzubinski/homepage/backend/cache"
)

type Service struct {
	repo  *Repo
	owner string
}

func NewService(c *cache.Cache, owner string) *Service {
	return &Service{repo: newRepo(c), owner: owner}
}

func (s *Service) Refresh(ctx context.Context) error {
	if err := s.refreshReadme(ctx); err != nil {
		return fmt.Errorf("refresh github: %w", err)
	}
	return nil
}

func (s *Service) refreshReadme(ctx context.Context) error {
	readme, err := s.repo.getReadmeByOwner(ctx, s.owner)
	if err != nil {
		return fmt.Errorf("profile README: %w", err)
	}
	return s.repo.saveReadme(readme)
}
