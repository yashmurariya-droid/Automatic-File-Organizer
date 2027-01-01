// Package tui provides the interactive TUI for SortVault using bubbletea.
// It supports folder picking, file selection with protected lock, duplicates
// review, and undo last run. All rendering uses plain ASCII characters only
// for maximum terminal compatibility (including Windows PowerShell 5.1).
package tui

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/yashmurariya-droid/sortvault/internal/classify"
	"github.com/yashmurariya-droid/sortvault/internal/duplicates"
	"github.com/yashmurariya-droid/sortvault/internal/history"
	"github.com/yashmurariya-droid/sortvault/internal/rename"
	"github.com/yashmurariya-droid/sortvault/internal/scan"
	"github.com/yashmurariya-droid/sortvault/internal/selection"
)

// Screen represents the current TUI screen.
type Screen int

const (
	ScreenFolderPicker Screen = iota
	ScreenFileList
	ScreenConfirmApply
	ScreenDuplicates
	ScreenConfirmDuplicates
	ScreenUndo
	ScreenMessage
	ScreenQuit
)

// Model is the bubbletea model for the TUI.
type Model struct {
	path       string
	screen     Screen
	list       *selection.List
	cursor     int
	width      int
	height     int
	message    string
	err        error
	quitting   bool
	duplicates []duplicates.Group
	dupCursor  int
	dupSel     map[int]bool // selected extra copies to move to Review/Duplicates
}

// NewModel creates a new TUI model for the given path.
func NewModel(path string) *Model {
	files, err := scan.Scan(path)
	if err != nil {
		return &Model{path: path, screen: ScreenMessage, message: fmt.Sprintf("Error scanning %s: %v", path, err), quitting: true}
	}
	list := selection.NewList(files)
	return &Model{
		path:   path,
		screen: ScreenFolderPicker,
		list:   list,
		cursor: 0,
		width:  80,
		height: 24,
		dupSel: make(map[int]bool),
	}
}

// Init implements bubbletea.Model.
func (m Model) Init() tea.Cmd {
	return nil
}

// Update implements bubbletea.Model.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		return m.handleKey(msg)
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil
	}
	return m, nil
}

// View implements bubbletea.Model.
func (m Model) View() tea.View {
	switch m.screen {
	case ScreenFolderPicker:
		return tea.NewView(m.viewFolderPicker())
	case ScreenFileList:
		return tea.NewView(m.viewFileList())
	case ScreenConfirmApply:
		return tea.NewView(m.viewConfirmApply())
	case ScreenDuplicates:
		return tea.NewView(m.viewDuplicates())
	case ScreenConfirmDuplicates:
		return tea.NewView(m.viewConfirmDuplicates())
	case ScreenUndo:
		return tea.NewView(m.viewUndo())
	case ScreenMessage:
		return tea.NewView(m.viewMessage())
	case ScreenQuit:
		return tea.NewView(m.viewQuit())
	default:
		return tea.NewView(m.viewFolderPicker())
	}
}

func (m Model) handleKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	key := msg.String()

	// Global keys
	switch key {
	case "ctrl+c", "q":
		m.quitting = true
		m.screen = ScreenQuit
		return m, tea.Quit
	}

	switch m.screen {
	case ScreenFolderPicker:
		return m.handleFolderPicker(key)
	case ScreenFileList:
		return m.handleFileList(key)
	case ScreenConfirmApply:
		return m.handleConfirmApply(key)
	case ScreenDuplicates:
		return m.handleDuplicates(key)
	case ScreenConfirmDuplicates:
		return m.handleConfirmDuplicates(key)
	case ScreenUndo:
		return m.handleUndo(key)
	case ScreenMessage:
		// Any key returns to folder picker
		m.screen = ScreenFolderPicker
		return m, nil
	}
	return m, nil
}

// Folder picker screen

func (m *Model) handleFolderPicker(key string) (tea.Model, tea.Cmd) {
	switch key {
	case "enter":
		m.screen = ScreenFileList
		return m, nil
	case "1":
		m.path = downloadsDir()
		return m.loadFiles()
	case "2":
		m.path = desktopDir()
		return m.loadFiles()
	case "3":
		m.path = currentDir()
		return m.loadFiles()
	case "4":
		// Custom path - prompt via message
		m.screen = ScreenMessage
		m.message = "Enter custom path: (not yet implemented, press any key to return)"
		return m, nil
	case "up", "down":
		// No-op for now, simple numbered picker
		return m, nil
	}
	return m, nil
}

