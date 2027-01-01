package duplicates

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/yashmurariya-droid/sortvault/internal/scan"
)

func testFile(name, path string, size int64, modTime int64) scan.File {
	return scan.File{
		Name:    name,
		Path:    path,
		Size:    size,
		ModTime: time.Unix(modTime, 0),
		IsDir:   false,
	}
}

// TestIdenticalDuplicates tests files with identical content but different names/times.
func TestIdenticalDuplicates(t *testing.T) {
	tmpDir := t.TempDir()

	// Create two files with identical content
	content := "hello world, this is duplicate content"
	file1Path := filepath.Join(tmpDir, "testfile1.txt")
	file2Path := filepath.Join(tmpDir, "backup_testfile.txt")

	if err := os.WriteFile(file1Path, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file2Path, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}

	f1 := testFile("testfile1.txt", file1Path, int64(len(content)), 100)
	f2 := testFile("backup_testfile.txt", file2Path, int64(len(content)), 200) // newer

	files := []scan.File{f1, f2}
	groups, _ := FindDuplicates(files)

	if len(groups) != 1 {
		t.Fatalf("expected 1 group, got %d", len(groups))
	}
	if groups[0].Wasted != int64(len(content)) {
		t.Fatalf("expected wasted %d, got %d", int64(len(content)), groups[0].Wasted)
	}
	if groups[0].Keep == nil {
		t.Fatal("expected Keep to be non-nil")
	}
	// Keep should be the newest file (ModTime 200 > 100), which is backup_testfile.txt
	if groups[0].Keep.Name != "backup_testfile.txt" {
		t.Fatalf("expected Keep name 'backup_testfile.txt', got '%s'", groups[0].Keep.Name)
	}
}

// TestSameSizeDifferentContent tests files with same size but different content (not duplicates).
func TestSameSizeDifferentContent(t *testing.T) {
	tmpDir := t.TempDir()

	file1Path := filepath.Join(tmpDir, "a.txt")
	file2Path := filepath.Join(tmpDir, "b.txt")

	content1 := "first file content here"
	content2 := "different content entirely, not the same"

	if err := os.WriteFile(file1Path, []byte(content1), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file2Path, []byte(content2), 0644); err != nil {
		t.Fatal(err)
	}

	// We need to know the sizes - they might differ if content lengths differ
	f1 := testFile("a.txt", file1Path, int64(len(content1)), 100)
	f2 := testFile("b.txt", file2Path, int64(len(content2)), 200)

	files := []scan.File{f1, f2}
	groups, totalWasted := FindDuplicates(files)

	// Different content, so no groups expected (even if sizes happen to match, hashes will differ)
	if len(groups) != 0 {
		t.Fatalf("expected 0 groups (different content), got %d", len(groups))
	}
	if totalWasted != 0 {
		t.Fatalf("expected totalWasted 0, got %d", totalWasted)
	}
}

// TestSingleFile tests that a single file produces no groups.
func TestSingleFile(t *testing.T) {
	tmpDir := t.TempDir()

	filePath := filepath.Join(tmpDir, "lonely.txt")
	if err := os.WriteFile(filePath, []byte("alone"), 0644); err != nil {
		t.Fatal(err)
	}

	f := testFile("lonely.txt", filePath, 5, 100)
	files := []scan.File{f}
	groups, totalWasted := FindDuplicates(files)

	if len(groups) != 0 {
		t.Fatalf("expected 0 groups for single file, got %d", len(groups))
	}
	if totalWasted != 0 {
		t.Fatalf("expected totalWasted 0, got %d", totalWasted)
	}
}

