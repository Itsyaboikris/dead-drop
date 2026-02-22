package storage

import (
	"bytes"
	"context"
	"io"
	"path/filepath"
	"testing"
	"time"
)

func TestSQLiteFSStore_SaveGetDeleteListExpired(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "test.db")
	store, err := NewSQLiteFSStore(dbPath, filepath.Join(dir, "files"), 24*time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	content := []byte("hello sqlite")
	id := "sid1"
	err = store.Save(ctx, id, bytes.NewReader(content), SaveMeta{
		Size:        int64(len(content)),
		Filename:    "doc.txt",
		ContentType: "text/plain",
	})
	if err != nil {
		t.Fatal(err)
	}

	rc, meta, err := store.Get(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	defer rc.Close()
	if meta.Size != int64(len(content)) {
		t.Errorf("size = %d, want %d", meta.Size, len(content))
	}
	if meta.Filename != "doc.txt" || meta.ContentType != "text/plain" {
		t.Errorf("meta = %+v", meta)
	}
	got, _ := io.ReadAll(rc)
	if !bytes.Equal(got, content) {
		t.Errorf("content = %q", got)
	}

	// ListExpired: none yet (just created)
	ids, err := store.ListExpired(ctx, time.Now().Add(-1*time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	if len(ids) != 0 {
		t.Errorf("ListExpired = %v, want []", ids)
	}

	err = store.Delete(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	_, _, err = store.Get(ctx, id)
	if err != ErrNotFound {
		t.Errorf("after Delete: %v", err)
	}
}