func (m *Model) loadFiles() (tea.Model, tea.Cmd) {
	files, err := scan.Scan(m.path)
	if err != nil {
		m.screen = ScreenMessage
		m.message = fmt.Sprintf("Error scanning %s: %v", m.path, err)
		m.quitting = true
		return m, nil
	}
	m.list = selection.NewList(files)
	m.cursor = 0
	m.screen = ScreenFileList
	return m, nil
}

func (m *Model) viewFolderPicker() string {
	var b strings.Builder
	b.WriteString("SortVault - Select Folder\n")
	b.WriteString("========================\n\n")
	b.WriteString("Current path: " + m.path + "\n\n")
	b.WriteString("1. Downloads\n")
	b.WriteString("2. Desktop\n")
	b.WriteString("3. Current folder\n")
	b.WriteString("4. Custom path\n\n")
	b.WriteString("Press 1-4 to select, q to quit\n")
	return b.String()
}

// File list screen

func (m *Model) handleFileList(key string) (tea.Model, tea.Cmd) {
	switch key {
	case "up":
		m.list.MoveCursorUp()
		m.cursor = m.list.Cursor
		return m, nil
	case "down":
		m.list.MoveCursorDown()
		m.cursor = m.list.Cursor
		return m, nil
	case " ":
		m.list.ToggleCursor()
		return m, nil
	case "a":
		m.list.SelectAll()
		return m, nil
	case "n":
		m.list.SelectNone()
		return m, nil
	case "enter":
		if m.list.SelectedCount() == 0 {
			m.screen = ScreenMessage
			m.message = "No files selected. Press any key to return."
			return m, nil
		}
		m.screen = ScreenConfirmApply
		return m, nil
	case "d":
		m.showDuplicates()
		return m, nil
	case "u":
		m.screen = ScreenUndo
		return m, nil
	}
	return m, nil
}

func (m *Model) showDuplicates() {
	files := make([]scan.File, 0, len(m.list.Items))
	for _, item := range m.list.Items {
		files = append(files, item.File)
	}
	groups, _ := duplicates.FindDuplicates(files)
	m.duplicates = groups
	m.dupCursor = 0
	m.dupSel = make(map[int]bool)
	if len(groups) == 0 {
		m.screen = ScreenMessage
		m.message = "No duplicates found. Press any key to return."
		return
	}
	m.screen = ScreenDuplicates
}

func (m *Model) viewFileList() string {
	var b strings.Builder
	b.WriteString("SortVault - " + m.path + "\n")
	b.WriteString("========================\n\n")

	// Header
	b.WriteString("  Name                                          Category   Status\n")
	b.WriteString("  ----                                          --------   ------\n")

	start := 0
	end := len(m.list.Items)
	if end > m.height-8 {
		end = m.height - 8
		if start > end {
			start = end
		}
	}

	for i := start; i < end; i++ {
		item := m.list.Items[i]
		cat, _ := classify.Classify(item.File.Name)
		status := "   "
		if item.Locked {
			status = " [P]" // Protected - locked
		} else if item.Selected {
			status = " [*]" // Selected
		}
		cursor := "  "
		if i == m.cursor {
			cursor = "> "
		}
		b.WriteString(fmt.Sprintf("%s%-46s %-10s%s\n", cursor, truncate(item.File.Name, 46), string(cat), status))
	}

	b.WriteString("\n")
	b.WriteString(fmt.Sprintf("Selected: %d   Protected (locked): %d   Total: %d\n",
		m.list.SelectedCount(), m.list.LockedCount(), m.list.Len()))
	b.WriteString("\n")
	b.WriteString("Keys: Up/Down move | Space toggle | A all | N none\n")
	b.WriteString("      Enter apply | D duplicates | U undo | Q quit\n")
	b.WriteString("      [P] = protected (locked, never moved)\n")

	return b.String()
}

func (m *Model) viewConfirmApply() string {
	var b strings.Builder
	b.WriteString("SortVault - Confirm Apply\n")
	b.WriteString("========================\n\n")
	b.WriteString(fmt.Sprintf("Apply %d selected file(s)?\n", m.list.SelectedCount()))
	b.WriteString("\n")
	b.WriteString("Protected files are skipped and never moved.\n")
	b.WriteString("\n")
	b.WriteString("Y - Confirm and apply\n")
	b.WriteString("N - Cancel and return to file list\n")
	b.WriteString("Q - Quit\n")
	return b.String()
}

