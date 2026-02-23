package storage

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"time"
)

type FSStore struct {
	root string
}

func NewFSStore(root string) (*FSStore, error) {
	if err := os.MkdirAll(root, 0755); err != nil {
		return nil, err
	}
	return &FSStore{root: root}, nil
}

func (s *FSStore) Save(ctx context.Context, id string, r io.Reader, meta SaveMeta) error {
	path := filepath.Join(s.root, id)
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = io.Copy(f, r)
	return err
}

func (s *FSStore) Get(ctx context.Context, id string) (io.ReadCloser, GetMeta, error) {
	path := filepath.Join(s.root, id)
	info, err := os.Stat(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, GetMeta{}, ErrNotFound
		}
		return nil, GetMeta{}, err
	}
	if info.IsDir() {
		return nil, GetMeta{}, ErrNotFound
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, GetMeta{}, err
	}
	return f, GetMeta{Size: info.Size()}, nil
}

func (s *FSStore) GetMetaOnly(ctx context.Context, id string) (GetMeta, error) {
	path := filepath.Join(s.root, id)
	info, err := os.Stat(path)
	if err != nil {
		if os.IsNotExist(err) {
			return GetMeta{}, ErrNotFound
		}
		return GetMeta{}, err
	}
	if info.IsDir() {
		return GetMeta{}, ErrNotFound
	}
	return GetMeta{Size: info.Size()}, nil
}

func (s *FSStore) VerifyPassword(ctx context.Context, id, password string) error {
	return ErrNotFound
}

func (s *FSStore) Delete(ctx context.Context, id string) error {
	path := filepath.Join(s.root, id)
	err := os.Remove(path)
	if err != nil && os.IsNotExist(err) {
		return nil
	}
	return err
}

func (s *FSStore) ListExpired(ctx context.Context, before time.Time) ([]string, error) {
	entries, err := os.ReadDir(s.root)
	if err != nil {
		return nil, err
	}
	var ids []string
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		info, err := e.Info()
		if err != nil {
			continue
		}
		if info.ModTime().Before(before) {
			ids = append(ids, e.Name())
		}
	}
	return ids, nil
}