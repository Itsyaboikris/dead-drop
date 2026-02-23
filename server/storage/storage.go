package storage

import (
	"context"
	"errors"
	"io"
	"time"
)

var ErrNotFound = errors.New("storage: not found")

// SaveMeta is passed to Save. Filename and ContentType are optional (used for download headers).
type SaveMeta struct {
	Size        int64
	Filename    string
	ContentType string
	SingleUse   bool // if true, file is deleted after first successful download
}

// GetMeta is returned from Get for response headers.
type GetMeta struct {
	Size        int64
	Filename    string
	ContentType string
	SingleUse   bool
}

type Store interface {
	Save(ctx context.Context, id string, r io.Reader, meta SaveMeta) error
	Get(ctx context.Context, id string) (io.ReadCloser, GetMeta, error)
	Delete(ctx context.Context, id string) error
	ListExpired(ctx context.Context, before time.Time) ([]string, error)
}
