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
	lastMeta storage.SaveMeta
}

func (c *captureStore) Save(ctx context.Context, id string, r io.Reader, meta storage.SaveMeta) error {
	c.lastID = id
	c.lastMeta = meta
	_, _ = io.Copy(io.Discard, r)
	return nil
}

func (c *captureStore) Get(ctx context.Context, id string) (io.ReadCloser, storage.GetMeta, error) {
	return nil, storage.GetMeta{}, storage.ErrNotFound
}

func (c *captureStore) GetMetaOnly(ctx context.Context, id string) (storage.GetMeta, error) {
	return storage.GetMeta{}, storage.ErrNotFound
}

func (c *captureStore) VerifyPassword(ctx context.Context, id, password string) error {
	return storage.ErrNotFound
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
	if store.lastMeta.Size != int64(len(content)) {
		t.Errorf("store.Save size = %d, want %d", store.lastMeta.Size, len(content))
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
