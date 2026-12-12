package projects

import (
	"net/http"

	"github.com/MescoCzubinski/homepage/backend/common"
)

func RegisterRoutes(mux *http.ServeMux, svc *Service) {
	mux.HandleFunc("GET /api/projects", getProjects(svc))
	mux.HandleFunc("GET /api/projects.md", getProjectsMarkdown(svc))
	mux.HandleFunc("GET /api/projects/{owner}/{repo}/image", getProjectImage(svc))
}

func getProjects(svc *Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		list, err := svc.List()
		common.WriteResult(w, list, err)
	}
}

func getProjectsMarkdown(svc *Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		markdown, err := svc.Markdown()
		common.WriteTextResult(w, common.MarkdownType, markdown, err)
	}
}

func getProjectImage(svc *Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		img, err := svc.Image(r.PathValue("owner") + "/" + r.PathValue("repo"))
		if err != nil {
			common.WriteError(w, err)
			return
		}

		common.CacheForever(w)
		common.WriteBytes(w, img.ContentType, img.Data)
	}
}
