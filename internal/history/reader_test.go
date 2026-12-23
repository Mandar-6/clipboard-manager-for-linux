package history

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestReadOnlyPreviewsAndExactText(t *testing.T) {
	path := filepath.Join(t.TempDir(), "history.sqlite3")
	if _, err := OpenReadOnly(path); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("missing database: %v", err)
	}
	if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("reader created the database")
	}
	store, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	ctx := context.Background()
	full := "  नमस्कार 👋\n" + strings.Repeat("界", PreviewRunes) + "\tend  "
	for _, text := range []string{"literal_%", full} {
		if err := store.Add(ctx, text); err != nil {
			t.Fatal(err)
		}
	}
	reader, err := OpenReadOnly(path)
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()
	items, err := reader.SearchPreviews(ctx, "")
	if err != nil || len(items) != 2 || !items[0].Truncated || len([]rune(items[0].Text)) != PreviewRunes {
		t.Fatalf("previews: %v, %v", items, err)
	}
	got, err := reader.Text(ctx, items[0].ID)
	if err != nil || got != full {
		t.Fatalf("exact text mismatch: %q, %v", got, err)
	}
	items, err = reader.SearchPreviews(ctx, "_%")
	if err != nil || len(items) != 1 || items[0].Text != "literal_%" {
		t.Fatalf("literal search: %v, %v", items, err)
	}
	if _, err := reader.Text(ctx, -1); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("missing row: %v", err)
	}
}

func TestReadOnlyRejectsUnsupportedSchema(t *testing.T) {
	path := filepath.Join(t.TempDir(), "history.sqlite3")
	store, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	store.Close()
	db, err := sql.Open("sqlite3", path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`PRAGMA user_version = 42`); err != nil {
		t.Fatal(err)
	}
	db.Close()
	if _, err := OpenReadOnly(path); !errors.Is(err, ErrUnsupportedSchema) {
		t.Fatalf("schema error: %v", err)
	}
}