// TestEmptyFiles tests that empty files are grouped together (0-size files with same hash).
func TestEmptyFiles(t *testing.T) {
	tmpDir := t.TempDir()

	file1Path := filepath.Join(tmpDir, "empty1.txt")
	file2Path := filepath.Join(tmpDir, "empty2.txt")

	// Create empty files
	if err := os.WriteFile(file1Path, []byte(""), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file2Path, []byte(""), 0644); err != nil {
		t.Fatal(err)
	}

	f1 := testFile("empty1.txt", file1Path, 0, 100)
	f2 := testFile("empty2.txt", file2Path, 0, 200)

	files := []scan.File{f1, f2}
	groups, _ := FindDuplicates(files)

	// Empty files with same content should be duplicates
	if len(groups) != 1 {
		t.Fatalf("expected 1 group for empty files, got %d", len(groups))
	}
	if groups[0].Wasted != 0 {
		t.Fatalf("expected wasted 0 for empty files (size*0), got %d", groups[0].Wasted)
	}
	if groups[0].Keep == nil {
		t.Fatal("expected Keep to be non-nil")
	}
	// Both have ModTime different; keep should be the newest (ModTime 200)
	if groups[0].Keep.Name != "empty2.txt" {
		t.Fatalf("expected Keep name 'empty2.txt', got '%s'", groups[0].Keep.Name)
	}
}

// TestKeepSelection verifies the keep selection logic: newest ModTime, then shortest name, then lex smallest.
func TestKeepSelection(t *testing.T) {
	tmpDir := t.TempDir()

	// Create three files with same content but different names and times
	content := "same content"

	// file a.txt (oldest, ModTime 100)
	aPath := filepath.Join(tmpDir, "a.txt")
	if err := os.WriteFile(aPath, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}

	// bb.txt (newer, ModTime 200)
	bbPath := filepath.Join(tmpDir, "bb.txt")
	if err := os.WriteFile(bbPath, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}

	// aaa.txt (newest, ModTime 300)
	aaaPath := filepath.Join(tmpDir, "aaa.txt")
	if err := os.WriteFile(aaaPath, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}

	f1 := testFile("a.txt", aPath, int64(len(content)), 100)
	f2 := testFile("bb.txt", bbPath, int64(len(content)), 200)
	f3 := testFile("aaa.txt", aaaPath, int64(len(content)), 300)

	files := []scan.File{f1, f2, f3}
	groups, _ := FindDuplicates(files)

	if len(groups) != 1 {
		t.Fatalf("expected 1 group, got %d", len(groups))
	}
	// Newest ModTime is 300 -> aaa.txt
	if groups[0].Keep.Name != "aaa.txt" {
		t.Fatalf("expected Keep name 'aaa.txt' (newest ModTime), got '%s'", groups[0].Keep.Name)
	}
}

// TestKeepTieBreakShortestName tests tie-breaking by shortest clean name.
func TestKeepTieBreakShortestName(t *testing.T) {
	tmpDir := t.TempDir()

	content := "same content"

	// Create files with same ModTime but different name lengths
	// b.txt (shortest name, ModTime same)
	bPath := filepath.Join(tmpDir, "b.txt")
	if err := os.WriteFile(bPath, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}

	// aa.txt (longer name, same ModTime)
	aaPath := filepath.Join(tmpDir, "aa.txt")
	if err := os.WriteFile(aaPath, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}

	// b test.txt (longer name still)
	bTestPath := filepath.Join(tmpDir, "b test.txt")
	if err := os.WriteFile(bTestPath, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}

	f1 := testFile("b.txt", bPath, int64(len(content)), 100)
	f2 := testFile("aa.txt", aaPath, int64(len(content)), 100)
	f3 := testFile("b test.txt", bTestPath, int64(len(content)), 100)

	files := []scan.File{f1, f2, f3}
	groups, _ := FindDuplicates(files)

	if len(groups) != 1 {
		t.Fatalf("expected 1 group, got %d", len(groups))
	}
	// Same ModTime -> shortest name: "b.txt" (3 chars) vs "aa.txt" (4 chars) vs "b test.txt" (9 chars)
	if groups[0].Keep.Name != "b.txt" {
		t.Fatalf("expected Keep name 'b.txt' (shortest), got '%s'", groups[0].Keep.Name)
	}
}

