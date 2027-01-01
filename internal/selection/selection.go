// Package selection provides toggle-selection logic for the TUI file list.
// It is intentionally separated from TUI rendering so it can be unit-tested
// without bubbletea dependencies.
package selection

import (
	"github.com/yashmurariya-droid/sortvault/internal/protected"
	"github.com/yashmurariya-droid/sortvault/internal/scan"
)

// Item represents a selectable file in the TUI.
type Item struct {
	File     scan.File
	Selected bool
	Locked   bool // true for protected files that cannot be toggled
}

// List holds the selection state for a set of files.
type List struct {
	Items  []Item
	Cursor int
}

// NewList creates a selection list from scanned files.
// Protected files are locked (cannot be selected).
func NewList(files []scan.File) *List {
	items := make([]Item, len(files))
	for i, f := range files {
		items[i] = Item{
			File:     f,
			Selected: false,
			Locked:   protected.IsProtected(f.Name),
		}
	}
	return &List{Items: items, Cursor: 0}
}

// Len returns the number of items.
func (l *List) Len() int {
	return len(l.Items)
}

// Current returns the item at the cursor position.
func (l *List) Current() Item {
	return l.Items[l.Cursor]
}

// MoveCursorUp moves the cursor up one position, wrapping at the top.
func (l *List) MoveCursorUp() {
	if l.Cursor > 0 {
		l.Cursor--
	} else {
		l.Cursor = len(l.Items) - 1
	}
}

// MoveCursorDown moves the cursor down one position, wrapping at the bottom.
func (l *List) MoveCursorDown() {
	if l.Cursor < len(l.Items)-1 {
		l.Cursor++
	} else {
		l.Cursor = 0
	}
}

// ToggleCursor toggles selection at the cursor position.
// Locked (protected) items cannot be toggled.
func (l *List) ToggleCursor() {
	item := &l.Items[l.Cursor]
	if item.Locked {
		return
	}
	item.Selected = !item.Selected
}

// SelectAll selects all non-locked items.
func (l *List) SelectAll() {
	for i := range l.Items {
		if !l.Items[i].Locked {
			l.Items[i].Selected = true
		}
	}
}

// SelectNone deselects all items.
func (l *List) SelectNone() {
	for i := range l.Items {
		l.Items[i].Selected = false
	}
}

// SelectedItems returns all selected (non-locked) items.
func (l *List) SelectedItems() []Item {
	var result []Item
	for _, item := range l.Items {
		if item.Selected && !item.Locked {
			result = append(result, item)
		}
	}
	return result
}

// SelectedCount returns the number of selected non-locked items.
func (l *List) SelectedCount() int {
	return len(l.SelectedItems())
}

// LockedCount returns the number of locked (protected) items.
func (l *List) LockedCount() int {
	count := 0
	for _, item := range l.Items {
		if item.Locked {
			count++
		}
	}
	return count
}

// IsProtectedName reports whether a filename is protected.
func IsProtectedName(name string) bool {
	return protected.IsProtected(name)
}
