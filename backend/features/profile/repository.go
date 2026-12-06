package profile

import (
	"github.com/MescoCzubinski/homepage/backend/cache"
)

type Repo struct {
	cache *cache.Cache
}

func newRepo(c *cache.Cache) *Repo {
	return &Repo{cache: c}
}

func (r *Repo) findReadme() ([]byte, error) {
	return r.cache.Readme()
}
