package page

import (
	"github.com/MescoCzubinski/homepage/backend/cache"
)

type Repo struct {
	cache *cache.Cache
}

func newRepo(c *cache.Cache) *Repo {
	return &Repo{cache: c}
}

func (r *Repo) findSources() ([]cache.Source, error) {
	return r.cache.Sources()
}

func (r *Repo) findPosts() ([]cache.Post, error) {
	return r.cache.Posts()
}
