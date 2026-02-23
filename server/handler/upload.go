// server/handler/upload.go
package handler

import (
	"encoding/json"
	"net/http"

	"github.com/itsyaboikris/DeadDrop/id"
	"github.com/itsyaboikris/DeadDrop/storage"
)

func Upload(store storage.Store, maxBytes int64) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		if err := r.ParseMultipartForm(maxBytes); err != nil {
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
		filename := SanitizeFilename(header.Filename)
		contentType := header.Header.Get("Content-Type")
		singleUse := r.FormValue("single_use") == "1" || r.FormValue("single_use") == "true"
		password := r.FormValue("password")
		meta := storage.SaveMeta{Size: header.Size, Filename: filename, ContentType: contentType, SingleUse: singleUse, Password: password}
		if err := store.Save(r.Context(), dropID, file, meta); err != nil {
			http.Error(w, "failed to save", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(map[string]string{"url": "/d/" + dropID})
	}
}
