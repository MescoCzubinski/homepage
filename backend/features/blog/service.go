package blog

import (
	"bytes"
	"cmp"
	"errors"
	"fmt"
	"io/fs"
	"net/url"
	"path"
	"slices"
	"strings"
	"time"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/text"
	"go.abhg.dev/goldmark/frontmatter"

	"github.com/MescoCzubinski/homepage/backend/cache"
	"github.com/MescoCzubinski/homepage/backend/common"
)

const (
	assetsURL   = "/api/blog/assets/"
	edge        = 3
	maxPageSize = 60
)

var convertedToWebP = map[string]bool{".png": true, ".jpg": true, ".jpeg": true}

var errInvalidPost = errors.New("invalid post")

type Summary struct {
	Slug    string `json:"slug"`
	Title   string `json:"title"`
	Date    string `json:"date"`
	Summary string `json:"summary"`
}

type Post struct {
	Summary
	HTML string `json:"html"`
}

type Page struct {
	Posts []Summary `json:"posts"`
	Total int       `json:"total"`
}

type frontMatter struct {
	Title   string `yaml:"title"`
	Date    string `yaml:"date"`
	Summary string `yaml:"summary"`
}

type Service struct {
	repo      *Repo
	siteURL   string
	list      []Summary
	posts     map[string]Post
	markdowns map[string]string
	images    map[string][]byte
}

func NewService(files fs.FS, c *cache.Cache, siteURL string) (*Service, error) {
	repo, err := newRepo(files, c)
	if err != nil {
		return nil, fmt.Errorf("open blog assets: %w", err)
	}

	names, err := repo.findPostNames()
	if err != nil {
		return nil, fmt.Errorf("list posts: %w", err)
	}

	md := common.NewMarkdown()

	s := &Service{repo: repo, siteURL: siteURL, posts: map[string]Post{}, markdowns: map[string]string{}, images: map[string][]byte{}}
	for _, name := range names {
		p, markdown, err := s.render(md, name)
		if err != nil {
			return nil, err
		}

		s.posts[p.Slug] = p
		s.markdowns[p.Slug] = markdown
		s.list = append(s.list, p.Summary)
	}

	slices.SortFunc(s.list, func(a, b Summary) int {
		return cmp.Or(cmp.Compare(b.Date, a.Date), cmp.Compare(a.Slug, b.Slug))
	})

	posts := make([]cache.Post, 0, len(s.list))
	for _, p := range s.list {
		posts = append(posts, cache.Post{Slug: p.Slug, Title: p.Title, Date: p.Date, Summary: p.Summary})
	}

	if err := repo.savePosts(posts); err != nil {
		return nil, fmt.Errorf("save posts: %w", err)
	}
	return s, nil
}

func (s *Service) List() []Summary {
	return s.list
}

func (s *Service) Page(page, size int) (Page, error) {
	if page < 1 || size < 1 || size > maxPageSize {
		return Page{}, fmt.Errorf("page %d of size %d: %w", page, size, common.ErrInvalid)
	}

	start := 0
	if page > 1 {
		page = min(page, len(s.list)+1)
		start = (page-1)*size + edge
	}

	start = min(start, len(s.list))
	end := min(start+size, len(s.list))
	posts := make([]Summary, end-start)
	copy(posts, s.list[start:end])
	return Page{Posts: posts, Total: len(s.list)}, nil
}

func (s *Service) Get(slug string) (Post, error) {
	p, ok := s.posts[slug]
	if !ok {
		return Post{}, fmt.Errorf("post %q: %w", slug, common.ErrNotFound)
	}
	return p, nil
}

func (s *Service) ListMarkdown() string {
	var b strings.Builder
	b.WriteString("# Blog\n\n")
	for _, p := range s.list {
		fmt.Fprintf(&b, "- [%s](%s/blog/%s.md) (%s): %s\n", p.Title, s.siteURL, url.PathEscape(p.Slug), p.Date, p.Summary)
	}

	return b.String()
}

func (s *Service) PostMarkdown(slug string) (string, error) {
	markdown, ok := s.markdowns[slug]
	if !ok {
		return "", fmt.Errorf("post %q: %w", slug, common.ErrNotFound)
	}
	return markdown, nil
}

