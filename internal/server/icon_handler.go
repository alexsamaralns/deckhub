package server

import (
	"bytes"
	"errors"
	"io/fs"
	"log"
	"net/http"
	"time"

	"github.com/alexsamaralns/deckhub/internal/applications"
)

func handleApplicationIcon(catalog applications.Catalog, resolver applications.IconResolver) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		id := r.PathValue("id")
		items, err := catalog.List(r.Context())
		if err != nil {
			if r.Context().Err() != nil {
				return
			}
			log.Printf("Failed to load application catalog: %v", err)
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			return
		}
		var reference string
		for _, item := range items {
			if item.ID == id {
				reference = item.IconReference
				break
			}
		}
		if reference == "" {
			http.NotFound(w, r)
			return
		}
		path, err := resolver.Resolve(r.Context(), reference)
		if err != nil {
			if r.Context().Err() != nil {
				return
			}
			if errors.Is(err, fs.ErrNotExist) {
				http.NotFound(w, r)
				return
			}
			log.Printf("Failed to resolve application icon: %v", err)
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			return
		}
		data, contentType, err := readIconImage(path)
		if err != nil {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", contentType)
		w.Header().Set("Cache-Control", "private, max-age=30")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Cross-Origin-Resource-Policy", "same-origin")
		w.Header().Set("Content-Security-Policy", "sandbox; default-src 'none'; style-src 'unsafe-inline'; img-src data:; base-uri 'none'; form-action 'none'; frame-ancestors 'none'")
		http.ServeContent(w, r, "", time.Time{}, bytes.NewReader(data))
	}
}
