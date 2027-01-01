package rename

import (
	"os"
	"path/filepath"
	"testing"
)

func TestUniqueName_NoClash(t *testing.T) {
	dir := t.TempDir()
	got := UniqueName(dir, "report.pdf")
	if got != "report.pdf" {
		t.Fatalf("expected 'report.pdf', got %q", got)
	}
}

func TestUniqueName_OneClash(t *testing.T) {
	dir := t.TempDir()
	// Create report.pdf
	if err := os.WriteFile(filepath.Join(dir, "report.pdf"), []byte("a"), 0o644); err != nil {
		t.Fatal(err)
	}
	got := UniqueName(dir, "report.pdf")
	if got != "report (1).pdf" {
		t.Fatalf("expected 'report (1).pdf', got %q", got)
	}
}

func TestUniqueName_MultipleClashes(t *testing.T) {
	dir := t.TempDir()
	for _, n := range []string{"photo.jpg", "photo (1).jpg", "photo (2).jpg"} {
		if err := os.WriteFile(filepath.Join(dir, n), []byte("a"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	got := UniqueName(dir, "photo.jpg")
	if got != "photo (3).jpg" {
		t.Fatalf("expected 'photo (3).jpg', got %q", got)
	}
}

func TestUniqueName_ExtensionWithMultipleDots(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "archive.tar.gz"), []byte("a"), 0o644); err != nil {
		t.Fatal(err)
	}
	got := UniqueName(dir, "archive.tar.gz")
	if got != "archive.tar (1).gz" {
		t.Fatalf("expected 'archive.tar (1).gz', got %q", got)
	}
}

func TestUniqueName_ReturnedPathDoesNotExist(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "notes.txt"), []byte("a"), 0o644); err != nil {
		t.Fatal(err)
	}
	got := UniqueName(dir, "notes.txt")
	full := filepath.Join(dir, got)
	if _, err := os.Stat(full); err == nil {
		t.Fatalf("returned name %q already exists", got)
	}
}
