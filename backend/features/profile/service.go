package profile

import (
	"bytes"
	"cmp"
	"errors"
	"fmt"
	"io/fs"
	"net/url"
	"path"
	"regexp"
	"strings"

	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/text"

	"github.com/MescoCzubinski/homepage/backend/cache"
	"github.com/MescoCzubinski/homepage/backend/common"
)

type Section struct {
	Title    string `json:"title"`
	HTML     string `json:"html"`
	Icons    []Icon `json:"icons"`
	markdown string
}

type Icon struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type Service struct {
	repo *Repo
}

func NewService(c *cache.Cache) *Service {
	return &Service{repo: newRepo(c)}
}

func (s *Service) Sections() ([]Section, error) {
	readme, err := s.repo.findReadme()
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return []Section{}, nil
	case err != nil:
		return nil, err
	}
	return parseSections(readme)
}

func (s *Service) Markdown() (string, error) {
	sections, err := s.Sections()
	if err != nil {
		return "", err
	}

	var b strings.Builder
	b.WriteString("# Home\n")
	for _, section := range sections {
		if section.Title != "" {
			fmt.Fprintf(&b, "\n## %s\n", section.Title)
		}

		b.WriteString(section.markdown)
		if len(section.Icons) > 0 {
			names := make([]string, 0, len(section.Icons))
			for _, icon := range section.Icons {
				names = append(names, icon.Name)
			}

			fmt.Fprintf(&b, "\nTechnologies: %s\n", strings.Join(names, ", "))
		}
	}

	return b.String(), nil
}

var (
	imgTag    = regexp.MustCompile(`<img\b[^>]*>`)
	attribute = regexp.MustCompile(`([a-z]+)="([^"]*)"`)
)

var md = common.NewMarkdown()

func parseSections(readme []byte) ([]Section, error) {
	doc := md.Parser().Parse(text.NewReader(readme))
	var sections []Section
	var hasContent []bool
	current := func() int {
		if len(sections) == 0 {
			sections = append(sections, Section{})
			hasContent = append(hasContent, false)
		}

		return len(sections) - 1
	}

	render := func(n ast.Node) (string, error) {
		var html bytes.Buffer
		if err := md.Renderer().Render(&html, readme, n); err != nil {
			return "", fmt.Errorf("render README: %w", err)
		}
		return html.String(), nil
	}

	for n := doc.FirstChild(); n != nil; n = n.NextSibling() {
		switch node := n.(type) {
		case *ast.Heading:
			html, err := render(node)
			if err != nil {
				return nil, err
			}

			sections = append(sections, Section{Title: plainText(node, readme), HTML: html})
			hasContent = append(hasContent, false)
		case *ast.Paragraph:
			if isOnlyImages(node) {
				continue
			}

			html, err := render(node)
			if err != nil {
				return nil, err
			}

			i := current()
			sections[i].HTML += html
			sections[i].markdown += "\n" + strings.TrimSpace(lines(node, readme)) + "\n"
			hasContent[i] = true
		case *ast.HTMLBlock:
			found := icons(blockText(node, readme))
			if len(found) == 0 {
				continue
			}

			i := current()
			sections[i].Icons = append(sections[i].Icons, found...)
			hasContent[i] = true
		}
	}

	kept := []Section{}
	for i, s := range sections {
		if !hasContent[i] {
			continue
		}

		if s.Icons == nil {
			s.Icons = []Icon{}
		}

		kept = append(kept, s)
	}

	return kept, nil
}

func plainText(n ast.Node, source []byte) string {
	var b strings.Builder
	_ = ast.Walk(n, func(child ast.Node, entering bool) (ast.WalkStatus, error) {
		if t, ok := child.(*ast.Text); entering && ok {
			b.Write(t.Segment.Value(source))
		}

		return ast.WalkContinue, nil
	})

	return strings.TrimSpace(b.String())
}

func isOnlyImages(p *ast.Paragraph) bool {
	hasImage, hasText := false, false
	_ = ast.Walk(p, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}

		switch n.(type) {
		case *ast.Image:
			hasImage = true
			return ast.WalkSkipChildren, nil
		case *ast.Text:
			hasText = true
		}

		return ast.WalkContinue, nil
	})

	return hasImage && !hasText
}

func lines(n ast.Node, source []byte) string {
	var s strings.Builder
	segments := n.Lines()
	for i := range segments.Len() {
		segment := segments.At(i)
		s.Write(segment.Value(source))
	}

	return s.String()
}

func blockText(b *ast.HTMLBlock, source []byte) string {
	text := lines(b, source)
	if b.HasClosure() {
		text += string(b.ClosureLine.Value(source))
	}

	return text
}

func icons(html string) []Icon {
	var out []Icon
	for _, tag := range imgTag.FindAllString(html, -1) {
		attrs := map[string]string{}
		for _, m := range attribute.FindAllStringSubmatch(tag, -1) {
			attrs[m[1]] = m[2]
		}

		src, alt := attrs["src"], attrs["alt"]
		if src == "" || alt == "" {
			continue
		}

		out = append(out, Icon{ID: iconID(src), Name: strings.TrimSuffix(alt, " logo")})
	}

	return out
}

var deviconToSimpleIcons = map[string]string{
	"java":      "openjdk",
	"angularjs": "angular",
	"nextjs":    "nextdotjs",
	"nodejs":    "nodedotjs",
}

func iconID(src string) string {
	u, err := url.Parse(src)
	if err != nil {
		return ""
	}

	segments := strings.Split(strings.Trim(u.Path, "/"), "/")
	switch {
	case u.Host == "cdn.simpleicons.org":
		return segments[0]
	case strings.Contains(u.Path, "/devicon/icons/"):
		for i, s := range segments {
			if s == "icons" && i+1 < len(segments) {
				return cmp.Or(deviconToSimpleIcons[segments[i+1]], segments[i+1])
			}
		}
	case path.Ext(u.Path) == ".svg":
		return strings.TrimSuffix(path.Base(u.Path), ".svg")
	}
	return ""
}
