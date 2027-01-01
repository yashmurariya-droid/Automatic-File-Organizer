package duplicates

import (
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"sort"

	"github.com/yashmurariya-droid/sortvault/internal/classify"
	"github.com/yashmurariya-droid/sortvault/internal/protected"
	"github.com/yashmurariya-droid/sortvault/internal/scan"
)

// Group represents a set of duplicate files sharing the same size and content hash.
type Group struct {
	Key    string // sha256 hash
	Size   int64
	Files  []scan.File
	Keep   *scan.File // suggested keep: protected first, then newest, then shortest clean name
	Wasted int64      // size * (len(Files)-1)
}

// FindDuplicates groups duplicate files by size and SHA-256 content hash.
// It returns duplicate groups sorted by Wasted descending and the total wasted space.
func FindDuplicates(files []scan.File) (groups []Group, totalWasted int64) {
	// Group files by Size (skip directories)
	sizeGroups := make(map[int64][]scan.File)
	for _, f := range files {
		if f.IsDir {
			continue
		}
		sizeGroups[f.Size] = append(sizeGroups[f.Size], f)
	}

	// For each size group with >1 file, compute SHA-256 hash and subgroup by hash
	var allHashSubgroups [][]scan.File
	for _, fs := range sizeGroups {
		if len(fs) <= 1 {
			continue
		}
		hashMap := make(map[string][]scan.File)
		for _, f := range fs {
			h := sha256OfFile(f.Path)
			hashMap[h] = append(hashMap[h], f)
		}
		for _, subgroup := range hashMap {
			if len(subgroup) > 1 {
				allHashSubgroups = append(allHashSubgroups, subgroup)
			}
		}
	}

	// Compute Keep and Wasted for each group, then sort by Wasted desc
	groups = make([]Group, 0, len(allHashSubgroups))
	for _, subgroup := range allHashSubgroups {
		keep := suggestKeep(subgroup)
		wasted := subgroup[0].Size * int64(len(subgroup)-1)
		// Key is the SHA-256 hash of the first file (they all have the same hash)
		key := sha256OfFile(subgroup[0].Path)
		groups = append(groups, Group{
			Key:    key,
			Size:   subgroup[0].Size,
			Files:  subgroup,
			Keep:   keep,
			Wasted: wasted,
		})
		totalWasted += wasted
	}

	// Sort groups by Wasted descending
	sort.Slice(groups, func(i, j int) bool {
		return groups[i].Wasted > groups[j].Wasted
	})

	return groups, totalWasted
}

// sha256OfFile computes the SHA-256 hash of a file's contents.
func sha256OfFile(path string) string {
	f, err := os.Open(path)
	if err != nil {
		return ""
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return ""
	}
	return fmt.Sprintf("%x", h.Sum(nil))
}

// suggestKeep returns the suggested file to keep based on:
// 1. Protected files first (never delete protected)
// 2. Newest ModTime
// 3. Tie-break: shortest clean name
// 4. Further tie-break: lexicographically smallest name
func suggestKeep(files []scan.File) *scan.File {
	// Separate protected and non-protected
	var protectedFiles []scan.File
	var nonProtectedFiles []scan.File
	for _, f := range files {
		if protected.IsProtected(f.Name) {
			protectedFiles = append(protectedFiles, f)
		} else {
			nonProtectedFiles = append(nonProtectedFiles, f)
		}
	}

	// Protected files are preferred as keep candidates
	candidates := nonProtectedFiles
	if len(protectedFiles) > 0 {
		candidates = protectedFiles
	}

	if len(candidates) == 0 {
		return nil
	}

	var best scan.File
	best = candidates[0]
	for i := 1; i < len(candidates); i++ {
		f := candidates[i]
		// Compare ModTime (newest wins)
		if f.ModTime.After(best.ModTime) {
			best = f
			continue
		} else if f.ModTime.Equal(best.ModTime) {
			// Tie-break: shortest clean name
			nameLen := len(f.Name)
			bestNameLen := len(best.Name)
			if nameLen < bestNameLen {
				best = f
				continue
			} else if nameLen > bestNameLen {
				continue
			}
			// Further tie-break: lexicographically smallest name
			if f.Name < best.Name {
				best = f
			}
		}
	}
	return &best
}

// ClassifyCategories returns the set of categories present in a file group.
func ClassifyCategories(files []scan.File) map[classify.Category]bool {
	cats := make(map[classify.Category]bool)
	for _, f := range files {
		cat, _ := classify.Classify(f.Name)
		cats[cat] = true
	}
	return cats
}
