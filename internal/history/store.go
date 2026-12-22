package history

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode/utf8"

	_ "github.com/mattn/go-sqlite3"
)

const MaxItems = 500
const MaxItemBytes = 256 * 1024
const MaxPayloadBytes = 20 * 1024 * 1024
const SchemaVersion = 1

var ErrInvalidText = errors.New("text must be nonempty UTF-8 without NUL and at most 256 KiB")
var ErrUnsupportedSchema = errors.New("unsupported database schema version")
var ErrCorrupt = errors.New("database integrity check failed")

type Entry struct {
	ID        int64
	Text      string
	CreatedAt int64
}
type Store struct {
	db   *sql.DB
	path string
}

func DefaultPath() (string, error) {
	base := os.Getenv("XDG_DATA_HOME")
	if base == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		base = filepath.Join(home, ".local", "share")
	}
	if !filepath.IsAbs(base) {
		return "", errors.New("XDG_DATA_HOME must be absolute")
	}
	return filepath.Join(base, "clipboard-manager", "history.sqlite3"), nil
}

func Open(path string) (*Store, error) {
	if !filepath.IsAbs(path) {
		return nil, errors.New("database path must be absolute")
	}
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return nil, err
	}
	if err := os.Chmod(dir, 0700); err != nil {
		return nil, err
	}
	if info, err := os.Lstat(path); err == nil {
		if !info.Mode().IsRegular() {
			return nil, errors.New("database path is not a regular file")
		}
	} else if !os.IsNotExist(err) {
		return nil, err
	}
	file, err := os.OpenFile(path, os.O_RDWR|os.O_CREATE, 0600)
	if err != nil {
		return nil, err
	}
	if err := file.Close(); err != nil {
		return nil, err
	}
	u := &url.URL{Scheme: "file", Path: path}
	q := u.Query()
	q.Set("_busy_timeout", "5000")
	q.Set("_journal_mode", "WAL")
	q.Set("_foreign_keys", "on")
	u.RawQuery = q.Encode()
	db, err := sql.Open("sqlite3", u.String())
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	fail := func(err error) (*Store, error) { db.Close(); return nil, err }
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	var integrity string
	if err := db.QueryRowContext(ctx, "PRAGMA quick_check").Scan(&integrity); err != nil {
		return fail(err)
	}
	if integrity != "ok" {
		return fail(fmt.Errorf("%w: %s", ErrCorrupt, integrity))
	}
	var version int
	if err := db.QueryRowContext(ctx, "PRAGMA user_version").Scan(&version); err != nil {
		return fail(err)
	}
	if version != 0 && version != SchemaVersion {
		return fail(fmt.Errorf("%w: %d", ErrUnsupportedSchema, version))
	}
	if version == 0 {
		tx, err := db.BeginTx(ctx, nil)
		if err != nil {
			return fail(err)
		}
		defer tx.Rollback()
		for _, stmt := range []string{
			`CREATE TABLE IF NOT EXISTS entries (id INTEGER PRIMARY KEY AUTOINCREMENT, text TEXT NOT NULL UNIQUE, byte_count INTEGER NOT NULL, created_at INTEGER NOT NULL)`,
			`CREATE INDEX IF NOT EXISTS entries_recent ON entries(id DESC)`,
			`PRAGMA user_version = 1`,
		} {
			if _, err = tx.ExecContext(ctx, stmt); err != nil {
				return fail(err)
			}
		}
		if err = tx.Commit(); err != nil {
			return fail(err)
		}
	}
	if err := os.Chmod(path, 0600); err != nil {
		return fail(err)
	}
	return &Store{db: db, path: path}, nil
}
func (s *Store) Close() error { return s.db.Close() }
func (s *Store) Path() string { return s.path }
func Valid(text string) bool {
	return text != "" && len(text) <= MaxItemBytes && utf8.ValidString(text) && !strings.ContainsRune(text, 0)
}

func (s *Store) Add(ctx context.Context, text string) error {
	if !Valid(text) {
		return ErrInvalidText
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err = tx.ExecContext(ctx, `DELETE FROM entries WHERE text = ?`, text); err != nil {
		return err
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO entries(text,byte_count,created_at) VALUES(?,?,?)`, text, len(text), time.Now().UnixMilli()); err != nil {
		return err
	}
	for {
		var count, total int
		if err = tx.QueryRowContext(ctx, `SELECT count(*), coalesce(sum(byte_count),0) FROM entries`).Scan(&count, &total); err != nil {
			return err
		}
		if count <= MaxItems && total <= MaxPayloadBytes {
			break
		}
		if _, err = tx.ExecContext(ctx, `DELETE FROM entries WHERE id = (SELECT id FROM entries ORDER BY id ASC LIMIT 1)`); err != nil {
			return err
		}
	}
	return tx.Commit()
}
func (s *Store) Clear(ctx context.Context) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM entries`)
	return err
}
func (s *Store) Search(ctx context.Context, query string, limit int) ([]Entry, error) {
	if limit < 1 || limit > 100 {
		return nil, errors.New("limit must be between 1 and 100")
	}
	if len(query) > MaxItemBytes {
		return nil, errors.New("query too long")
	}
	pattern := "%" + strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(query) + "%"
	rows, err := s.db.QueryContext(ctx, `SELECT id,text,created_at FROM entries WHERE text LIKE ? ESCAPE '\' ORDER BY id DESC LIMIT ?`, pattern, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := make([]Entry, 0)
	for rows.Next() {
		var e Entry
		if err = rows.Scan(&e.ID, &e.Text, &e.CreatedAt); err != nil {
			return nil, err
		}
		result = append(result, e)
	}
	return result, rows.Err()
}
