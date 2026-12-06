package health

import (
	"net/http"

	"github.com/MescoCzubinski/homepage/backend/common"
)

func RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/health", getHealth)
}

func getHealth(w http.ResponseWriter, _ *http.Request) {
	common.WriteJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}
