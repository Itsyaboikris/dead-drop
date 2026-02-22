// server/handler/upload.go
package handler

import (
	"encoding/json"
	"net/http"

	"github.com/itsyaboikris/DeadDrop/id"
	"github.com/itsyaboikris/DeadDrop/storage"
)

const maxUploadBytes = 10 << 20 // 10 MiB

func Upload(store storage.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		if err := r.ParseMultipartForm(maxUploadBytes); err != nil {
			http.Error(w, "file too large or invalid form", http.StatusBadRequest)
			return
		}
		file, header, err := r.FormFile("file")
		if err != nil {
			http.Error(w, "missing file", http.StatusBadRequest)
			return
		}
		defer file.Close()

		dropID, err := id.Generate()
		if err != nil {
			http.Error(w, "failed to generate id", http.StatusInternalServerError)
			return
		}
		if err := store.Save(r.Context(), dropID, file, header.Size); err != nil {
			http.Error(w, "failed to save", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(map[string]string{"url": "/d/" + dropID})
	}
}
