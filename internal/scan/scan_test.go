package scan

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func mkFile(t *testing.T, dir, name string, size int64, modTime time.Time) File {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(strings.Repeat("x", int(size))), 0o644); err != nil {
		t.Fatal(err)
	}
	return File{Name: name, Path: path, Size: size, ModTime: modTime, IsDir: false}
}

func TestScan_TopLevelFilesOnly(t *testing.T) {
	dir := t.TempDir()

	// Normal files
	mkFile(t, dir, "a.txt", 10, time.Unix(100, 0))
	mkFile(t, dir, "b.pdf", 20, time.Unix(200, 0))

	// Subdirectory (should be skipped entirely - non-recursive)
	sub := filepath.Join(dir, "subdir")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	mkFile(t, sub, "inside.txt", 5, time.Unix(300, 0))

	// Hidden file (skipped)
	mkFile(t, dir, ".hidden", 7, time.Unix(400, 0))

	// .git (skipped)
	gitDir := filepath.Join(dir, ".git")
	if err := os.MkdirAll(gitDir, 0o755); err != nil {
		t.Fatal(err)
	}
	mkFile(t, gitDir, "config", 3, time.Unix(500, 0))

	// node_modules (skipped)
	nmDir := filepath.Join(dir, "node_modules")
	if err := os.MkdirAll(nmDir, 0o755); err != nil {
		t.Fatal(err)
	}
	mkFile(t, nmDir, "pkg.js", 4, time.Unix(600, 0))

	files, err := Scan(dir)
	if err != nil {
		t.Fatalf("Scan returned error: %v", err)
	}

	// Only a.txt and b.pdf expected
	if len(files) != 2 {
		t.Fatalf("expected 2 files, got %d: %+v", len(files), files)
	}
	if files[0].Name != "a.txt" || files[1].Name != "b.pdf" {
		t.Fatalf("expected sorted [a.txt, b.pdf], got %+v", files)
	}
}

func TestScan_SkipsSystemFolders(t *testing.T) {
	dir := t.TempDir()
	mkFile(t, dir, "keep.txt", 1, time.Unix(100, 0))

	for _, sys := range []string{"$Recycle.Bin", "System Volume Information"} {
		d := filepath.Join(dir, sys)
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
		mkFile(t, d, "junk.txt", 1, time.Unix(100, 0))
	}
	// pagefile.sys as a file
	mkFile(t, dir, "pagefile.sys", 1, time.Unix(100, 0))

	files, err := Scan(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(files) != 1 || files[0].Name != "keep.txt" {
		t.Fatalf("expected only keep.txt, got %+v", files)
	}
}

func TestScan_SkipsIncompleteDownloads(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{
		"movie.mp4.crdownload", "archive.zip.PART", "book.epub.partial",
		"browser.tmp", "image.png.download", "setup.exe.opdownload",
		"report.part.pdf", "finished.zip",
	} {
		mkFile(t, dir, name, 1, time.Unix(100, 0))
	}

	files, err := Scan(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(files) != 2 || files[0].Name != "finished.zip" || files[1].Name != "report.part.pdf" {
		t.Fatalf("expected only completed files, got %+v", files)
	}
}

func TestScan_SortedByName(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"z.txt", "a.txt", "m.txt"} {
		mkFile(t, dir, name, 1, time.Unix(100, 0))
	}
	files, err := Scan(dir)
	if err != nil {
		t.Fatal(err)
	}
	names := []string{files[0].Name, files[1].Name, files[2].Name}
	expected := []string{"a.txt", "m.txt", "z.txt"}
	for i := range expected {
		if names[i] != expected[i] {
			t.Fatalf("expected %v, got %v", expected, names)
		}
	}
}

func TestScan_SymlinkSkipped(t *testing.T) {
	dir := t.TempDir()
	mkFile(t, dir, "normal.txt", 1, time.Unix(100, 0))

	// symlink pointing at normal.txt must be skipped
	link := filepath.Join(dir, "link.txt")
	target := filepath.Join(dir, "normal.txt")
	if err := os.Symlink(target, link); err != nil {
		t.Skipf("symlinks not supported: %v", err)
	}

	files, err := Scan(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(files) != 1 || files[0].Name != "normal.txt" {
		t.Fatalf("expected symlink skipped, got %+v", files)
	}
}
