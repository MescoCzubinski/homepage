package page

import (
	"net/http"

	"github.com/MescoCzubinski/homepage/backend/common"
)

func RegisterRoutes(mux *http.ServeMux, svc *Service) {
	mux.HandleFunc("GET /api/pages", getPages(svc))
}

func getPages(svc *Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		pages, err := svc.List()
		common.WriteResult(w, pages, err)
	}
}
