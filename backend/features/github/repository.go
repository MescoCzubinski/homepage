package github

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/MescoCzubinski/homepage/backend/cache"
)

const (
	apiURL           = "https://api.github.com"
	requestTimeout   = 10 * time.Second
	downloadTimeout  = 60 * time.Second
	maxDownloadBytes = 50 << 20
	rawMedia         = "application/vnd.github.raw+json"
	jsonMedia        = "application/vnd.github+json"
)

type download struct {
	status int
	data   []byte
	etag   string
}

type Repo struct {
	http  *http.Client
	cache *cache.Cache
}

func newRepo(c *cache.Cache) *Repo {
	return &Repo{http: &http.Client{}, cache: c}
}

func (r *Repo) getReadmeByOwner(ctx context.Context, owner string) ([]byte, error) {
	return r.get(ctx, fmt.Sprintf("/repos/%s/%s/readme", owner, owner), rawMedia)
}

func (r *Repo) getAboutByRepo(ctx context.Context, owner, name string) (string, error) {
	body, err := r.get(ctx, fmt.Sprintf("/repos/%s/%s", owner, name), jsonMedia)
	if err != nil {
		return "", err
	}

	var repo struct {
		Description *string `json:"description"`
	}

	if err := json.Unmarshal(body, &repo); err != nil {
		return "", fmt.Errorf("decode repository %s/%s: %w", owner, name, err)
	}

	if repo.Description == nil {
		return "", nil
	}
	return *repo.Description, nil
}

func (r *Repo) getImageByURL(ctx context.Context, url, etag string) (download, error) {
	ctx, cancel := context.WithTimeout(ctx, downloadTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return download{}, err
	}

	if etag != "" {
		req.Header.Set("If-None-Match", etag)
	}

	res, err := r.http.Do(req)
	if err != nil {
		return download{}, err
	}
	defer res.Body.Close()

	data, err := io.ReadAll(io.LimitReader(res.Body, maxDownloadBytes+1))
	if err != nil {
		return download{}, err
	}

	if len(data) > maxDownloadBytes {
		return download{}, fmt.Errorf("%s is over %d MB", url, maxDownloadBytes>>20)
	}
	return download{status: res.StatusCode, data: data, etag: res.Header.Get("ETag")}, nil
}

func (r *Repo) get(ctx context.Context, path, accept string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, requestTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, apiURL+path, nil)
	if err != nil {
		return nil, fmt.Errorf("build request for %s: %w", path, err)
	}

	req.Header.Set("Accept", accept)

	res, err := r.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("fetch %s: %w", path, err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("fetch %s: status %d", path, res.StatusCode)
	}

	body, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", path, err)
	}
	return body, nil
}

func (r *Repo) findSources() ([]cache.Source, error) {
	return r.cache.Sources()
}

func (r *Repo) findImageInfoByURL(url string) (cache.ImageInfo, error) {
	return r.cache.ImageInfo(url)
}

func (r *Repo) saveReadme(readme []byte) error {
	return r.cache.SaveReadme(readme)
}

func (r *Repo) saveAbout(repo, about string) error {
	return r.cache.SaveAbout(repo, about)
}

func (r *Repo) saveImage(url string, info cache.ImageInfo, webp []byte) error {
	return r.cache.SaveImage(url, info, webp)
}
