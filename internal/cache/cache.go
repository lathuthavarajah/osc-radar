// Package cache stores GitHub responses with their ETags so repeat scans can
// make conditional requests.
package cache

import (
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	_ "modernc.org/sqlite"
)

const schema = `
CREATE TABLE IF NOT EXISTS responses (
	url        TEXT PRIMARY KEY,
	etag       TEXT NOT NULL,
	body       BLOB NOT NULL,
	fetched_at INTEGER NOT NULL
)`

// Store is an ETag-keyed response cache backed by SQLite.
type Store struct {
	db *sql.DB
}

// DefaultPath returns the cache file under the user's cache directory.
func DefaultPath() (string, error) {
	dir, err := os.UserCacheDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "osc-radar", "cache.db"), nil
}

// Open opens or creates the cache at path.
func Open(path string) (*Store, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, err
	}
	// WAL lets the fetch workers read while one of them writes.
	db, err := sql.Open("sqlite", "file:"+path+"?_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)")
	if err != nil {
		return nil, err
	}
	if _, err := db.Exec(schema); err != nil {
		db.Close()
		return nil, fmt.Errorf("cache: create schema: %w", err)
	}
	return &Store{db: db}, nil
}

// Close closes the underlying database.
func (s *Store) Close() error { return s.db.Close() }

// Get returns the cached ETag and body for url.
func (s *Store) Get(url string) (etag string, body []byte, ok bool, err error) {
	err = s.db.QueryRow(`SELECT etag, body FROM responses WHERE url = ?`, url).Scan(&etag, &body)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil, false, nil
	}
	if err != nil {
		return "", nil, false, err
	}
	return etag, body, true, nil
}

// Put stores body under url, replacing any earlier entry.
func (s *Store) Put(url, etag string, body []byte) error {
	_, err := s.db.Exec(`
		INSERT INTO responses (url, etag, body, fetched_at) VALUES (?, ?, ?, ?)
		ON CONFLICT(url) DO UPDATE SET etag = excluded.etag, body = excluded.body, fetched_at = excluded.fetched_at`,
		url, etag, body, time.Now().Unix())
	return err
}
