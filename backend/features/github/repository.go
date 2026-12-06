package github

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/MescoCzubinski/homepage/backend/cache"
)

const (
	apiURL         = "https://api.github.com"
	requestTimeout = 10 * time.Second
	rawMedia       = "application/vnd.github.raw+json"
)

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

func (r *Repo) saveReadme(readme []byte) error {
	return r.cache.SaveReadme(readme)
}
