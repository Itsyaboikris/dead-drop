package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/itsyaboikris/DeadDrop/storage"
)

type captureStore struct {
	lastID   string
	lastSize int64
}

func (c *captureStore) Save(ctx context.Context, id string, r io.Reader, size int64) error {
	c.lastID = id
	c.lastSize = size
	_, _ = io.Copy(io.Discard, r)
	return nil
}

func (c *captureStore) Get(ctx context.Context, id string) (io.ReadCloser, int64, error) {
	return nil, 0, storage.ErrNotFound
}

func (c *captureStore) Delete(ctx context.Context, id string) error { return nil }

func (c *captureStore) ListExpired(ctx context.Context, before time.Time) ([]string, error) {
	return nil, nil
}

func TestUpload_postWithFile(t *testing.T) {
	store := &captureStore{}
	handler := Upload(store, 10<<20)

	body := &bytes.Buffer{}
	w := multipart.NewWriter(body)
	part, _ := w.CreateFormFile("file", "test.txt")
	content := []byte("hello")
	part.Write(content)
	w.Close()

	req := httptest.NewRequest(http.MethodPost, "/upload", body)
	req.Header.Set("Content-Type", w.FormDataContentType())
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusCreated)
	}
	if store.lastID == "" {
		t.Error("store.Save was not called with an id")
	}
	if store.lastSize != int64(len(content)) {
		t.Errorf("store.Save size = %d, want %d", store.lastSize, len(content))
	}
	ct := rec.Header().Get("Content-Type")
	if !strings.Contains(ct, "application/json") {
		t.Errorf("Content-Type = %q, want application/json", ct)
	}
	var out struct {
		URL string `json:"url"`
	}
	if err := json.NewDecoder(rec.Body).Decode(&out); err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(out.URL, "/d/") {
		t.Errorf("url = %q, want prefix /d/", out.URL)
	}
	if out.URL != "/d/"+store.lastID {
		t.Errorf("url = %q, want /d/%s", out.URL, store.lastID)
	}
}

func TestUpload_methodNotAllowed(t *testing.T) {
	store := &captureStore{}
	handler := Upload(store, 10<<20)

	req := httptest.NewRequest(http.MethodGet, "/upload", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusMethodNotAllowed)
	}
}

func TestUpload_missingFile(t *testing.T) {
	store := &captureStore{}
	handler := Upload(store, 10<<20)

	body := &bytes.Buffer{}
	w := multipart.NewWriter(body)
	_ = w.WriteField("other", "value")
	w.Close()

	req := httptest.NewRequest(http.MethodPost, "/upload", body)
	req.Header.Set("Content-Type", w.FormDataContentType())
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusBadRequest)
	}
}
