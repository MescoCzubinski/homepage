package page

import (
	"github.com/MescoCzubinski/homepage/backend/cache"
)

const (
	pageProjects = "projects"
	pageHome     = "home"
	pageBlog     = "blog"
)

type Service struct {
	repo *Repo
}

func NewService(c *cache.Cache) *Service {
	return &Service{repo: newRepo(c)}
}

func (s *Service) List() ([]string, error) {
	sources, err := s.repo.findSources()
	if err != nil {
		return nil, err
	}

	postCount, err := s.repo.findPostCount()
	if err != nil {
		return nil, err
	}

	var pages []string
	if len(sources) > 0 {
		pages = append(pages, pageProjects)
	}

	pages = append(pages, pageHome)
	if postCount > 0 {
		pages = append(pages, pageBlog)
	}

	return pages, nil
}