func (s *Service) Image(name string) ([]byte, bool) {
	webp, ok := s.images[name]
	return webp, ok
}

func (s *Service) Asset(name string) error {
	info, err := s.repo.findAssetInfoByName(name)
	if err != nil || info.IsDir() {
		return fmt.Errorf("asset %q: %w", name, common.ErrNotFound)
	}
	return nil
}

func (s *Service) Assets() fs.FS {
	return s.repo.findAssets()
}

func (s *Service) render(md goldmark.Markdown, name string) (Post, string, error) {
	src, err := s.repo.findFileByName(name)
	if err != nil {
		return Post{}, "", fmt.Errorf("read %s: %w", name, err)
	}

	ctx := parser.NewContext()
	doc := md.Parser().Parse(text.NewReader(src), parser.WithContext(ctx))
	served, err := s.serveImagesFromAssets(doc)
	if err != nil {
		return Post{}, "", fmt.Errorf("%w: %s: %v", errInvalidPost, name, err)
	}

	var html bytes.Buffer
	if err := md.Renderer().Render(&html, src, doc); err != nil {
		return Post{}, "", fmt.Errorf("render %s: %w", name, err)
	}

	data := frontmatter.Get(ctx)
	if data == nil {
		return Post{}, "", fmt.Errorf("%w: %s: no front matter", errInvalidPost, name)
	}

	var meta frontMatter
	if err := data.Decode(&meta); err != nil {
		return Post{}, "", fmt.Errorf("%w: %s: %v", errInvalidPost, name, err)
	}

	if meta.Title == "" || meta.Summary == "" {
		return Post{}, "", fmt.Errorf("%w: %s: title and summary are required", errInvalidPost, name)
	}

	if _, err := time.Parse(time.DateOnly, meta.Date); err != nil {
		return Post{}, "", fmt.Errorf("%w: %s: date must be YYYY-MM-DD", errInvalidPost, name)
	}

	markdown := string(src)
	for dest, url := range served {
		markdown = strings.ReplaceAll(markdown, "]("+dest, "]("+s.siteURL+url)
	}

	return Post{
		Summary: Summary{
			Slug:    strings.TrimSuffix(path.Base(name), ".md"),
			Title:   meta.Title,
			Date:    meta.Date,
			Summary: meta.Summary,
		},
		HTML: html.String(),
	}, markdown, nil
}

func (s *Service) serveImagesFromAssets(doc ast.Node) (map[string]string, error) {
	served := map[string]string{}
	err := ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		img, ok := n.(*ast.Image)
		if !entering || !ok {
			return ast.WalkContinue, nil
		}

		img.SetAttributeString("loading", []byte("lazy"))
		dest := string(img.Destination)
		if u, err := url.Parse(dest); err == nil && (u.IsAbs() || strings.HasPrefix(dest, "/")) {
			return ast.WalkContinue, nil
		}

		file := path.Clean(dest)
		if !strings.HasPrefix(file, "assets/") || !fs.ValidPath(file) {
			return ast.WalkStop, fmt.Errorf("image %q must be in assets/", dest)
		}

		if info, err := s.repo.findFileInfoByName(file); err != nil || info.IsDir() {
			return ast.WalkStop, fmt.Errorf("image %q not found", dest)
		}

		asset := strings.TrimPrefix(file, "assets/")
		if ext := path.Ext(asset); convertedToWebP[strings.ToLower(ext)] {
			webpName := strings.TrimSuffix(asset, ext) + ".webp"
			if err := s.convertToWebP(file, webpName); err != nil {
				return ast.WalkStop, fmt.Errorf("image %q: %w", dest, err)
			}

			asset = webpName
		}

		served[dest] = assetsURL + asset
		img.Destination = []byte(served[dest])
		return ast.WalkContinue, nil
	})

	if err != nil {
		return nil, err
	}
	return served, nil
}

func (s *Service) convertToWebP(file, webpName string) error {
	if _, ok := s.images[webpName]; ok {
		return nil
	}

	data, err := s.repo.findFileByName(file)
	if err != nil {
		return err
	}

	webp, err := common.ToWebP(data)
	if err != nil {
		return err
	}

	s.images[webpName] = webp
	return nil
}
