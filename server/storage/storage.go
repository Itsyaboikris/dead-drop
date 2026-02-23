package storage

import (
	"context"
	"errors"
	"io"
	"time"
)

var (
	ErrNotFound     = errors.New("storage: not found")
	ErrWrongPassword = errors.New("storage: wrong password")
)

// SaveMeta is passed to Save. Filename and ContentType are optional (used for download headers).
type SaveMeta struct {
	Size        int64
	Filename    string
	ContentType string
	SingleUse   bool   // if true, file is deleted after first successful download
	Password    string // if non-empty, drop is password-protected (stored as bcrypt hash)
}

// GetMeta is returned from Get for response headers.
type GetMeta struct {
	Size             int64
	Filename         string
	ContentType      string
	SingleUse        bool
	PasswordRequired bool
}

type Store interface {
	Save(ctx context.Context, id string, r io.Reader, meta SaveMeta) error
	Get(ctx context.Context, id string) (io.ReadCloser, GetMeta, error)
	GetMetaOnly(ctx context.Context, id string) (GetMeta, error)
	VerifyPassword(ctx context.Context, id, password string) error
	Delete(ctx context.Context, id string) error
	ListExpired(ctx context.Context, before time.Time) ([]string, error)
}
