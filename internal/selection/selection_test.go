package selection

import (
	"strings"
	"testing"
	"time"

	"github.com/yashmurariya-droid/sortvault/internal/protected"
	"github.com/yashmurariya-droid/sortvault/internal/scan"
)

func makeTestFiles() []scan.File {
	return []scan.File{
		{Name: "marksheet.pdf", Path: "/tmp/marksheet.pdf", Size: 100, ModTime: time.Unix(100, 0), IsDir: false},
		{Name: "resume.pdf", Path: "/tmp/resume.pdf", Size: 200, ModTime: time.Unix(200, 0), IsDir: false},
		{Name: "photo.jpg", Path: "/tmp/photo.jpg", Size: 300, ModTime: time.Unix(300, 0), IsDir: false},
		{Name: "notes.pdf", Path: "/tmp/notes.pdf", Size: 400, ModTime: time.Unix(400, 0), IsDir: false},
	}
}

func TestNewList_LocksProtected(t *testing.T) {
	files := makeTestFiles()
	l := NewList(files)

	// marksheet.pdf and resume.pdf should be locked
	for _, item := range l.Items {
		if protected.IsProtected(item.File.Name) {
			if !item.Locked {
				t.Errorf("%s should be locked (protected)", item.File.Name)
			}
			if item.Selected {
				t.Errorf("%s should not be selected initially", item.File.Name)
			}
		}
	}
}

func TestToggleCursor_SkipsLocked(t *testing.T) {
	files := makeTestFiles()
	l := NewList(files)

	// Move cursor to marksheet.pdf (index 0) and try to toggle
	l.Cursor = 0
	l.ToggleCursor()
	if l.Items[0].Selected {
		t.Error("marksheet.pdf should not be selectable (locked)")
	}

	// Move cursor to photo.jpg (index 2) and toggle
	l.Cursor = 2
	l.ToggleCursor()
	if !l.Items[2].Selected {
		t.Error("photo.jpg should be selectable")
	}
}

func TestSelectAll_SkipsLocked(t *testing.T) {
	files := makeTestFiles()
	l := NewList(files)

	l.SelectAll()

	for _, item := range l.Items {
		if protected.IsProtected(item.File.Name) {
			if item.Selected {
				t.Errorf("%s should remain unselected (locked)", item.File.Name)
			}
		} else if !item.Selected {
			t.Errorf("%s should be selected by SelectAll", item.File.Name)
		}
	}
}

func TestSelectNone(t *testing.T) {
	files := makeTestFiles()
	l := NewList(files)

	l.SelectAll()
	l.SelectNone()

	for _, item := range l.Items {
		if item.Selected {
			t.Errorf("%s should not be selected after SelectNone", item.File.Name)
		}
	}
}

func TestSelectedItems_ExcludesLocked(t *testing.T) {
	files := makeTestFiles()
	l := NewList(files)

	// Select only non-protected items manually
	l.Cursor = 2 // photo.jpg
	l.ToggleCursor()
	l.Cursor = 3 // notes.pdf
	l.ToggleCursor()

	selected := l.SelectedItems()
	if len(selected) != 2 {
		t.Fatalf("expected 2 selected items, got %d", len(selected))
	}
	for _, item := range selected {
		if protected.IsProtected(item.File.Name) {
			t.Errorf("%s should not be in selected items (locked)", item.File.Name)
		}
	}
}

func TestLockedCount(t *testing.T) {
	files := makeTestFiles()
	l := NewList(files)

	if l.LockedCount() != 2 {
		t.Fatalf("expected 2 locked items (marksheet.pdf, resume.pdf), got %d", l.LockedCount())
	}
}

// protectedKeywords contains the protected keywords (same as internal/protected).
var protectedKeywords = []string{
	"resume", "cv", "marksheet", "certificate", "admit", "hall-ticket",
	"invoice", "receipt", "agreement", "passport", "aadhaar", "aadhar",
	"pan", "id-card",
}

func isProtectedName(name string) bool {
	lower := strings.ToLower(name)
	for _, kw := range protectedKeywords {
		if strings.Contains(lower, kw) {
			return true
		}
	}
	return false
}
