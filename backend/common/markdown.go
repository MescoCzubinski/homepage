package common

import (
	"github.com/yuin/goldmark"
	"go.abhg.dev/goldmark/frontmatter"
)

func NewMarkdown() goldmark.Markdown {
	return goldmark.New(goldmark.WithExtensions(&frontmatter.Extender{}))
}
