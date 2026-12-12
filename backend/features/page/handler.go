package page

import (
	"net/http"

	"github.com/MescoCzubinski/homepage/backend/common"
)

func RegisterRoutes(mux *http.ServeMux, svc *Service) {
	mux.HandleFunc("GET /api/pages", getPages(svc))
	mux.HandleFunc("GET /api/llms.txt", getLLMs(svc))
	mux.HandleFunc("GET /api/sitemap.xml", getSitemap(svc))
}

func getPages(svc *Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		pages, err := svc.List()
		common.WriteResult(w, pages, err)
	}
}

func getLLMs(svc *Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		text, err := svc.LLMs()
		common.WriteTextResult(w, "text/plain; charset=utf-8", text, err)
	}
}

func getSitemap(svc *Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		sitemap, err := svc.Sitemap()
		common.WriteTextResult(w, "application/xml; charset=utf-8", sitemap, err)
	}
}