func (m *Model) handleConfirmApply(key string) (tea.Model, tea.Cmd) {
	switch key {
	case "y", "Y":
		return m.doApply()
	case "n", "N":
		m.screen = ScreenFileList
		return m, nil
	}
	return m, nil
}

func (m *Model) doApply() (tea.Model, tea.Cmd) {
	type movePlan struct {
		file     scan.File
		category classify.Category
		destDir  string
	}
	plans := make([]movePlan, 0, m.list.SelectedCount())
	for _, item := range m.list.Items {
		if item.Selected && !item.Locked {
			cat, _ := classify.Classify(item.File.Name)
			plans = append(plans, movePlan{
				file:     item.File,
				category: cat,
				destDir:  filepath.Join(m.path, string(cat)),
			})
		}
	}

	entries := make([]history.Entry, 0, len(plans))
	createdDirs := make(map[string]bool)
	moved := 0

	for _, p := range plans {
		if err := os.MkdirAll(p.destDir, 0o755); err != nil {
			m.screen = ScreenMessage
			m.message = fmt.Sprintf("Error creating %s: %v", p.destDir, err)
			m.quitting = true
			return m, nil
		}
		createdDirs[p.destDir] = true
		destName := rename.UniqueName(p.destDir, p.file.Name)
		destPath := filepath.Join(p.destDir, destName)
		if err := os.Rename(p.file.Path, destPath); err != nil {
			m.screen = ScreenMessage
			m.message = fmt.Sprintf("Error moving %s: %v", p.file.Name, err)
			m.quitting = true
			return m, nil
		}
		entries = append(entries, history.Entry{Source: p.file.Path, Destination: destPath})
		moved++
	}

	configDir, err := os.UserConfigDir()
	if err != nil {
		configDir = os.TempDir()
	}
	runID := time.Now().UTC().Format("20060102-150405")
	manifestPath, err := history.SaveManifest(configDir, runID, m.path, entries, createdDirs)
	if err != nil {
		m.screen = ScreenMessage
		m.message = fmt.Sprintf("Error saving manifest: %v", err)
		m.quitting = true
		return m, nil
	}

	m.screen = ScreenMessage
	m.message = fmt.Sprintf("Applied %d file(s). Undo manifest: %s\nPress any key to return.", moved, manifestPath)
	m.quitting = true
	return m, nil
}

// Duplicates screen

func (m *Model) handleDuplicates(key string) (tea.Model, tea.Cmd) {
	if len(m.duplicates) == 0 {
		m.screen = ScreenFileList
		return m, nil
	}
	switch key {
	case "up":
		if m.dupCursor > 0 {
			m.dupCursor--
		}
		return m, nil
	case "down":
		if m.dupCursor < len(m.duplicates)-1 {
			m.dupCursor++
		}
		return m, nil
	case " ":
		m.toggleDupSelection()
		return m, nil
	case "enter":
		if m.hasDupSelection() {
			m.screen = ScreenConfirmDuplicates
		} else {
			m.screen = ScreenFileList
		}
		return m, nil
	case "n":
		m.screen = ScreenFileList
		return m, nil
	}
	return m, nil
}

func (m *Model) toggleDupSelection() {
	if m.dupCursor < 0 || m.dupCursor >= len(m.duplicates) {
		return
	}
	group := m.duplicates[m.dupCursor]
	// Mark all non-keeper files in this group as selected (to move to Review/Duplicates)
	for idx, item := range m.list.Items {
		// Skip the keeper
		if group.Keep != nil && item.File.Path == group.Keep.Path {
			continue
		}
		// Check if this item belongs to this duplicate group
		for _, f := range group.Files {
			if item.File.Path == f.Path && item.File.Path != group.Keep.Path {
				m.list.Items[idx].Selected = !m.list.Items[idx].Selected
				break
			}
		}
	}
}

func (m *Model) hasDupSelection() bool {
	for _, v := range m.dupSel {
		if v {
			return true
		}
	}
	return false
}

