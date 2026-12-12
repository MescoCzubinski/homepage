package projects

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net/url"
	"regexp"
	"strings"

	"github.com/MescoCzubinski/homepage/backend/cache"
	"github.com/MescoCzubinski/homepage/backend/common"
)

const imageContentType = "image/webp"

var errInvalidConfig = errors.New("invalid projects config")

var namePart = regexp.MustCompile(`^[A-Za-z0-9._-]+$`)

type Project struct {
	ID         string   `json:"id"`
	Title      string   `json:"title"`
	About      *string  `json:"about"`
	RepoURL    string   `json:"repoUrl"`
	PreviewURL *string  `json:"previewUrl"`
	Image      *Picture `json:"image"`
}

type Picture struct {
	URL string `json:"url"`
	Alt string `json:"alt"`
}

type Image struct {
	Data        []byte
	ContentType string
}

type projectRef struct {
	owner       string
	name        string
	url         string
	title       string
	previewURL  string
	description string
	imageURL    string
	imageAlt    string
}

type entry struct {
	Name        string `json:"name"`
	RepoURL     string `json:"repo_url"`
	PreviewURL  string `json:"preview_url"`
	Description string `json:"description"`
	ImageURL    string `json:"image_url"`
	ImageAlt    string `json:"image_alt"`
}

type Service struct {
	repo    *Repo
	siteURL string
	refs    []projectRef
}

func NewService(c *cache.Cache, configPath, siteURL string) (*Service, error) {
	repo := newRepo(c, configPath)
	data, err := repo.findConfig()
	if err != nil {
		return nil, fmt.Errorf("read projects config: %w", err)
	}

	refs, err := parseConfig(data)
	if err != nil {
		return nil, err
	}

	sources := make([]cache.Source, 0, len(refs))
	for _, ref := range refs {
		sources = append(sources, cache.Source{Owner: ref.owner, Name: ref.name, ImageURL: ref.imageURL})
	}

	if err := repo.saveSources(sources); err != nil {
		return nil, fmt.Errorf("save project sources: %w", err)
	}
	return &Service{repo: repo, siteURL: siteURL, refs: refs}, nil
}

func (s *Service) Count() int {
	return len(s.refs)
}

func (s *Service) List() ([]Project, error) {
	list := make([]Project, 0, len(s.refs))
	for _, ref := range s.refs {
		about, err := s.about(ref)
		if err != nil {
			return nil, err
		}

		picture, err := s.picture(ref)
		if err != nil {
			return nil, err
		}

		list = append(list, Project{
			ID:         ref.id(),
			Title:      ref.title,
			About:      nonEmpty(about),
			RepoURL:    ref.url,
			PreviewURL: nonEmpty(ref.previewURL),
			Image:      picture,
		})
	}

	return list, nil
}

func (s *Service) Markdown() (string, error) {
	list, err := s.List()
	if err != nil {
		return "", err
	}

	var b strings.Builder
	b.WriteString("# Projects\n")
	for _, p := range list {
		fmt.Fprintf(&b, "\n## %s\n\n", p.Title)
		if p.About != nil {
			b.WriteString(*p.About + "\n\n")
		}

		fmt.Fprintf(&b, "- Repository: %s\n", p.RepoURL)
		if p.PreviewURL != nil {
			fmt.Fprintf(&b, "- Live: %s\n", *p.PreviewURL)
		}

		if p.Image != nil {
			fmt.Fprintf(&b, "\n![%s](%s%s)\n", p.Image.Alt, s.siteURL, p.Image.URL)
		}
	}

	return b.String(), nil
}

func (s *Service) Image(projectID string) (Image, error) {
	ref, ok := s.find(projectID)
	if !ok || ref.imageURL == "" {
		return Image{}, fmt.Errorf("image of %q: %w", projectID, common.ErrNotFound)
	}

	data, err := s.repo.findImageByURL(ref.imageURL)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return Image{}, fmt.Errorf("image of %s: %w", projectID, common.ErrUnavailable)
	case err != nil:
		return Image{}, fmt.Errorf("image of %s: %w", projectID, err)
	}
	return Image{Data: data, ContentType: imageContentType}, nil
}

func (s *Service) find(projectID string) (projectRef, bool) {
	for _, ref := range s.refs {
		if ref.id() == projectID {
			return ref, true
		}
	}

	return projectRef{}, false
}

