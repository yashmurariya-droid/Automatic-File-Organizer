package scan

import (
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// File describes a top-level file discovered by Scan.
type File struct {
	Name    string
	Path    string
	Size    int64
	ModTime time.Time
	IsDir   bool
}

// Scan returns non-recursive, top-level files only under dir.
// Hidden files, symlinks, .git, node_modules, system folders, and known
// incomplete-download extensions are skipped.
// Results are sorted by Name.
func Scan(dir string) ([]File, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var files []File
	for _, e := range entries {
		name := e.Name()
		if skipped(name) {
			continue
		}
		// Skip symlinks.
		if e.Type()&os.ModeSymlink != 0 {
			continue
		}
		// Top-level files only (non-recursive).
		if e.IsDir() {
			continue
		}
		info, err := e.Info()
		if err != nil {
			continue
		}
		files = append(files, File{
			Name:    name,
			Path:    filepath.Join(dir, name),
			Size:    info.Size(),
			ModTime: info.ModTime(),
			IsDir:   false,
		})
	}
	sort.Slice(files, func(i, j int) bool { return files[i].Name < files[j].Name })
	return files, nil
}

// skipped reports whether a top-level entry should be ignored.
func skipped(name string) bool {
	if strings.HasPrefix(name, ".") {
		return true
	}
	switch name {
	case ".git", "node_modules":
		return true
	}
	lower := strings.ToLower(name)
	switch lower {
	case "$recycle.bin", "system volume information", "pagefile.sys", "hiberfil.sys", "swapfile.sys":
		return true
	}
	// Keep the same incomplete-download exclusions as the legacy Python CLI.
	switch filepath.Ext(lower) {
	case ".crdownload", ".part", ".partial", ".tmp", ".download", ".opdownload":
		return true
	}
	return false
}

// Ensure File satisfies io/fs.FileInfo-like usage at compile time (not required, but documents intent).
var _ = fs.FileInfo(nil)
