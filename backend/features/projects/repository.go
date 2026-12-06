package projects

import (
	"os"

	"github.com/MescoCzubinski/homepage/backend/cache"
)

type Repo struct {
	cache      *cache.Cache
	configPath string
}

func newRepo(c *cache.Cache, configPath string) *Repo {
	return &Repo{cache: c, configPath: configPath}
}

func (r *Repo) findConfig() ([]byte, error) {
	return os.ReadFile(r.configPath)
}

func (r *Repo) saveSources(sources []cache.Source) error {
	return r.cache.SaveSources(sources)
}

func (r *Repo) findAboutByRepo(repo string) (string, error) {
	return r.cache.About(repo)
}

func (r *Repo) findImageInfoByURL(url string) (cache.ImageInfo, error) {
	return r.cache.ImageInfo(url)
}

func (r *Repo) findImageByURL(url string) ([]byte, error) {
	return r.cache.Image(url)
}
