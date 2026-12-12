package profile

import (
	"net/http"

	"github.com/MescoCzubinski/homepage/backend/common"
)

func RegisterRoutes(mux *http.ServeMux, svc *Service) {
	mux.HandleFunc("GET /api/profile", getProfile(svc))
	mux.HandleFunc("GET /api/profile.md", getProfileMarkdown(svc))
}

func getProfile(svc *Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		sections, err := svc.Sections()
		common.WriteResult(w, sections, err)
	}
}

func getProfileMarkdown(svc *Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		markdown, err := svc.Markdown()
		common.WriteTextResult(w, common.MarkdownType, markdown, err)
	}
}