func (m *Model) viewDuplicates() string {
	var b strings.Builder
	b.WriteString("SortVault - Duplicates\n")
	b.WriteString("======================\n\n")
	b.WriteString("Select extra copies to move to Review/Duplicates.\n")
	b.WriteString("Keeper is locked and cannot be selected.\n\n")

	if len(m.duplicates) == 0 {
		b.WriteString("No duplicates found.\n")
	} else {
		for i, group := range m.duplicates {
			cursor := "  "
			if i == m.dupCursor {
				cursor = "> "
			}
			keeperName := "<none>"
			if group.Keep != nil {
				keeperName = group.Keep.Name
			}
			b.WriteString(fmt.Sprintf("%sGroup %d: size %s, %d files, wasted %s, keep: %s\n",
				cursor, i+1, formatBytes(group.Size), len(group.Files),
				formatBytes(group.Wasted), keeperName))
			for _, f := range group.Files {
				marker := "   "
				if f.Path == group.Keep.Path {
					marker = " [K]" // Keeper - locked
				}
				b.WriteString(fmt.Sprintf("      %s%s\n", marker, f.Name))
			}
			b.WriteString("\n")
		}
	}

	b.WriteString("Keys: Up/Down move | Space toggle | Enter apply | N cancel\n")
	return b.String()
}

func (m *Model) viewConfirmDuplicates() string {
	var b strings.Builder
	b.WriteString("SortVault - Confirm Duplicates Move\n")
	b.WriteString("==================================\n\n")
	b.WriteString("Move selected extra copies to Review/Duplicates?\n")
	b.WriteString("Keeper files are locked and never moved.\n\n")
	b.WriteString("Y - Confirm and move\n")
	b.WriteString("N - Cancel and return to file list\n")
	b.WriteString("Q - Quit\n")
	return b.String()
}

func (m *Model) handleConfirmDuplicates(key string) (tea.Model, tea.Cmd) {
	switch key {
	case "y", "Y":
		return m.doApplyDuplicates()
	case "n", "N":
		m.screen = ScreenFileList
		return m, nil
	}
	return m, nil
}

func (m *Model) doApplyDuplicates() (tea.Model, tea.Cmd) {
	// Move selected duplicate copies to Review/Duplicates
	reviewDir := filepath.Join(m.path, "Review", "Duplicates")
	if err := os.MkdirAll(reviewDir, 0o755); err != nil {
		m.screen = ScreenMessage
		m.message = fmt.Sprintf("Error creating %s: %v", reviewDir, err)
		m.quitting = true
		return m, nil
	}

	moved := 0
	for _, item := range m.list.Items {
		if !item.Selected || item.Locked {
			continue
		}
		// Check if this file is part of a duplicate group and not the keeper
		for _, group := range m.duplicates {
			if group.Keep != nil && item.File.Path == group.Keep.Path {
				continue // Keeper stays
			}
			for _, f := range group.Files {
				if item.File.Path == f.Path && item.File.Path != group.Keep.Path {
					destName := rename.UniqueName(reviewDir, item.File.Name)
					destPath := filepath.Join(reviewDir, destName)
					if err := os.Rename(item.File.Path, destPath); err != nil {
						m.screen = ScreenMessage
						m.message = fmt.Sprintf("Error moving %s: %v", item.File.Name, err)
						m.quitting = true
						return m, nil
					}
					moved++
					break
				}
			}
		}
	}

	m.screen = ScreenMessage
	m.message = fmt.Sprintf("Moved %d duplicate copy(ies) to Review/Duplicates.\nPress any key to return.", moved)
	m.quitting = true
	return m, nil
}

// Undo screen

func (m *Model) handleUndo(key string) (tea.Model, tea.Cmd) {
	switch key {
	case "y", "Y":
		return m.doUndo()
	case "n", "N":
		m.screen = ScreenFileList
		return m, nil
	}
	return m, nil
}

