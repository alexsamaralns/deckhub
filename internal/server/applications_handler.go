package server

import (
	"log"
	"net/http"
	"net/url"

	"github.com/alexsamaralns/deckhub/internal/applications"
)

type applicationsResponse struct {
	Applications []applications.Application `json:"applications"`
}

func handleApplications(catalog applications.Catalog) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")

		items, err := catalog.List(r.Context())
		if err != nil {
			if r.Context().Err() != nil {
				return
			}
			log.Printf("Failed to list applications: %v", err)
			writeJSON(w, http.StatusInternalServerError, map[string]any{
				"error": map[string]string{
					"code": "INTERNAL_SERVER_ERROR",
				},
			})
			return
		}

		for index := range items {
			if items[index].IconReference != "" {
				items[index].IconURL = "/api/applications/" + url.PathEscape(items[index].ID) + "/icon"
			}
		}

		writeJSON(w, http.StatusOK, applicationsResponse{
			Applications: items,
		})
	}
}
