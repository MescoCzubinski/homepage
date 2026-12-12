package blog

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/MescoCzubinski/homepage/backend/common"
)

func RegisterRoutes(mux *http.ServeMux, svc *Service) {
	mux.HandleFunc("GET /api/blog", getBlogPosts(svc))
	mux.HandleFunc("GET /api/blog.md", getBlogMarkdown(svc))
	mux.HandleFunc("GET /api/blog/{slug}", getBlogPost(svc))
	mux.Handle("GET "+assetsURL, getBlogAsset(svc))
}

func getBlogPosts(svc *Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		page, pageErr := common.IntParam(r, "page")
		size, sizeErr := common.IntParam(r, "size")
		if err := errors.Join(pageErr, sizeErr); err != nil {
			common.WriteError(w, err)
			return
		}

		p, err := svc.Page(page, size)
		common.WriteResult(w, p, err)
	}
}

func getBlogMarkdown(svc *Service) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		common.WriteBytes(w, common.MarkdownType, []byte(svc.ListMarkdown()))
	}
}

func getBlogPost(svc *Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if slug, isMarkdown := strings.CutSuffix(r.PathValue("slug"), ".md"); isMarkdown {
			markdown, err := svc.PostMarkdown(slug)
			common.WriteTextResult(w, common.MarkdownType, markdown, err)
			return
		}

		a, err := svc.Get(r.PathValue("slug"))
		common.WriteResult(w, a, err)
	}
}

func getBlogAsset(svc *Service) http.Handler {
	files := http.FileServerFS(svc.Assets())
	return http.StripPrefix(assetsURL, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if webp, ok := svc.Image(r.URL.Path); ok {
			common.CacheFor(w, 24*time.Hour)
			common.WriteBytes(w, "image/webp", webp)
			return
		}

		if err := svc.Asset(r.URL.Path); err != nil {
			common.WriteError(w, err)
			return
		}

		common.CacheFor(w, 24*time.Hour)
		files.ServeHTTP(w, r)
	}))
}
