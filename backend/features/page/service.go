package page

import (
	"encoding/xml"
	"fmt"
	"net/url"
	"strings"

	"github.com/MescoCzubinski/homepage/backend/cache"
)

const (
	pageProjects     = "projects"
	pageHome         = "home"
	pageBlog         = "blog"
	siteName         = "czubinski.dev"
	siteSummary      = "Personal website of Mieszko Czubiński: his profile, projects and blog. Every page below is Markdown."
	sitemapNamespace = "http://www.sitemaps.org/schemas/sitemap/0.9"
)

var pages = map[string]struct {
	title    string
	path     string
	markdown string
	about    string
}{
	pageHome:     {title: "Home", path: "/", markdown: "/index.md", about: "who he is, what he studies and the technologies he uses"},
	pageProjects: {title: "Projects", path: "/projects", markdown: "/projects.md", about: "his projects with descriptions, repositories and live versions"},
	pageBlog:     {title: "Blog", path: "/blog", markdown: "/blog.md", about: "all blog posts"},
}

type urlSet struct {
	XMLName   xml.Name     `xml:"urlset"`
	Namespace string       `xml:"xmlns,attr"`
	URLs      []sitemapURL `xml:"url"`
}

type sitemapURL struct {
	Loc     string `xml:"loc"`
	LastMod string `xml:"lastmod,omitempty"`
}

type Service struct {
	repo    *Repo
	siteURL string
}

func NewService(c *cache.Cache, siteURL string) *Service {
	return &Service{repo: newRepo(c), siteURL: siteURL}
}

func (s *Service) List() ([]string, error) {
	sources, err := s.repo.findSources()
	if err != nil {
		return nil, err
	}

	posts, err := s.repo.findPosts()
	if err != nil {
		return nil, err
	}
	return listPages(sources, posts), nil
}

func (s *Service) LLMs() (string, error) {
	sources, err := s.repo.findSources()
	if err != nil {
		return "", err
	}

	posts, err := s.repo.findPosts()
	if err != nil {
		return "", err
	}

	var b strings.Builder
	fmt.Fprintf(&b, "# %s\n\n> %s\n\n## Pages\n\n", siteName, siteSummary)
	for _, id := range listPages(sources, posts) {
		p := pages[id]
		fmt.Fprintf(&b, "- [%s](%s%s): %s\n", p.title, s.siteURL, p.markdown, p.about)
	}

	if len(posts) > 0 {
		b.WriteString("\n## Blog\n\n")
	}

	for _, post := range posts {
		fmt.Fprintf(&b, "- [%s](%s/blog/%s.md): %s\n", post.Title, s.siteURL, url.PathEscape(post.Slug), post.Summary)
	}

	return b.String(), nil
}

func (s *Service) Sitemap() (string, error) {
	sources, err := s.repo.findSources()
	if err != nil {
		return "", err
	}

	posts, err := s.repo.findPosts()
	if err != nil {
		return "", err
	}

	set := urlSet{Namespace: sitemapNamespace}
	for _, id := range listPages(sources, posts) {
		u := sitemapURL{Loc: s.siteURL + pages[id].path}
		if id == pageBlog {
			u.LastMod = posts[0].Date
		}

		set.URLs = append(set.URLs, u)
	}

	for _, post := range posts {
		set.URLs = append(set.URLs, sitemapURL{Loc: s.siteURL + "/blog/" + url.PathEscape(post.Slug), LastMod: post.Date})
	}

	data, err := xml.MarshalIndent(set, "", "  ")
	if err != nil {
		return "", fmt.Errorf("encode sitemap: %w", err)
	}
	return xml.Header + string(data) + "\n", nil
}

func listPages(sources []cache.Source, posts []cache.Post) []string {
	var ids []string
	if len(sources) > 0 {
		ids = append(ids, pageProjects)
	}

	ids = append(ids, pageHome)
	if len(posts) > 0 {
		ids = append(ids, pageBlog)
	}

	return ids
}
