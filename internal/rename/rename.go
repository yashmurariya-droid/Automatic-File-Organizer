package rename

import (
	"os"
	"path/filepath"
	"strconv"
)

// UniqueName returns a non-conflicting name for filepath.Join(dir, name).
// If the path does not exist, name is returned. Otherwise "name (1)", "name (2)",
// ... (inserted before the extension) is tried until a non-existent path is found.
// The returned value is a base name (not a full path).
func UniqueName(dir, name string) string {
	if !exists(filepath.Join(dir, name)) {
		return name
	}
	ext := filepath.Ext(name)
	base := name[:len(name)-len(ext)]
	for i := 1; i <= 9999; i++ {
		candidate := base + " (" + strconv.Itoa(i) + ")" + ext
		if !exists(filepath.Join(dir, candidate)) {
			return candidate
		}
	}
	// Fallback: a high-index candidate (extremely unlikely to collide).
	return base + " (10000)" + ext
}

func exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}
