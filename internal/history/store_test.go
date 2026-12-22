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

func newStore(t *testing.T) *Store {
	t.Helper()
	s, err := Open(filepath.Join(t.TempDir(), "data", "history.sqlite3"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	return s
}
func entries(t *testing.T, s *Store, q string) []Entry {
	t.Helper()
	e, err := s.Search(context.Background(), q, 100)
	if err != nil {
		t.Fatal(err)
	}
	return e
}
func TestAddPersistenceDuplicateAndExactText(t *testing.T) {
	s := newStore(t)
	ctx := context.Background()
	a := "  नमस्कार 👋\n"
	for _, x := range []string{a, "other", a} {
		if err := s.Add(ctx, x); err != nil {
			t.Fatal(err)
		}
	}
	got := entries(t, s, "")
	if len(got) != 2 || got[0].Text != a || got[1].Text != "other" {
		t.Fatalf("order/text: %#v", got)
	}
	path := s.Path()
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	again, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer again.Close()
	if got := entries(t, again, ""); len(got) != 2 || got[0].Text != a {
		t.Fatalf("persistence: %#v", got)
	}
}
func TestValidationAndAtomicRejection(t *testing.T) {
	s := newStore(t)
	ctx := context.Background()
	for _, x := range []string{"", "a\x00b", string([]byte{0xff}), strings.Repeat("é", MaxItemBytes/2+1)} {
		if !errors.Is(s.Add(ctx, x), ErrInvalidText) {
			t.Fatalf("accepted invalid %q", x)
		}
	}
	if got := entries(t, s, ""); len(got) != 0 {
		t.Fatal(got)
	}
	if err := s.Add(ctx, strings.Repeat("é", MaxItemBytes/2)); err != nil {
		t.Fatal(err)
	}
}
func TestEvictionByCountAndBytes(t *testing.T) {
	s := newStore(t)
	ctx := context.Background()
	for i := 0; i < MaxItems+5; i++ {
		if err := s.Add(ctx, string(rune(0x1000+i))); err != nil {
			t.Fatal(err)
		}
	}
	var count int
	if err := s.db.QueryRow(`SELECT count(*) FROM entries`).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != MaxItems {
		t.Fatal(count)
	}
	if len(entries(t, s, string(rune(0x1000)))) != 0 {
		t.Fatal("oldest retained")
	}
	if err := s.Clear(ctx); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 90; i++ {
		text := strings.Repeat(string(rune(0x2000+i)), MaxItemBytes/3)
		if err := s.Add(ctx, text); err != nil {
			t.Fatal(err)
		}
	}
	var total int
	if err := s.db.QueryRow(`SELECT coalesce(sum(byte_count),0) FROM entries`).Scan(&total); err != nil {
		t.Fatal(err)
	}
	if total > MaxPayloadBytes {
		t.Fatal(total)
	}
	if len(entries(t, s, "")) >= 90 {
		t.Fatal("byte eviction did not occur")
	}
}
func TestSearchEscapingAndClear(t *testing.T) {
	s := newStore(t)
	ctx := context.Background()
	for _, x := range []string{"100% done", "under_score", `back\slash`, "plain"} {
		if err := s.Add(ctx, x); err != nil {
			t.Fatal(err)
		}
	}
	for query, want := range map[string]string{"%": "100% done", "_": "under_score", `\`: `back\slash`, "PLAIN": "plain"} {
		got := entries(t, s, query)
		if len(got) != 1 || got[0].Text != want {
			t.Fatalf("%q: %#v", query, got)
		}
	}
	if _, err := s.Search(ctx, "", 101); err == nil {
		t.Fatal("unbounded search")
	}
	if err := s.Clear(ctx); err != nil {
		t.Fatal(err)
	}
	if len(entries(t, s, "")) != 0 {
		t.Fatal("clear")
	}
}
func TestSchemaAndCorruptionPreserved(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "db.sqlite3")
	db, err := sql.Open("sqlite3", path)
	if err != nil {
		t.Fatal(err)
	}
	db.Exec(`PRAGMA user_version=99`)
	db.Close()
	if _, err := Open(path); !errors.Is(err, ErrUnsupportedSchema) {
		t.Fatal(err)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatal(err)
	}
	bad := filepath.Join(dir, "bad.sqlite3")
	os.WriteFile(bad, []byte("not sqlite"), 0600)
	if _, err := Open(bad); err == nil {
		t.Fatal("accepted corrupt db")
	}
	data, _ := os.ReadFile(bad)
	if string(data) != "not sqlite" {
		t.Fatal("corrupt db overwritten")
	}
}
func TestPermissions(t *testing.T) {
	s := newStore(t)
	for _, path := range []string{s.Path(), filepath.Dir(s.Path())} {
		info, err := os.Stat(path)
		if err != nil {
			t.Fatal(err)
		}
		want := os.FileMode(0600)
		if info.IsDir() {
			want = 0700
		}
		if info.Mode().Perm() != want {
			t.Fatalf("%s: %o", path, info.Mode().Perm())
		}
	}
}
