package profile

import (
	"net/http"

	"github.com/MescoCzubinski/homepage/backend/common"
)

func RegisterRoutes(mux *http.ServeMux, svc *Service) {
	mux.HandleFunc("GET /api/profile", getProfile(svc))
}

func getProfile(svc *Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		sections, err := svc.Sections()
		common.WriteResult(w, sections, err)
	}
}
