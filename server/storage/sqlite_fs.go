package storage

import (
	"context"
	"database/sql"
	"io"
	"os"
	"path/filepath"
	"time"

	_ "modernc.org/sqlite"
)

const schema = `
CREATE TABLE IF NOT EXISTS drops (
	id TEXT PRIMARY KEY,
	filename TEXT NOT NULL,
	content_type TEXT,
	size INTEGER NOT NULL,
	expires_at TEXT NOT NULL,
	created_at TEXT NOT NULL,
	single_use INTEGER NOT NULL DEFAULT 0
);
CREATE INDEX IF NOT EXISTS idx_drops_expires_at ON drops(expires_at);
`

// SQLiteFSStore stores file bytes on the filesystem and metadata in SQLite.
// ListExpired uses the DB index for O(expired) instead of scanning all files.
type SQLiteFSStore struct {
	db   *sql.DB
	root string
	ttl  time.Duration
}

// NewSQLiteFSStore opens or creates the DB at dbPath, uses root for file bytes, and sets
// expires_at = now+ttl on each Save.
func NewSQLiteFSStore(dbPath, root string, ttl time.Duration) (*SQLiteFSStore, error) {
	if err := os.MkdirAll(root, 0755); err != nil {
		return nil, err
	}
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, err
	}
	if _, err := db.Exec(schema); err != nil {
		db.Close()
		return nil, err
	}
	// Migrate existing DBs: add single_use column if missing (ignore error if already exists)
	_, _ = db.Exec(`ALTER TABLE drops ADD COLUMN single_use INTEGER NOT NULL DEFAULT 0`)
	return &SQLiteFSStore{db: db, root: root, ttl: ttl}, nil
}

func (s *SQLiteFSStore) Save(ctx context.Context, id string, r io.Reader, meta SaveMeta) error {
	path := filepath.Join(s.root, id)
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	_, err = io.Copy(f, r)
	f.Close()
	if err != nil {
		os.Remove(path)
		return err
	}
	now := time.Now().UTC()
	expiresAt := now.Add(s.ttl)
	singleUse := 0
	if meta.SingleUse {
		singleUse = 1
	}
	_, err = s.db.ExecContext(ctx,
		`INSERT INTO drops (id, filename, content_type, size, expires_at, created_at, single_use) VALUES (?, ?, ?, ?, ?, ?, ?)`,
		id, meta.Filename, meta.ContentType, meta.Size, expiresAt.Format(time.RFC3339), now.Format(time.RFC3339), singleUse,
	)
	if err != nil {
		os.Remove(path)
		return err
	}
	return nil
}

func (s *SQLiteFSStore) Get(ctx context.Context, id string) (io.ReadCloser, GetMeta, error) {
	var filename, contentType string
	var size int64
	var singleUse int
	err := s.db.QueryRowContext(ctx, `SELECT filename, content_type, size, COALESCE(single_use, 0) FROM drops WHERE id = ?`, id).Scan(&filename, &contentType, &size, &singleUse)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, GetMeta{}, ErrNotFound
		}
		return nil, GetMeta{}, err
	}
	path := filepath.Join(s.root, id)
	f, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, GetMeta{}, ErrNotFound
		}
		return nil, GetMeta{}, err
	}
	return f, GetMeta{Size: size, Filename: filename, ContentType: contentType, SingleUse: singleUse == 1}, nil
}

func (s *SQLiteFSStore) Delete(ctx context.Context, id string) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM drops WHERE id = ?`, id)
	if err != nil {
		return err
	}
	path := filepath.Join(s.root, id)
	_ = os.Remove(path)
	return nil
}

func (s *SQLiteFSStore) ListExpired(ctx context.Context, before time.Time) ([]string, error) {
	beforeStr := before.UTC().Format(time.RFC3339)
	rows, err := s.db.QueryContext(ctx, `SELECT id FROM drops WHERE expires_at < ?`, beforeStr)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

func (s *SQLiteFSStore) Ping(ctx context.Context) error {
	return s.db.PingContext(ctx)
}

// Close closes the database connection.
func (s *SQLiteFSStore) Close() error {
	return s.db.Close()
}
