// server/handler/download.go
package handler

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/itsyaboikris/DeadDrop/storage"
)

func Download(store storage.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		id := strings.TrimPrefix(r.URL.Path, "/d/")
		if id == "" || strings.ContainsAny(id, "/\\") {
			http.Error(w, "not found", http.StatusNotFound)
			return
		}

		rc, size, err := store.Get(r.Context(), id)
		if err != nil {
			if errors.Is(err, storage.ErrNotFound) {
				http.NotFound(w, r)
				return
			}
			http.Error(w, "error", http.StatusInternalServerError)
			return
		}
		defer rc.Close()

		w.Header().Set("Content-Disposition", "attachment")
		w.Header().Set("Content-Length", fmt.Sprint(size))
		io.Copy(w, rc)
	}
}
