package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestVersionDefaultsToDev(t *testing.T) {
	if version != "dev" {
		t.Fatalf("version = %q; want %q", version, "dev")
	}
}

func TestPrintVersion(t *testing.T) {
	origVersion := version
	defer func() { version = origVersion }()

	version = "v0.1.0"
	var buf bytes.Buffer

	printVersion(&buf)

	got := buf.String()
	if !strings.Contains(got, "sortvault version v0.1.0") {
		t.Fatalf("printVersion() = %q; want to contain %q", got, "sortvault version v0.1.0")
	}
}

// TestRemoveEmptyDirs tests that empty directories are removed bottom-up,
// stopping at sourceDir.
func TestRemoveEmptyDirs(t *testing.T) {
	tmpDir := t.TempDir()
	sourceDir := tmpDir

	// Create nested empty directories: src/Documents/Images/Empty
	emptyDir := filepath.Join(tmpDir, "Documents", "Images", "Empty")
	if err := os.MkdirAll(emptyDir, 0o755); err != nil {
		t.Fatal(err)
	}
	// Create a non-empty directory that should be kept
	keepDir := filepath.Join(tmpDir, "Keep", "Subdir")
	if err := os.MkdirAll(keepDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(keepDir, "file.txt"), []byte("data"), 0o644); err != nil {
		t.Fatal(err)
	}

	if err := removeEmptyDirs(sourceDir, sourceDir); err != nil {
		t.Fatalf("removeEmptyDirs returned error: %v", err)
	}

	// Empty dirs should be removed
	if _, err := os.Stat(emptyDir); err == nil {
		t.Errorf("expected %s to be removed", emptyDir)
	}
	parentEmpty := filepath.Join(tmpDir, "Documents", "Images")
	if _, err := os.Stat(parentEmpty); err == nil {
		t.Errorf("expected %s to be removed", parentEmpty)
	}
	parentEmpty2 := filepath.Join(tmpDir, "Documents")
	if _, err := os.Stat(parentEmpty2); err == nil {
		t.Errorf("expected %s to be removed", parentEmpty2)
	}

	// Non-empty dirs should be kept
	if _, err := os.Stat(keepDir); err != nil {
		t.Errorf("expected %s to be kept", keepDir)
	}
	if _, err := os.Stat(filepath.Join(keepDir, "file.txt")); err != nil {
		t.Errorf("expected %s to be kept", filepath.Join(keepDir, "file.txt"))
	}

	// sourceDir itself should never be removed
	if _, err := os.Stat(sourceDir); err != nil {
		t.Errorf("expected sourceDir %s to be kept", sourceDir)
	}
}