func (s *Service) about(ref projectRef) (string, error) {
	if ref.description != "" {
		return ref.description, nil
	}

	about, err := s.repo.findAboutByRepo(ref.id())
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return "", nil
	case err != nil:
		return "", err
	}
	return about, nil
}

func (s *Service) picture(ref projectRef) (*Picture, error) {
	if ref.imageURL == "" {
		return nil, nil
	}

	info, err := s.repo.findImageInfoByURL(ref.imageURL)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return nil, nil
	case err != nil:
		return nil, err
	}

	return &Picture{
		URL: fmt.Sprintf("/api/projects/%s/%s/image?v=%s", ref.owner, ref.name, info.Version),
		Alt: ref.imageAlt,
	}, nil
}

func (r projectRef) id() string {
	return r.owner + "/" + r.name
}

func parseConfig(data []byte) ([]projectRef, error) {
	var entries []entry
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&entries); err != nil {
		return nil, fmt.Errorf("%w: must be a list of {\"name\", \"repo_url\", \"preview_url\", \"description\", \"image_url\", \"image_alt\"}: %v", errInvalidConfig, err)
	}

	refs := make([]projectRef, 0, len(entries))
	seen := map[string]bool{}
	for _, e := range entries {
		raw := e.RepoURL
		r, err := parseRepoURL(raw)
		if err != nil {
			return nil, err
		}

		r.title = strings.TrimSpace(e.Name)
		if r.title == "" {
			return nil, fmt.Errorf("%w: %s has no name", errInvalidConfig, raw)
		}

		if e.PreviewURL != "" && !isWebURL(e.PreviewURL) {
			return nil, fmt.Errorf("%w: preview_url %q of %s is not an https URL", errInvalidConfig, e.PreviewURL, raw)
		}

		r.previewURL = e.PreviewURL
		r.description = strings.TrimSpace(e.Description)
		r.imageAlt = strings.TrimSpace(e.ImageAlt)
		if e.ImageURL == "" && r.imageAlt != "" {
			return nil, fmt.Errorf("%w: %s has image_alt but no image_url", errInvalidConfig, raw)
		}

		if e.ImageURL != "" {
			if r.imageURL, err = imageDownloadURL(e.ImageURL); err != nil {
				return nil, fmt.Errorf("%w: image_url of %s: %v", errInvalidConfig, raw, err)
			}

			if r.imageAlt == "" {
				return nil, fmt.Errorf("%w: %s has image_url but no image_alt", errInvalidConfig, raw)
			}
		}

		key := strings.ToLower(r.id())
		if seen[key] {
			return nil, fmt.Errorf("%w: %s is listed twice", errInvalidConfig, raw)
		}

		seen[key] = true
		refs = append(refs, r)
	}

	return refs, nil
}

func parseRepoURL(raw string) (projectRef, error) {
	u, err := url.Parse(raw)
	if err == nil && u.Scheme == "https" && u.Host == "github.com" && u.RawQuery == "" && u.Fragment == "" {
		parts := strings.Split(strings.Trim(u.Path, "/"), "/")
		if len(parts) == 2 && namePart.MatchString(parts[0]) && namePart.MatchString(parts[1]) {
			owner, name := parts[0], parts[1]
			return projectRef{owner: owner, name: name, url: "https://github.com/" + owner + "/" + name}, nil
		}
	}

	return projectRef{}, fmt.Errorf("%w: %q is not https://github.com/<owner>/<repository>", errInvalidConfig, raw)
}

func imageDownloadURL(raw string) (string, error) {
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "https" {
		return "", fmt.Errorf("%q is not an https URL", raw)
	}

	if u.Host != "github.com" && !strings.HasSuffix(u.Host, ".githubusercontent.com") {
		return "", fmt.Errorf("%q is not on github.com or githubusercontent.com", raw)
	}

	parts := strings.SplitN(strings.TrimPrefix(u.Path, "/"), "/", 4)
	if u.Host == "github.com" && len(parts) == 4 && parts[2] == "blob" {
		parts[2] = "raw"
		u.Path = "/" + strings.Join(parts, "/")
	}

	return u.String(), nil
}

func isWebURL(raw string) bool {
	u, err := url.Parse(raw)
	return err == nil && u.Scheme == "https" && u.Host != ""
}

func nonEmpty(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}
