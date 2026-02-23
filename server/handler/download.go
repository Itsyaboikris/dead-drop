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

		rc, meta, err := store.Get(r.Context(), id)
		if err != nil {
			if errors.Is(err, storage.ErrNotFound) {
				http.NotFound(w, r)
				return
			}
			http.Error(w, "error", http.StatusInternalServerError)
			return
		}
		defer rc.Close()

		disposition := "attachment"
		if meta.Filename != "" {
			disposition = `attachment; filename="` + sanitizeFilenameForHeader(meta.Filename) + `"`
		}
		w.Header().Set("Content-Disposition", disposition)
		w.Header().Set("Content-Length", fmt.Sprint(meta.Size))
		if meta.ContentType != "" {
			w.Header().Set("Content-Type", meta.ContentType)
		}
		io.Copy(w, rc)
		if meta.SingleUse {
			store.Delete(r.Context(), id)
		}
	}
}

func writeNotFound(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusNotFound)
	w.Write([]byte(notFoundHTML))
}

// sanitizeFilenameForHeader escapes " and \ for use in Content-Disposition filename="..."
func sanitizeFilenameForHeader(s string) string {
	return strings.NewReplacer(`\`, `\\`, `"`, `\"`).Replace(s)
}