func (m *Model) doUndo() (tea.Model, tea.Cmd) {
	configDir, err := os.UserConfigDir()
	if err != nil {
		configDir = os.TempDir()
	}
	historyDir := filepath.Join(configDir, "sortvault", "history")
	manifests, err := history.ListManifests(historyDir)
	if err != nil {
		m.screen = ScreenMessage
		m.message = fmt.Sprintf("Error listing history: %v", err)
		m.quitting = true
		return m, nil
	}
	if len(manifests) == 0 {
		m.screen = ScreenMessage
		m.message = "No undo history found. Press any key to return."
		m.quitting = true
		return m, nil
	}

	manifestPath := filepath.Join(historyDir, manifests[0])
	man, err := history.LoadManifest(manifestPath)
	if err != nil {
		m.screen = ScreenMessage
		m.message = fmt.Sprintf("Error loading manifest: %v", err)
		m.quitting = true
		return m, nil
	}

	var restored int
	for i := len(man.Entries) - 1; i >= 0; i-- {
		e := man.Entries[i]
		if _, err := os.Stat(e.Destination); err != nil {
			continue
		}
		srcDir := filepath.Dir(e.Source)
		if err := os.MkdirAll(srcDir, 0o755); err != nil {
			continue
		}
		target := e.Source
		if _, err := os.Stat(target); err == nil {
			target = filepath.Join(srcDir, rename.UniqueName(srcDir, filepath.Base(e.Source)))
		}
		if err := os.Rename(e.Destination, target); err != nil {
			continue
		}
		restored++
	}

	// Clean up empty directories
	for _, d := range man.CreatedDirs {
		removeEmptyDirs(d, man.SourceDir)
	}

	m.screen = ScreenMessage
	m.message = fmt.Sprintf("Undo complete: %d file(s) restored.\nPress any key to return.", restored)
	m.quitting = true
	return m, nil
}

func (m *Model) viewUndo() string {
	configDir, err := os.UserConfigDir()
	if err != nil {
		configDir = os.TempDir()
	}
	historyDir := filepath.Join(configDir, "sortvault", "history")
	manifests, _ := history.ListManifests(historyDir)

	var b strings.Builder
	b.WriteString("SortVault - Undo Last Run\n")
	b.WriteString("========================\n\n")
	if len(manifests) == 0 {
		b.WriteString("No undo history found.\n")
	} else {
		man, _ := history.LoadManifest(filepath.Join(historyDir, manifests[0]))
		b.WriteString(fmt.Sprintf("Run: %s\n", man.RunID))
		b.WriteString(fmt.Sprintf("Source: %s\n", man.Source))
		b.WriteString(fmt.Sprintf("Entries: %d\n", len(man.Entries)))
		b.WriteString("\n")
		b.WriteString("This will restore all files from the last apply run.\n")
		b.WriteString("Empty directories created by apply will be removed.\n")
		b.WriteString("\n")
		b.WriteString("Y - Confirm undo\n")
		b.WriteString("N - Cancel\n")
	}
	b.WriteString("Q - Quit\n")
	return b.String()
}

// Message screen

func (m *Model) viewMessage() string {
	var b strings.Builder
	b.WriteString("SortVault\n")
	b.WriteString("=========\n\n")
	b.WriteString(m.message)
	b.WriteString("\n")
	if !m.quitting {
		b.WriteString("\nPress any key to return.\n")
	}
	return b.String()
}

// Quit screen

func (m *Model) viewQuit() string {
	return "SortVault - Goodbye!\n"
}

// Helper functions

func truncate(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max-3] + "..."
}

func downloadsDir() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return "."
	}
	return filepath.Join(home, "Downloads")
}

func desktopDir() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return "."
	}
	return filepath.Join(home, "Desktop")
}

func currentDir() string {
	dir, err := os.Getwd()
	if err != nil {
		return "."
	}
	return dir
}

var _ = fmt.Sprintf // keep fmt imported for potential future use

// formatBytes formats a byte count into a human-readable string.
func formatBytes(b int64) string {
	const unit = 1024
	if b < unit {
		return fmt.Sprintf("%d B", b)
	}
	div := int64(unit)
	exp := 0
	for n := b / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	units := []string{"KB", "MB", "GB", "TB"}
	if exp >= len(units) {
		exp = len(units) - 1
	}
	return fmt.Sprintf("%.2f %s", float64(b)/float64(div), units[exp])
}

// removeEmptyDirs removes empty directories bottom-up, stopping at sourceDir.
// It does not remove sourceDir itself.
func removeEmptyDirs(root, sourceDir string) error {
	entries, err := os.ReadDir(root)
	if err != nil {
		return err
	}
	for _, e := range entries {
		if e.IsDir() {
			subPath := filepath.Join(root, e.Name())
			if err := removeEmptyDirs(subPath, sourceDir); err != nil {
				return err
			}
		}
	}
	entries, err = os.ReadDir(root)
	if err != nil {
		return err
	}
	if len(entries) == 0 && root != sourceDir {
		return os.Remove(root)
	}
	return nil
}
