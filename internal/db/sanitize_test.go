package db

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSanitizeTextStripsEscapes(t *testing.T) {
	in := "ok\x1b]52;c;evil\x07\x1b[31mred\x9b\n\tkeep"
	out := SanitizeText(in)
	if strings.ContainsRune(out, '\x1b') || strings.ContainsRune(out, '\x07') || strings.ContainsRune(out, '\x9b') {
		t.Fatalf("escapes remain: %q", out)
	}
	if !strings.Contains(out, "\n\tkeep") {
		t.Fatalf("newline/tab lost: %q", out)
	}
}

func TestImportSanitizesAndCaps(t *testing.T) {
	s := openTestStore(t)
	data := []byte(`{"version":1,"categories":[],"entries":[{"category":"x","command":"a\u001b]52;c;e\u0007b","description":"d\u001b[31m"}]}`)
	if _, err := s.ImportBytes(data, ""); err != nil {
		t.Fatal(err)
	}
	entries, err := s.Search("a", "", 0, 0)
	if err != nil || len(entries) != 1 {
		t.Fatalf("search: %v %d", err, len(entries))
	}
	if strings.ContainsRune(entries[0].Command+entries[0].Description, '\x1b') {
		t.Fatal("escape stored/rendered")
	}
	if _, err := s.ImportBytes(make([]byte, maxImportBytes+1), ""); err == nil {
		t.Fatal("oversized import accepted")
	}
}

func TestExportRefusesOverwriteAndSymlink(t *testing.T) {
	s := openTestStore(t)
	dir := t.TempDir()
	path := filepath.Join(dir, "out.json")
	if _, err := s.ExportToFile(path, ""); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ExportToFile(path, ""); err == nil {
		t.Fatal("overwrite accepted")
	}
	link := filepath.Join(dir, "link.json")
	if err := os.Symlink(filepath.Join(dir, "target.json"), link); err == nil {
		if _, err := s.ExportToFile(link, ""); err == nil {
			t.Fatal("symlink export accepted")
		}
	}
}
