package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/itsyaboikris/DeadDrop/storage"
)

func TestDownload_getExisting(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	store, err := storage.NewFSStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	id := "abc123"
	content := []byte("file content")
	if err := store.Save(ctx, id, bytes.NewReader(content), storage.SaveMeta{Size: int64(len(content))}); err != nil {
		t.Fatal(err)
	}

	handler := Download(store)
	req := httptest.NewRequest(http.MethodGet, "/d/"+id, nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if rec.Header().Get("Content-Disposition") != "attachment" {
		t.Errorf("Content-Disposition = %q, want attachment", rec.Header().Get("Content-Disposition"))
	}
	if rec.Header().Get("Content-Length") != "12" {
		t.Errorf("Content-Length = %q, want 12", rec.Header().Get("Content-Length"))
	}
	body, _ := io.ReadAll(rec.Body)
	if !bytes.Equal(body, content) {
		t.Errorf("body = %q, want %q", body, content)
	}
}

func TestDownload_notFound(t *testing.T) {
	dir := t.TempDir()
	store, _ := storage.NewFSStore(dir)
	handler := Download(store)

	req := httptest.NewRequest(http.MethodGet, "/d/nonexistent", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusNotFound)
	}
}

func TestDownload_emptyID(t *testing.T) {
	dir := t.TempDir()
	store, _ := storage.NewFSStore(dir)
	handler := Download(store)

	req := httptest.NewRequest(http.MethodGet, "/d/", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusNotFound)
	}
}

func TestDownload_pathTraversal(t *testing.T) {
	dir := t.TempDir()
	store, _ := storage.NewFSStore(dir)
	handler := Download(store)

	for _, path := range []string{"/d/../etc/passwd", "/d/foo/bar"} {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusNotFound {
			t.Errorf("path %q: status = %d, want %d", path, rec.Code, http.StatusNotFound)
		}
	}
}

func TestDownload_methodNotAllowed(t *testing.T) {
	dir := t.TempDir()
	store, _ := storage.NewFSStore(dir)
	handler := Download(store)
	req := httptest.NewRequest(http.MethodPut, "/d/abc", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusMethodNotAllowed)
	}
}

func TestDownload_postNotFound(t *testing.T) {
	dir := t.TempDir()
	store, _ := storage.NewFSStore(dir)
	handler := Download(store)

	form := url.Values{}
	form.Set("password", "any")
	req := httptest.NewRequest(http.MethodPost, "/d/nonexistent", bytes.NewReader([]byte(form.Encode())))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusNotFound)
	}
}

func TestDownload_backslashInID(t *testing.T) {
	dir := t.TempDir()
	store, _ := storage.NewFSStore(dir)
	handler := Download(store)

	req := httptest.NewRequest(http.MethodGet, "/d/foo\\bar", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusNotFound)
	}
}

func TestDownload_getMeta(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	store, err := storage.NewFSStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	id := "meta123"
	content := []byte("x")
	if err := store.Save(ctx, id, bytes.NewReader(content), storage.SaveMeta{Size: 1, Filename: "doc.txt"}); err != nil {
		t.Fatal(err)
	}

	handler := Download(store)
	req := httptest.NewRequest(http.MethodGet, "/d/"+id+"/meta", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	var out struct {
		Filename          string `json:"filename"`
		Size              int64  `json:"size"`
		PasswordRequired  bool   `json:"password_required"`
	}
	if err := json.NewDecoder(rec.Body).Decode(&out); err != nil {
		t.Fatal(err)
	}
	if out.Size != 1 {
		t.Errorf("meta size = %d, want 1", out.Size)
	}
	// FSStore does not persist Filename; sqlite_fs would return doc.txt
	if out.Filename != "" && out.Filename != "doc.txt" {
		t.Errorf("meta filename = %q", out.Filename)
	}
}

func TestDownload_getMetaNotFound(t *testing.T) {
	dir := t.TempDir()
	store, _ := storage.NewFSStore(dir)
	handler := Download(store)
	req := httptest.NewRequest(http.MethodGet, "/d/nonexistent/meta", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusNotFound)
	}
}
