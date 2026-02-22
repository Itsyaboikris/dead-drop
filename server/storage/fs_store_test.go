package storage

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestFSStore_SaveGet(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	store, err := NewFSStore(dir)
	if err != nil {
		t.Fatal(err)
	}

	content := []byte("hello world")
	id := "test-id"
	err = store.Save(ctx, id, strings.NewReader(string(content)), SaveMeta{Size: int64(len(content))})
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
	got, _ := io.ReadAll(rc)
	if string(got) != string(content) {
		t.Errorf("content = %q, want %q", got, content)
	}
}

func TestFSStore_GetNotFound(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	store, _ := NewFSStore(dir)

	_, _, err := store.Get(ctx, "nonexistent")
	if err != ErrNotFound {
		t.Errorf("Get = %v, want ErrNotFound", err)
	}
}

func TestFSStore_Delete(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	store, _ := NewFSStore(dir)
	id := "to-delete"
	_ = store.Save(ctx, id, strings.NewReader("x"), SaveMeta{Size: 1})

	err := store.Delete(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	_, _, err = store.Get(ctx, id)
	if err != ErrNotFound {
		t.Errorf("after Delete, Get = %v, want ErrNotFound", err)
	}
}

func TestFSStore_ListExpired(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	store, _ := NewFSStore(dir)

	oldID := "old"
	newID := "new"
	_ = store.Save(ctx, oldID, strings.NewReader("old"), SaveMeta{Size: 3})
	_ = store.Save(ctx, newID, strings.NewReader("new"), SaveMeta{Size: 3})

	oldPath := filepath.Join(dir, oldID)
	past := time.Now().Add(-25 * time.Hour)
	if err := os.Chtimes(oldPath, past, past); err != nil {
		t.Fatal(err)
	}

	ids, err := store.ListExpired(ctx, time.Now().Add(-24*time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	if len(ids) != 1 || ids[0] != oldID {
		t.Errorf("ListExpired = %v, want [%q]", ids, oldID)
	}
}
