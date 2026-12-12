package blog

import (
	"io/fs"

	"github.com/MescoCzubinski/homepage/backend/cache"
)

type Repo struct {
	files  fs.FS
	assets fs.FS
	cache  *cache.Cache
}

func newRepo(files fs.FS, c *cache.Cache) (*Repo, error) {
	assets, err := fs.Sub(files, "assets")
	if err != nil {
		return nil, err
	}

	return &Repo{files: files, assets: assets, cache: c}, nil
}

func (r *Repo) findPostNames() ([]string, error) {
	return fs.Glob(r.files, "*.md")
}

func (r *Repo) findFileByName(name string) ([]byte, error) {
	return fs.ReadFile(r.files, name)
}

func (r *Repo) findFileInfoByName(name string) (fs.FileInfo, error) {
	return fs.Stat(r.files, name)
}

func (r *Repo) findAssetInfoByName(name string) (fs.FileInfo, error) {
	return fs.Stat(r.assets, name)
}

func (r *Repo) findAssets() fs.FS {
	return r.assets
}

func (r *Repo) savePosts(posts []cache.Post) error {
	return r.cache.SavePosts(posts)
}
