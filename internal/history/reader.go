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
)

const PreviewRunes = 160
const PickerLimit = 50

type Preview struct {
	ID        int64
	Text      string
	Truncated bool
}

type Reader struct{ db *sql.DB }

// OpenReadOnly never creates or migrates the history database. The service is
// the only writer; the picker uses this connection for bounded reads.
func OpenReadOnly(path string) (*Reader, error) {
	if !filepath.IsAbs(path) {
		return nil, errors.New("database path must be absolute")
	}
	info, err := os.Lstat(path)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, errors.New("database path is not a regular file")
	}
	u := &url.URL{Scheme: "file", Path: path}
	q := u.Query()
	q.Set("mode", "ro")
	q.Set("_busy_timeout", "2000")
	u.RawQuery = q.Encode()
	db, err := sql.Open("sqlite3", u.String())
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	var version int
	if err := db.QueryRow(`PRAGMA user_version`).Scan(&version); err != nil {
		db.Close()
		return nil, err
	}
	if version != SchemaVersion {
		db.Close()
		return nil, fmt.Errorf("%w: %d", ErrUnsupportedSchema, version)
	}
	return &Reader{db: db}, nil
}

func (r *Reader) Close() error { return r.db.Close() }

func (r *Reader) SearchPreviews(ctx context.Context, query string) ([]Preview, error) {
	if len(query) > MaxItemBytes {
		return nil, errors.New("query too long")
	}
	rows, err := r.db.QueryContext(ctx, `SELECT id, substr(text, 1, ?), length(text) > ?
		FROM entries WHERE text LIKE ? ESCAPE '\' ORDER BY id DESC LIMIT ?`,
		PreviewRunes, PreviewRunes, likePattern(query), PickerLimit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := make([]Preview, 0)
	for rows.Next() {
		var item Preview
		if err := rows.Scan(&item.ID, &item.Text, &item.Truncated); err != nil {
			return nil, err
		}
		result = append(result, item)
	}
	return result, rows.Err()
}

func (r *Reader) Text(ctx context.Context, id int64) (string, error) {
	var text string
	err := r.db.QueryRowContext(ctx, `SELECT text FROM entries WHERE id = ?`, id).Scan(&text)
	return text, err
}

func likePattern(query string) string {
	return "%" + strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(query) + "%"
}
