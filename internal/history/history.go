// Package history provides manifest management for the SortVault file organizer.
package history

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"time"
)

// Manifest represents the saved state of a sorting run.
type Manifest struct {
	RunID     string    `json:"run_id"`
	CreatedAt time.Time `json:"created_at"`
	Source    string    `json:"source"`
	Entries   []Entry   `json:"entries"`
}

// Entry represents a single file move operation.
type Entry struct {
	Source      string `json:"source"`      // original path before move
	Destination string `json:"destination"` // path after move
}

// SaveManifest writes a JSON manifest to the history directory.
// The manifest is saved at: configDir/sortvault/history/runID.json
// Directories are created as needed with permissions 0o700.
func SaveManifest(configDir, runID, source string, entries []Entry) (manifestPath string, err error) {
	manifestDir := filepath.Join(configDir, "sortvault", "history")
	if err := os.MkdirAll(manifestDir, 0o700); err != nil {
		return "", err
	}

	manifestPath = filepath.Join(manifestDir, runID+".json")

	m := Manifest{
		RunID:     runID,
		CreatedAt: time.Now().UTC(),
		Source:    source,
		Entries:   entries,
	}

	data, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return "", err
	}

	if err := os.WriteFile(manifestPath, data, 0o600); err != nil {
		return "", err
	}

	return manifestPath, nil
}

// LoadManifest reads and JSON-decodes a manifest file.
func LoadManifest(path string) (Manifest, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Manifest{}, err
	}

	var m Manifest
	if err := json.Unmarshal(data, &m); err != nil {
		return Manifest{}, err
	}

	return m, nil
}

// ListManifests lists manifest filenames in the history directory, sorted newest-first by filename/runID.
func ListManifests(historyDir string) ([]string, error) {
	entries, err := os.ReadDir(historyDir)
	if err != nil {
		return nil, err
	}

	var manifests []string
	for _, e := range entries {
		if !e.IsDir() && filepath.Ext(e.Name()) == ".json" {
			manifests = append(manifests, e.Name())
		}
	}

	// Sort newest-first by filename (runID.json format).
	sort.Slice(manifests, func(i, j int) bool {
		return manifests[i] > manifests[j]
	})

	return manifests, nil
}