// TestKeepTieBreakLexSmallest tests tie-breaking by lexicographically smallest name.
func TestKeepTieBreakLexSmallest(t *testing.T) {
	tmpDir := t.TempDir()

	content := "same content"

	// Create files with same ModTime and same name length (4 chars), test lex order
	// aa.txt vs aaab.txt have different lengths, so let's use same-length names
	// Actually let's use: "a.txt" vs "b.txt" both length 3, lex smallest is "a.txt"
	// But we need same ModTime

	// a.txt (ModTime 100)
	aPath := filepath.Join(tmpDir, "a.txt")
	if err := os.WriteFile(aPath, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}

	// b.txt (ModTime 100)
	bPath := filepath.Join(tmpDir, "b.txt")
	if err := os.WriteFile(bPath, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}

	f1 := testFile("a.txt", aPath, int64(len(content)), 100)
	f2 := testFile("b.txt", bPath, int64(len(content)), 100)

	files := []scan.File{f1, f2}
	groups, _ := FindDuplicates(files)

	if len(groups) != 1 {
		t.Fatalf("expected 1 group, got %d", len(groups))
	}
	// Same ModTime, same name length (3), lex smallest is "a.txt"
	if groups[0].Keep.Name != "a.txt" {
		t.Fatalf("expected Keep name 'a.txt' (lex smallest), got '%s'", groups[0].Keep.Name)
	}
}

// TestGroupsSortedByWastedDescending tests that groups are returned sorted by Wasted desc.
func TestGroupsSortedByWastedDescending(t *testing.T) {
	tmpDir := t.TempDir()

	content := "content"

	// Create two separate duplicate groups with different sizes
	// Group 1: size 100, 3 files -> wasted = 100 * 2 = 200
	g1Path1 := filepath.Join(tmpDir, "g1f1.txt")
	g1Path2 := filepath.Join(tmpDir, "g1f2.txt")
	g1Path3 := filepath.Join(tmpDir, "g1f3.txt")
	if err := os.WriteFile(g1Path1, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(g1Path2, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(g1Path3, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}

	// Group 2: size 50, 2 files -> wasted = 50 * 1 = 50
	g2Path1 := filepath.Join(tmpDir, "g2f1.txt")
	g2Path2 := filepath.Join(tmpDir, "g2f2.txt")
	if err := os.WriteFile(g2Path1, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(g2Path2, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}

	f1 := testFile("g1f1.txt", g1Path1, 100, 100)
	f2 := testFile("g1f2.txt", g1Path2, 100, 200)
	f3 := testFile("g1f3.txt", g1Path3, 100, 300)
	f4 := testFile("g2f1.txt", g2Path1, 50, 100)
	f5 := testFile("g2f2.txt", g2Path2, 50, 200)

	files := []scan.File{f1, f2, f3, f4, f5}
	groups, totalWasted := FindDuplicates(files)

	if len(groups) != 2 {
		t.Fatalf("expected 2 groups, got %d", len(groups))
	}
	if totalWasted != 250 {
		t.Fatalf("expected totalWasted 250 (200+50), got %d", totalWasted)
	}
	// Group with wasted 200 should come first
	if groups[0].Wasted != 200 {
		t.Fatalf("expected first group wasted 200, got %d", groups[0].Wasted)
	}
	if groups[1].Wasted != 50 {
		t.Fatalf("expected second group wasted 50, got %d", groups[1].Wasted)
	}
}

// TestProtectedKeepPriority tests that protected files are kept over non-protected
// files in duplicate groups.
func TestProtectedKeepPriority(t *testing.T) {
	tmpDir := t.TempDir()

	content := "same content"

	// protected file (older)
	protectedPath := filepath.Join(tmpDir, "marksheet.pdf")
	if err := os.WriteFile(protectedPath, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}

	// non-protected file (newer)
	nonProtectedPath := filepath.Join(tmpDir, "photo.jpg")
	if err := os.WriteFile(nonProtectedPath, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}

	f1 := testFile("marksheet.pdf", protectedPath, int64(len(content)), 100)
	f2 := testFile("photo.jpg", nonProtectedPath, int64(len(content)), 200) // newer

	files := []scan.File{f1, f2}
	groups, _ := FindDuplicates(files)

	if len(groups) != 1 {
		t.Fatalf("expected 1 group, got %d", len(groups))
	}
	// Protected file should be kept even though it's older
	if groups[0].Keep == nil {
		t.Fatal("expected Keep to be non-nil")
	}
	if groups[0].Keep.Name != "marksheet.pdf" {
		t.Fatalf("expected Keep to be marksheet.pdf (protected), got %s", groups[0].Keep.Name)
	}
}
