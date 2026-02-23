// server/handler/download.go
package handler

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/itsyaboikris/DeadDrop/storage"
)

func Download(store storage.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		path := strings.TrimPrefix(r.URL.Path, "/d/")
		if path == "" {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "not_found"})
			return
		}
		id, metaPath := path, ""
		if idx := strings.Index(path, "/"); idx != -1 {
			id = path[:idx]
			metaPath = path[idx:]
		}
		if id == "" || strings.ContainsAny(id, "/\\") {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "not_found"})
			return
		}

		// GET /d/:id/meta → return metadata JSON (for frontend to decide UI)
		if r.Method == http.MethodGet && metaPath == "/meta" {
			meta, err := store.GetMetaOnly(r.Context(), id)
			if err != nil {
				if errors.Is(err, storage.ErrNotFound) {
					writeJSON(w, http.StatusNotFound, map[string]string{"error": "not_found"})
					return
				}
				http.Error(w, "error", http.StatusInternalServerError)
				return
			}
			writeJSON(w, http.StatusOK, map[string]interface{}{
				"filename":          meta.Filename,
				"size":              meta.Size,
				"password_required": meta.PasswordRequired,
			})
			return
		}
		if metaPath != "" {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "not_found"})
			return
		}

		switch r.Method {
		case http.MethodGet:
			meta, err := store.GetMetaOnly(r.Context(), id)
			if err != nil {
				if errors.Is(err, storage.ErrNotFound) {
					writeJSON(w, http.StatusNotFound, map[string]string{"error": "not_found"})
					return
				}
				http.Error(w, "error", http.StatusInternalServerError)
				return
			}
			if meta.PasswordRequired {
				writeJSON(w, http.StatusUnauthorized, map[string]bool{"password_required": true})
				return
			}
			streamFile(w, r, store, id)
			return

		case http.MethodPost:
			if err := r.ParseForm(); err != nil {
				writeJSON(w, http.StatusBadRequest, map[string]string{"error": "bad_request"})
				return
			}
			password := r.FormValue("password")
			meta, err := store.GetMetaOnly(r.Context(), id)
			if err != nil {
				if errors.Is(err, storage.ErrNotFound) {
					writeJSON(w, http.StatusNotFound, map[string]string{"error": "not_found"})
					return
				}
				http.Error(w, "error", http.StatusInternalServerError)
				return
			}
			if !meta.PasswordRequired {
				streamFile(w, r, store, id)
				return
			}
			if err := store.VerifyPassword(r.Context(), id, password); err != nil {
				if errors.Is(err, storage.ErrWrongPassword) {
					writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "wrong_password"})
					return
				}
				if errors.Is(err, storage.ErrNotFound) {
					writeJSON(w, http.StatusNotFound, map[string]string{"error": "not_found"})
					return
				}
				http.Error(w, "error", http.StatusInternalServerError)
				return
			}
			streamFile(w, r, store, id)
			return

		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
	}
}

func streamFile(w http.ResponseWriter, r *http.Request, store storage.Store, id string) {
	rc, meta, err := store.Get(r.Context(), id)
	if err != nil {
		if errors.Is(err, storage.ErrNotFound) {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "not_found"})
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

func writeJSON(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

// sanitizeFilenameForHeader escapes " and \ for use in Content-Disposition filename="..."
func sanitizeFilenameForHeader(s string) string {
	return strings.NewReplacer(`\`, `\\`, `"`, `\"`).Replace(s)
}
