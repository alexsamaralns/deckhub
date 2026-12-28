package server

import (
	"net/http"

	"github.com/alexsamaralns/deckhub/internal/applications"
)

type healthResponse struct {
	Status  string `json:"status"`
	Service string `json:"service"`
}

func NewRouter(catalog applications.Catalog, iconResolver applications.IconResolver) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/health", handleHealth)
	mux.HandleFunc("GET /api/applications", handleApplications(catalog))
	mux.HandleFunc("GET /api/applications/{id}/icon", handleApplicationIcon(catalog, iconResolver))
	return mux
}

func handleHealth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, healthResponse{
		Status:  "ok",
		Service: "deckhub",
	})
}
